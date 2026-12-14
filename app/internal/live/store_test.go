package live

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const fixture = `{"app":"AURUM.Live","version":1,"entries":[{"betId":"one","itemId":"single","jersey":"00","values":{"points":21,"rebounds":5,"assists":3}}]}`

func TestIsolatedStore(t *testing.T) {
	root := t.TempDir()
	journal := filepath.Join(root, "Daten", "journal.json")
	os.MkdirAll(filepath.Dir(journal), 0700)
	os.WriteFile(journal, []byte("PRIVATE JOURNAL UNCHANGED"), 0600)
	s := New(filepath.Join(root, "Live"))
	empty, err := s.Load()
	if err != nil || empty.Data != "" {
		t.Fatal(empty, err)
	}
	first, err := s.Save(fixture, empty.Revision, false)
	if err != nil {
		t.Fatal(err)
	}
	next := strings.Replace(fixture, `"points":21`, `"points":22`, 1)
	second, err := s.Save(next, first.Revision, false)
	if err != nil || second.Recovery != first.Data {
		t.Fatal("backup", err)
	}
	if _, err = s.Save(fixture, first.Revision, false); err == nil {
		t.Fatal("stale save accepted")
	}
	fresh, err := New(s.dir).Load()
	if err != nil || fresh.Data != second.Data {
		t.Fatal("restart", err)
	}
	b, _ := os.ReadFile(journal)
	if string(b) != "PRIVATE JOURNAL UNCHANGED" {
		t.Fatal("journal changed")
	}
	os.WriteFile(s.file(), []byte("broken"), 0600)
	bad, err := s.Load()
	if err != nil || bad.Error == "" || bad.Recovery == "" {
		t.Fatal("corruption", err)
	}
	if _, err = s.Save(fixture, bad.Revision, false); err == nil {
		t.Fatal("corrupt file overwritten")
	}
	r, err := s.Save(bad.Recovery, bad.Revision, true)
	if err != nil || r.Error != "" {
		t.Fatal("recovery", err)
	}
	for i := 0; i < 12; i++ {
		r, err = s.Save(fixture, r.Revision, false)
		if err != nil {
			t.Fatal(err)
		}
	}
	files, _ := filepath.Glob(filepath.Join(s.dir, "Backups", "stand-*.json"))
	if len(files) > 8 {
		t.Fatal("unbounded backups")
	}
	os.Remove(s.file())
	missing, err := s.Load()
	if err != nil || missing.Error == "" {
		t.Fatal("missing file", err)
	}
	if _, err = s.Save(fixture, missing.Revision, false); err == nil {
		t.Fatal("missing file silently replaced")
	}
}
func TestValidation(t *testing.T) {
	if err := Validate([]byte(fixture)); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{`{"app":"AURUM","version":5,"bets":[]}`, strings.Replace(fixture, `"version":1`, `"version":2`, 1), strings.Replace(fixture, `"points":21`, `"points":-1`, 1), strings.Replace(fixture, `"points":21`, `"points":1.5`, 1), strings.Replace(fixture, `"points":21`, `"points":10000`, 1), strings.Replace(fixture, `"points":21`, `"unknown":1`, 1), strings.Replace(fixture, `"jersey":"00"`, `"jersey":"123"`, 1), strings.Replace(fixture, `"betId":"one"`, `"betId":"../one"`, 1), `{"app":"AURUM.Live","version":1,"entries":null}`} {
		if Validate([]byte(bad)) == nil {
			t.Fatalf("invalid accepted %s", bad)
		}
	}
}

func TestManualPropsAndMigration(t *testing.T) {
	s := New(filepath.Join(t.TempDir(), "Live"))
	old, err := s.Save(fixture, "", false)
	if err != nil {
		t.Fatal(err)
	}
	upgraded := `{"app":"AURUM.Live","version":2,"entries":[{"betId":"manual_one","itemId":"standalone","jersey":"0","values":{"points":12}}],"props":[{"id":"one","date":"2026-12-14","player":"Jayson Tatum #0","market":"PRA","side":"over","line":"35.5"}]}`
	got, err := s.Save(upgraded, old.Revision, false)
	if err != nil || got.Recovery != fixture {
		t.Fatal(got, err)
	}
	loaded, err := New(s.dir).Load()
	if err != nil || loaded.Data != upgraded {
		t.Fatal(loaded, err)
	}
	for _, bad := range []string{strings.Replace(upgraded, `"PRA"`, `"1x2"`, 1), strings.Replace(upgraded, `"35.5"`, `"-1"`, 1), strings.Replace(upgraded, `"35.5"`, `"NaN"`, 1), strings.Replace(upgraded, `"35.5"`, `"10000"`, 1), strings.Replace(upgraded, `"2026-12-14"`, `"2026-02-31"`, 1), strings.Replace(upgraded, `"over"`, `"none"`, 1), `{"app":"AURUM.Live","version":2,"entries":[],"props":null}`} {
		if Validate([]byte(bad)) == nil {
			t.Fatal("bad manual prop accepted", bad)
		}
	}
}
