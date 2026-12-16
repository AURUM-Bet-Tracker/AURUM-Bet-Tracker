package entry

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func fixture(t *testing.T) []byte {
	t.Helper()
	b, e := os.ReadFile("../../testdata/entry-workflow.json")
	if e != nil {
		t.Fatal(e)
	}
	return b
}
func TestUIFixtureRoundtripAndRevision(t *testing.T) {
	b := fixture(t)
	if e := Validate(b); e != nil {
		t.Fatal(e)
	}
	s := New(t.TempDir())
	first, e := s.Load()
	if e != nil {
		t.Fatal(e)
	}
	next, e := s.Save(b, first.Revision)
	if e != nil {
		t.Fatal(e)
	}
	loaded, e := New(filepath.Dir(filepath.Dir(s.file))).Load()
	if e != nil || loaded.Data != string(b) || loaded.Revision != next.Revision {
		t.Fatal("Draft did not survive restart", e)
	}
	if _, e = s.Save(Default(), first.Revision); e == nil {
		t.Fatal("Accepted stale write")
	}
	now, _ := s.Load()
	if now.Data != string(b) {
		t.Fatal("Stale write changed draft")
	}
}
func TestInvalidDraftNeverOverwrites(t *testing.T) {
	s := New(t.TempDir())
	start, _ := s.Load()
	good := fixture(t)
	saved, e := s.Save(good, start.Revision)
	if e != nil {
		t.Fatal(e)
	}
	for _, edit := range []func(*Document){func(d *Document) { d.Draft.Fields["unexpected"] = "x" }, func(d *Document) { d.Draft.Legs[0].ID = "../path" }, func(d *Document) { d.Draft.SavedAt = "yesterday" }, func(d *Document) {
		d.Favorites = []Market{{"Basketball", "player", "Punkte"}, {"Basketball", "player", "Punkte"}}
	}, func(d *Document) { d.Draft.Subject.Kind = "unknown" }, func(d *Document) { d.Draft.NewID = "../invalid" }} {
		var d Document
		if json.Unmarshal(good, &d) != nil {
			t.Fatal("fixture")
		}
		edit(&d)
		raw, _ := json.Marshal(d)
		if _, e = s.Save(raw, saved.Revision); e == nil {
			t.Fatal("Invalid entry accepted")
		}
		after, _ := s.Load()
		if after.Data != saved.Data {
			t.Fatal("Invalid write changed current state")
		}
	}
	if e = Validate([]byte(strings.Repeat("x", MaxBytes+1))); e == nil {
		t.Fatal("Unbounded draft")
	}
}
func TestDamagedFileIsNotSilentlyReset(t *testing.T) {
	root := t.TempDir()
	s := New(root)
	if e := os.MkdirAll(filepath.Dir(s.file), 0700); e != nil {
		t.Fatal(e)
	}
	bad := []byte(`{"broken":`)
	os.WriteFile(s.file, bad, 0600)
	if _, e := s.Load(); e == nil {
		t.Fatal("Damaged file reset silently")
	}
	if _, e := s.Save(Default(), revision(bad)); e == nil {
		t.Fatal("Overwrote damaged draft")
	}
	b, _ := os.ReadFile(s.file)
	if string(b) != string(bad) {
		t.Fatal("Damaged source changed")
	}
}
