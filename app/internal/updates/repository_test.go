package updates

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type transportFunc func(*http.Request) (*http.Response, error)

func (f transportFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func metadataResponse(data string, code int) *http.Response {
	return &http.Response{StatusCode: code, Header: http.Header{"Etag": []string{`"canonical"`}}, Body: io.NopCloser(strings.NewReader(data))}
}
func TestCanonicalRepositoryAndAssetValidation(t *testing.T) {
	if releasesAPI != "https://api.github.com/repos/LowkeyPicks/AURUM-Bet-Tracker/releases?per_page=30" || releaseRoot != "https://github.com/LowkeyPicks/AURUM-Bet-Tracker/releases/" {
		t.Fatal("wrong canonical repository")
	}
	next := "v0.1.0-beta.12"
	good := fixture(next, AssetName, "")
	badURLs := []string{
		"https://github.com/AURUM-Bet-Tracker/AURUM-Bet-Tracker/releases/download/" + next + "/AURUM.exe",
		"https://github.com/LowkeyPicks/other/releases/download/" + next + "/AURUM.exe",
		"https://github.com/other/AURUM-Bet-Tracker/releases/download/" + next + "/AURUM.exe",
		"https://github.com.evil.test/LowkeyPicks/AURUM-Bet-Tracker/releases/download/" + next + "/AURUM.exe",
		releaseRoot + "download/" + next + "/AURUM.exe?redirect=https://evil.test/",
		releaseRoot + "download/" + next + "/LowkeyPicks.exe",
	}
	for _, uri := range badURLs {
		if o, e := selectOffer([]byte("["+fixture(next, AssetName, uri)+"]"), "0.1.0-beta.11"); e != nil || o != nil {
			t.Fatalf("accepted %s: %v %v", uri, o, e)
		}
	}
	o, e := selectOffer([]byte("["+good+"]"), "0.1.0-beta.11")
	if e != nil || o == nil || o.DownloadURL != releaseRoot+"download/"+next+"/AURUM.exe" {
		t.Fatal(o, e)
	}
	if o, e := selectOffer([]byte("["+good+"]"), next); e != nil || o != nil {
		t.Fatal("current version offered", o, e)
	}
	s := New(t.TempDir(), "0.1.0-beta.11")
	if s.client.CheckRedirect(&http.Request{}, nil) == nil {
		t.Fatal("redirect guard relaxed")
	}
}
func TestBeta10CacheMigrationKeepsChoicesAndData(t *testing.T) {
	for _, scope := range []string{"", "AURUM-Bet-Tracker/AURUM-Bet-Tracker", "unexpected/repository"} {
		for _, enabled := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s_%t", scope, enabled), func(t *testing.T) {
				root := t.TempDir()
				path := filepath.Join(root, "Updates", "preferences.json")
				os.MkdirAll(filepath.Dir(path), 0700)
				now := int64(1800000000)
				oldURL := "https://github.com/AURUM-Bet-Tracker/AURUM-Bet-Tracker/releases/download/v0.1.0-beta.12/AURUM.exe"
				old := state{Repository: scope, Enabled: &enabled, Skipped: "v0.1.0-beta.12", LastAttempt: now, LastSuccess: now, ETag: `"old"`, Releases: json.RawMessage("[" + fixture("v0.1.0-beta.12", AssetName, oldURL) + "]")}
				raw, _ := json.Marshal(old)
				os.WriteFile(path, raw, 0600)
				for _, rel := range []string{"Daten/journal.json", "Live/live.json", "Leiter/ladder.json"} {
					p := filepath.Join(root, rel)
					os.MkdirAll(filepath.Dir(p), 0700)
					os.WriteFile(p, []byte("existing "+rel), 0600)
				}
				s := New(root, "0.1.0-beta.11")
				s.now = func() time.Time { return time.Unix(now, 0) }
				untouched, _ := os.ReadFile(path)
				if string(untouched) != string(raw) {
					t.Fatal("startup rewrote preferences")
				}
				if s.enabled() != enabled || s.state.Skipped != old.Skipped || s.state.Repository != repository || s.state.ETag != "" || len(s.state.Releases) != 0 || s.state.LastAttempt != 0 || s.state.LastSuccess != 0 {
					t.Fatal("migration lost choices or retained old cache", s.state)
				}
				if _, e := s.DownloadURL(); e == nil {
					t.Fatal("old cache downloadable before check")
				}
				calls := 0
				s.client.Transport = transportFunc(func(r *http.Request) (*http.Response, error) {
					calls++
					if r.URL.String() != releasesAPI || r.Header.Get("If-None-Match") != "" || r.Header.Get("Authorization") != "" || r.Header.Get("User-Agent") != "AURUM/0.1.0-beta.11" {
						t.Error("bad migrated request", r.URL, r.Header)
					}
					return metadataResponse("["+fixture("v0.1.0-beta.12", AssetName, "")+"]", 200), nil
				})
				result := s.Check(context.Background(), true)
				if calls != 1 || result.Status != "available" || result.Enabled != enabled {
					t.Fatal(result, calls)
				}
				uri, e := s.DownloadURL()
				if e != nil || uri != releaseRoot+"download/v0.1.0-beta.12/AURUM.exe" {
					t.Fatal(uri, e)
				}
				restarted := New(root, "0.1.0-beta.11")
				restarted.now = s.now
				if restarted.state.Repository != repository || restarted.state.ETag != `"canonical"` || restarted.state.Skipped != old.Skipped || restarted.enabled() != enabled {
					t.Fatal("canonical cache or choices not persisted")
				}
				result = restarted.Check(context.Background(), false)
				expected := "disabled"
				if enabled {
					expected = "skipped"
				}
				if result.Status != expected {
					t.Fatal(result, expected)
				}
				for _, rel := range []string{"Daten/journal.json", "Live/live.json", "Leiter/ladder.json"} {
					b, _ := os.ReadFile(filepath.Join(root, rel))
					if string(b) != "existing "+rel {
						t.Fatal("data changed", rel)
					}
				}
			})
		}
	}
}
func TestMigratedCacheCannotOfferAnOfflineDownload(t *testing.T) {
	root := t.TempDir()
	p := filepath.Join(root, "Updates", "preferences.json")
	os.MkdirAll(filepath.Dir(p), 0700)
	old := state{LastAttempt: 1800000000, LastSuccess: 1800000000, ETag: `"old"`, Releases: json.RawMessage("[" + fixture("v0.1.0-beta.12", AssetName, "") + "]")}
	b, _ := json.Marshal(old)
	os.WriteFile(p, b, 0600)
	s := New(root, "0.1.0-beta.11")
	s.now = func() time.Time { return time.Unix(1800000000, 0) }
	calls := 0
	s.client.Transport = transportFunc(func(r *http.Request) (*http.Response, error) { calls++; return metadataResponse("", 500), nil })
	result := s.Check(context.Background(), true)
	if calls != 1 || result.Status != "offline" || result.Offer != nil {
		t.Fatal(result, calls)
	}
	if _, err := s.DownloadURL(); err == nil {
		t.Fatal("stale download enabled")
	}
}

func TestPublishedBeta10MetadataSnapshot(t *testing.T) {
	data, err := os.ReadFile("testdata/public-beta10.json")
	if err != nil {
		t.Fatal(err)
	}
	o, err := selectOffer(data, "0.1.0-beta.9")
	if err != nil || o == nil || o.Version != "v0.1.0-beta.10" || o.DownloadURL != "https://github.com/LowkeyPicks/AURUM-Bet-Tracker/releases/download/v0.1.0-beta.10/AURUM.exe" {
		t.Fatal(o, err)
	}
	if o, err := selectOffer(data, "0.1.0-beta.11"); err != nil || o != nil {
		t.Fatal("older published release offered", o, err)
	}
}
