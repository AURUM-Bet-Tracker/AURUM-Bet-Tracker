package updates

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func fixture(tag, asset, uri string) string {
	if uri == "" {
		uri = releaseRoot + "download/" + tag + "/" + asset
	}
	return fmt.Sprintf(`{"tag_name":%q,"published_at":"2026-12-15T12:00:00Z","body":"New features\n<details><summary>Deutsch</summary>Neue Funktionen</details>","assets":[{"name":%q,"state":"uploaded","size":5000,"browser_download_url":%q}]}`, tag, asset, uri)
}
func TestVersionOrder(t *testing.T) {
	for _, c := range [][2]string{{"0.1.0-beta.9", "v0.1.0-beta.10"}, {"0.1.0-beta.10", "0.1.0"}, {"0.1.0", "0.1.1-beta.1"}, {"0.1.0-beta.10.2", "0.1.0-beta.10.11"}, {"1.0.0-1", "1.0.0-alpha"}, {"1.0.0-alpha", "1.0.0-alpha.1"}} {
		a, ok := parseVersion(c[0])
		if !ok {
			t.Fatal(c)
		}
		b, ok := parseVersion(c[1])
		if !ok || compare(a, b) >= 0 || compare(b, a) <= 0 {
			t.Fatal(c)
		}
	}
	a, _ := parseVersion("v0.1.0-beta.10+one")
	b, _ := parseVersion("0.1.0-beta.10+two")
	if compare(a, b) != 0 {
		t.Fatal("build metadata")
	}
	for _, s := range []string{"", "1.2", "0.1.0-beta.01", "01.0.0", "1.0.0-a..b", "1.0.0+build..x", "v0.1.0/evil", "0.1.0-beta.999/../../../", "0.1.0\n"} {
		if _, ok := parseVersion(s); ok {
			t.Fatal(s)
		}
	}
}
func TestSelectionIsVersionSortedAndProductSpecific(t *testing.T) {
	data := "[" + fixture("v0.1.0-beta.9", AssetName, "") + "," + fixture("v0.1.0-beta.11", "LowkeyPicks.exe", "") + "," + fixture("v0.1.0-beta.10", AssetName, "") + "]"
	o, e := selectOffer([]byte(data), "0.1.0-beta.9")
	if e != nil || o == nil || o.Version != "v0.1.0-beta.10" {
		t.Fatal(o, e)
	}
	if o, e := selectOffer([]byte(data), "0.1.0-beta.10"); e != nil || o != nil {
		t.Fatal(o, e)
	}
}
func TestUntrustedAndIncompleteReleasesIgnored(t *testing.T) {
	valid := fixture("v0.1.0-beta.10", AssetName, "")
	for _, s := range []string{fixture("v0.1.0-beta.11", AssetName, "https://evil.test/AURUM.exe"), fixture("v0.1.0-beta.11", AssetName, releaseRoot+"download/v0.1.0-beta.11/LowkeyPicks.exe"), strings.Replace(valid, `"size":5000`, `"size":0`, 1), strings.Replace(valid, `"uploaded"`, `"new"`, 1), strings.Replace(valid, `"published_at":`, `"draft":true,"published_at":`, 1), fixture("not-a-version", AssetName, "")} {
		o, e := selectOffer([]byte("["+s+"]"), "0.1.0-beta.9")
		if e != nil || o != nil {
			t.Fatal(s, o, e)
		}
	}
	if _, e := selectOffer([]byte(`<html>no</html>`), "0.1.0-beta.9"); e == nil {
		t.Fatal("HTML accepted")
	}
}
func testService(t *testing.T, h http.HandlerFunc) (*Service, *atomic.Int32, *int64) {
	t.Helper()
	var n atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n.Add(1)
		if r.Method != "GET" || r.Header.Get("User-Agent") != "AURUM/0.1.0-beta.9" || r.Header.Get("Authorization") != "" {
			t.Error("unexpected request", r)
		}
		h(w, r)
	}))
	t.Cleanup(server.Close)
	s := New(t.TempDir(), "0.1.0-beta.9")
	s.endpoint = server.URL
	now := int64(1800000000)
	s.now = func() time.Time { return time.Unix(now, 0) }
	return s, &n, &now
}
func TestCacheSkipDisabledAndManual(t *testing.T) {
	data := "[" + fixture("v0.1.0-beta.10", AssetName, "") + "]"
	s, n, now := testService(t, func(w http.ResponseWriter, r *http.Request) { w.Header().Set("ETag", `"one"`); fmt.Fprint(w, data) })
	ctx := context.Background()
	if _, e := s.DownloadURL(); e == nil {
		t.Fatal("no offer downloadable")
	}
	first := s.Check(ctx, false)
	if first.Status != "available" || n.Load() != 1 {
		t.Fatal(first, n.Load())
	}
	if s.Check(ctx, false).Status != "available" || n.Load() != 1 {
		t.Fatal("cache")
	}
	if _, e := s.Preferences(nil, true); e != nil {
		t.Fatal(e)
	}
	if s.Check(ctx, false).Status != "skipped" {
		t.Fatal("skip")
	}
	if s.Check(ctx, true).Status != "available" || n.Load() != 1 {
		t.Fatal("manual must show skipped cached update")
	}
	off := false
	if _, e := s.Preferences(&off, false); e != nil {
		t.Fatal(e)
	}
	if s.Check(ctx, false).Status != "disabled" || n.Load() != 1 {
		t.Fatal("auto off")
	}
	*now += 61
	if s.Check(ctx, true).Status != "available" || n.Load() != 2 {
		t.Fatal("manual while auto off")
	}
	uri, e := s.DownloadURL()
	if e != nil || uri != releaseRoot+"download/v0.1.0-beta.10/AURUM.exe" {
		t.Fatal(uri, e)
	}
	restarted := New(filepath.Dir(filepath.Dir(s.path)), s.current)
	restarted.now = s.now
	if restarted.Status().Enabled || restarted.Status().Skipped != "v0.1.0-beta.10" {
		t.Fatal("preferences lost")
	}
}
func TestPersistenceETagAndNoJournalChanges(t *testing.T) {
	s, n, now := testService(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("If-None-Match") == `"a"` {
			w.WriteHeader(304)
			return
		}
		w.Header().Set("ETag", `"a"`)
		fmt.Fprint(w, "["+fixture("v0.1.0-beta.10", AssetName, "")+"]")
	})
	root := filepath.Dir(filepath.Dir(s.path))
	journal := filepath.Join(root, "journal.json")
	os.WriteFile(journal, []byte("existing journal"), 0600)
	s.Check(context.Background(), false)
	restarted := New(root, s.current)
	restarted.endpoint = s.endpoint
	restarted.now = s.now
	if r := restarted.Check(context.Background(), false); r.Status != "available" || !r.Cached || n.Load() != 1 {
		t.Fatal(r)
	}
	*now += 6*3600 + 1
	if r := restarted.Check(context.Background(), false); r.Status != "available" || n.Load() != 2 {
		t.Fatal(r)
	}
	b, _ := os.ReadFile(journal)
	if string(b) != "existing journal" {
		t.Fatal("journal mutated")
	}
	var saved state
	b, _ = os.ReadFile(s.path)
	if json.Unmarshal(b, &saved) != nil || len(saved.Releases) == 0 {
		t.Fatal("no saved cache")
	}
}
func TestNetworkFailuresAndLimits(t *testing.T) {
	for _, code := range []int{403, 429, 500} {
		t.Run(fmt.Sprint(code), func(t *testing.T) {
			s, n, _ := testService(t, func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(code) })
			got := s.Check(context.Background(), true)
			expected := "offline"
			if code == 403 || code == 429 {
				expected = "limited"
			}
			if got.Status != expected {
				t.Fatal(got)
			}
			s.Check(context.Background(), true)
			if n.Load() != 1 {
				t.Fatal("failure retry flooded API")
			}
		})
	}
	s, _, _ := testService(t, func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, strings.Repeat("x", 1024*1024+1)) })
	if s.Check(context.Background(), true).Status != "invalid" {
		t.Fatal("oversized response")
	}
}
func TestCancellationRedirectAndBadPreferences(t *testing.T) {
	s, _, _ := testService(t, func(w http.ResponseWriter, r *http.Request) { <-r.Context().Done() })
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if s.Check(ctx, true).Status != "offline" {
		t.Fatal("timeout")
	}
	s2, _, _ := testService(t, func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, "https://evil.test/", 302) })
	if s2.Check(context.Background(), true).Status != "offline" {
		t.Fatal("redirect")
	}
	root := t.TempDir()
	os.MkdirAll(filepath.Join(root, "Updates"), 0700)
	os.WriteFile(filepath.Join(root, "Updates", "preferences.json"), []byte("broken cache"), 0600)
	bad := New(root, "0.1.0-beta.9")
	if !bad.Status().Enabled || bad.Status().Warning != "preferences" {
		t.Fatal("non-critical prefs damaged app")
	}
}

func TestParallelChecksReuseOneRequest(t *testing.T) {
	s, n, _ := testService(t, func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "["+fixture("v0.1.0-beta.10", AssetName, "")+"]")
	})
	done := make(chan Result, 8)
	for i := 0; i < 8; i++ {
		go func() { done <- s.Check(context.Background(), false) }()
	}
	for i := 0; i < 8; i++ {
		if r := <-done; r.Status != "available" {
			t.Fatal(r)
		}
	}
	if n.Load() != 1 {
		t.Fatal("duplicate startup calls", n.Load())
	}
}
