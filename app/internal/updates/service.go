// Package updates checks official release metadata and validates downloads and
// installation plans. It never handles journal data or accepts arbitrary URLs.
package updates

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

const repository = "LowkeyPicks/AURUM-Bet-Tracker"
const releasesAPI = "https://api.github.com/repos/" + repository + "/releases?per_page=30"
const releaseRoot = "https://github.com/" + repository + "/releases/"
const AssetName = "AURUM.exe"

var tagPattern = regexp.MustCompile(`^v?(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(?:-([0-9A-Za-z.-]+))?(?:\+([0-9A-Za-z.-]+))?$`)

type version struct {
	numbers [3]uint64
	pre     []string
}

func parseVersion(s string) (version, bool) {
	var v version
	m := tagPattern.FindStringSubmatch(s)
	if m == nil || len(s) > 100 {
		return v, false
	}
	for i := 0; i < 3; i++ {
		n, e := strconv.ParseUint(m[i+1], 10, 64)
		if e != nil {
			return v, false
		}
		v.numbers[i] = n
	}
	for _, build := range strings.Split(m[5], ".") {
		if m[5] != "" && build == "" {
			return v, false
		}
	}
	if m[4] != "" {
		v.pre = strings.Split(m[4], ".")
		for _, p := range v.pre {
			if p == "" {
				return v, false
			}
			if numeric(p) && len(p) > 1 && p[0] == '0' {
				return v, false
			}
		}
	}
	return v, true
}
func numeric(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
func compare(a, b version) int {
	for i := 0; i < 3; i++ {
		if a.numbers[i] < b.numbers[i] {
			return -1
		}
		if a.numbers[i] > b.numbers[i] {
			return 1
		}
	}
	if len(a.pre) == 0 && len(b.pre) == 0 {
		return 0
	}
	if len(a.pre) == 0 {
		return 1
	}
	if len(b.pre) == 0 {
		return -1
	}
	for i := 0; i < len(a.pre) && i < len(b.pre); i++ {
		x, y := a.pre[i], b.pre[i]
		if x == y {
			continue
		}
		xn, yn := numeric(x), numeric(y)
		if xn && yn {
			if len(x) < len(y) {
				return -1
			}
			if len(x) > len(y) {
				return 1
			}
		} else if xn != yn {
			if xn {
				return -1
			}
			return 1
		}
		if x < y {
			return -1
		}
		return 1
	}
	if len(a.pre) < len(b.pre) {
		return -1
	}
	if len(a.pre) > len(b.pre) {
		return 1
	}
	return 0
}

type Offer struct {
	Version     string `json:"version"`
	Notes       string `json:"notes"`
	PublishedAt string `json:"publishedAt"`
	DownloadURL string `json:"downloadURL"`
	ReleaseURL  string `json:"releaseURL"`
	Size        int64  `json:"size"`
	Digest      string `json:"digest,omitempty"`
}
type Result struct {
	Current   string `json:"current"`
	Enabled   bool   `json:"enabled"`
	Status    string `json:"status"`
	Offer     *Offer `json:"offer,omitempty"`
	Skipped   string `json:"skipped,omitempty"`
	CheckedAt int64  `json:"checkedAt"`
	Cached    bool   `json:"cached"`
	Warning   string `json:"warning,omitempty"`
}
type state struct {
	Repository  string          `json:"repository,omitempty"`
	Enabled     *bool           `json:"enabled,omitempty"`
	Skipped     string          `json:"skipped,omitempty"`
	LastAttempt int64           `json:"lastAttempt"`
	LastSuccess int64           `json:"lastSuccess"`
	Releases    json.RawMessage `json:"releases,omitempty"`
	ETag        string          `json:"etag,omitempty"`
}
type release struct {
	Tag         string `json:"tag_name"`
	Draft       bool   `json:"draft"`
	Notes       string `json:"body"`
	PublishedAt string `json:"published_at"`
	Assets      []struct {
		Name   string `json:"name"`
		State  string `json:"state"`
		Size   int64  `json:"size"`
		URL    string `json:"browser_download_url"`
		Digest string `json:"digest"`
	} `json:"assets"`
}
type Service struct {
	mu             sync.Mutex
	checkMu        sync.Mutex
	current, path  string
	client         *http.Client
	downloadClient *http.Client
	now            func() time.Time
	state          state
	endpoint       string
	warning        string
	lastGood       *Offer
}

func readState(path string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return io.ReadAll(io.LimitReader(f, 2*1024*1024+1))
}

func New(root, current string) *Service {
	client := &http.Client{Timeout: 8 * time.Second, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		return errors.New("Update redirects are not accepted")
	}}
	s := &Service{current: current, path: filepath.Join(root, "Updates", "preferences.json"), client: client, now: time.Now, endpoint: releasesAPI}
	if b, e := readState(s.path); e == nil {
		if len(b) > 2*1024*1024 || json.Unmarshal(b, &s.state) != nil {
			s.state = state{}
			s.warning = "preferences"
		}
	} else if !errors.Is(e, os.ErrNotExist) {
		s.warning = "preferences"
	}
	if len(s.state.Releases) > 1024*1024 {
		s.state.Releases = nil
		s.state.LastSuccess = 0
	}
	if _, ok := parseVersion(s.state.Skipped); s.state.Skipped != "" && !ok {
		s.state.Skipped = ""
	}
	if s.state.Repository != repository {
		// Beta 10 did not scope its cache to a repository. Its old API now
		// redirects, and old ETags/throttle timestamps must not delay the
		// first check at the canonical endpoint. Keep user choices intact.
		s.state.Repository = repository
		s.state.Releases = nil
		s.state.ETag = ""
		s.state.LastAttempt = 0
		s.state.LastSuccess = 0
	}
	return s
}
func (s *Service) enabled() bool { return s.state.Enabled == nil || *s.state.Enabled }
func (s *Service) save() error {
	if err := os.MkdirAll(filepath.Dir(s.path), 0700); err != nil {
		return err
	}
	b, e := json.Marshal(s.state)
	if e != nil {
		return e
	}
	f, e := os.CreateTemp(filepath.Dir(s.path), "updates-*.tmp")
	if e != nil {
		return e
	}
	name := f.Name()
	defer os.Remove(name)
	if _, e = f.Write(b); e == nil {
		e = f.Sync()
	}
	ce := f.Close()
	if e != nil {
		return e
	}
	if ce != nil {
		return ce
	}
	return replaceFile(name, s.path)
}
func validOffer(o *Offer) bool {
	if o == nil {
		return false
	}
	if _, ok := parseVersion(o.Version); !ok {
		return false
	}
	return o.DownloadURL == releaseRoot+"download/"+url.PathEscape(o.Version)+"/"+AssetName && o.ReleaseURL == releaseRoot+"tag/"+url.PathEscape(o.Version)
}
func selectOffer(data []byte, current string) (*Offer, error) {
	cv, ok := parseVersion(current)
	if !ok {
		return nil, errors.New("Invalid current version")
	}
	var rs []release
	if e := json.Unmarshal(data, &rs); e != nil {
		return nil, e
	}
	if len(rs) > 100 {
		return nil, errors.New("Too many releases")
	}
	var offers []*Offer
	for _, r := range rs {
		rv, ok := parseVersion(r.Tag)
		if !ok || r.Draft || r.PublishedAt == "" || compare(rv, cv) <= 0 {
			continue
		}
		if _, e := time.Parse(time.RFC3339, r.PublishedAt); e != nil {
			continue
		}
		for _, a := range r.Assets {
			if a.Name != AssetName || a.State != "uploaded" || a.Size <= 0 {
				continue
			}
			o := &Offer{Version: r.Tag, Notes: r.Notes, PublishedAt: r.PublishedAt, DownloadURL: a.URL, ReleaseURL: releaseRoot + "tag/" + url.PathEscape(r.Tag), Size: a.Size, Digest: a.Digest}
			if validOffer(o) {
				if len(o.Notes) > 60000 {
					o.Notes = o.Notes[:60000]
				}
				offers = append(offers, o)
			}
			break
		}
	}
	sort.SliceStable(offers, func(i, j int) bool {
		a, _ := parseVersion(offers[i].Version)
		b, _ := parseVersion(offers[j].Version)
		return compare(a, b) > 0
	})
	if len(offers) > 0 {
		return offers[0], nil
	}
	return nil, nil
}
func (s *Service) result(status string, cached, manual bool) Result {
	r := Result{Current: s.current, Enabled: s.enabled(), Status: status, CheckedAt: s.state.LastSuccess, Cached: cached, Skipped: s.state.Skipped, Warning: s.warning}
	if status == "ok" {
		offer, e := selectOffer(s.state.Releases, s.current)
		if e != nil {
			r.Status = "invalid"
			return r
		}
		if offer != nil {
			s.lastGood = offer
			r.Offer = offer
			r.Status = "available"
			if offer.Version == s.state.Skipped && !manual {
				r.Status = "skipped"
			}
		} else {
			r.Status = "current"
		}
	}
	return r
}
func (s *Service) Status() Result {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.result("idle", false, false)
}
func (s *Service) Check(ctx context.Context, manual bool) Result {
	// Network I/O is called only from a worker goroutine. Serialize checks so
	// startup/manual clicks cannot multiply requests or overwrite preferences.
	s.checkMu.Lock()
	defer s.checkMu.Unlock()
	s.mu.Lock()
	now := s.now().Unix()
	if !manual && !s.enabled() {
		r := s.result("disabled", false, false)
		s.mu.Unlock()
		return r
	}
	if s.state.LastSuccess > 0 && now >= s.state.LastSuccess && now-s.state.LastSuccess < 60 && !manual {
		r := s.result("ok", true, false)
		s.mu.Unlock()
		return r
	}
	if s.state.LastAttempt > 0 && now >= s.state.LastAttempt && now-s.state.LastAttempt < 60 {
		status := "offline"
		if s.state.LastSuccess == s.state.LastAttempt {
			status = "ok"
		}
		r := s.result(status, true, manual)
		s.mu.Unlock()
		return r
	}
	s.state.LastAttempt = now
	etag := s.state.ETag
	if s.save() != nil {
		s.warning = "preferences"
	}
	s.mu.Unlock()
	req, e := http.NewRequestWithContext(ctx, http.MethodGet, s.endpoint, nil)
	if e == nil {
		req.Header.Set("Accept", "application/vnd.github+json")
		req.Header.Set("User-Agent", "AURUM/"+s.current)
		req.Header.Set("X-GitHub-Api-Version", "2026-03-10")
		if etag != "" {
			req.Header.Set("If-None-Match", etag)
		}
	}
	var response *http.Response
	if e == nil {
		response, e = s.client.Do(req)
	}
	status := "offline"
	var data []byte
	var newETag string
	if e == nil {
		defer response.Body.Close()
		switch response.StatusCode {
		case http.StatusOK:
			data, e = io.ReadAll(io.LimitReader(response.Body, 1024*1024+1))
			if e == nil && len(data) <= 1024*1024 {
				_, e = selectOffer(data, s.current)
				if e == nil {
					status = "ok"
					newETag = response.Header.Get("ETag")
				}
			}
			if e != nil || len(data) > 1024*1024 {
				status = "invalid"
			}
		case http.StatusNotModified:
			status = "not-modified"
		case http.StatusForbidden, http.StatusTooManyRequests:
			status = "limited"
		default:
			status = "offline"
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if status == "not-modified" {
		if _, e := selectOffer(s.state.Releases, s.current); e == nil && len(s.state.Releases) > 0 {
			status = "ok"
			data = s.state.Releases
			newETag = s.state.ETag
		} else {
			status = "invalid"
		}
	}
	if status == "ok" {
		s.state.Releases = data
		s.state.ETag = newETag
		s.state.LastSuccess = now
		if s.save() != nil {
			s.warning = "preferences"
		} else {
			s.warning = ""
		}
	}
	return s.result(status, false, manual)
}
func (s *Service) Preferences(enabled *bool, skip bool) (Result, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	old := s.state
	if enabled != nil {
		s.state.Enabled = enabled
	}
	if skip {
		if !validOffer(s.lastGood) {
			return s.result("idle", false, false), errors.New("No offered update")
		}
		s.state.Skipped = s.lastGood.Version
	}
	if e := s.save(); e != nil {
		s.state = old
		return s.result("idle", false, false), fmt.Errorf("Update preferences could not be saved: %w", e)
	}
	return s.result("idle", false, false), nil
}
func (s *Service) DownloadURL() (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !validOffer(s.lastGood) {
		return "", errors.New("No valid update offered")
	}
	return s.lastGood.DownloadURL, nil
}

// ValidVersion uses the same version rules as update checks and saved skips.
func ValidVersion(s string) bool { _, ok := parseVersion(s); return ok }
