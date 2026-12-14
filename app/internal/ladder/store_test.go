package ladder

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func fixture(t *testing.T, completed int) string {
	t.Helper()
	d := Document{App: "AURUM.Leiter", Version: 1, Ladders: []Plan{{ID: "one", Name: "Leiter", Variant: "1.50", Odds: "1.50", Start: 500, Goal: 50100, Completed: completed, Points: []Checkpoint{{2530, 500}, {4567, 500}, {13725, 725}, {19500, 1500}, {27000, 2000}, {37500, 4100}}}}}
	b, err := json.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
func TestReferenceAndVariants(t *testing.T) {
	var d Document
	_ = json.Unmarshal([]byte(fixture(t, 0)), &d)
	p := d.Ladders[0]
	n, e := stages(p)
	if e != nil || n != 13 {
		t.Fatalf("1.50: %d %v", n, e)
	}
	p.Variant = "1.30"
	p.Odds = "1.30"
	n, e = stages(p)
	if e != nil || n != 20 {
		t.Fatalf("1.30: %d %v", n, e)
	}
}
func TestStoreIsolationAckAndRecovery(t *testing.T) {
	root := t.TempDir()
	journal := filepath.Join(root, "Daten", "journal.json")
	_ = os.MkdirAll(filepath.Dir(journal), 0700)
	original := []byte(`{"PRIVATE":"UNCHANGED"}`)
	_ = os.WriteFile(journal, original, 0600)
	s := New(filepath.Join(root, "Leiter"))
	empty, err := s.Load()
	if err != nil || empty.Data != "" {
		t.Fatal(empty, err)
	}
	first, err := s.Save(fixture(t, 0), empty.Revision, false)
	if err != nil {
		t.Fatal(err)
	}
	second, err := s.Save(fixture(t, 4), first.Revision, false)
	if err != nil {
		t.Fatal(err)
	}
	if second.Recovery != first.Data {
		t.Fatal("missing backup")
	}
	if _, err = s.Save(fixture(t, 1), first.Revision, false); err == nil {
		t.Fatal("stale revision accepted")
	}
	fresh := New(s.dir)
	loaded, err := fresh.Load()
	if err != nil || loaded.Data != second.Data {
		t.Fatal("restart", err)
	}
	got, _ := os.ReadFile(journal)
	if string(got) != string(original) {
		t.Fatal("journal modified")
	}
	if _, err = s.Save(`{"app":"AURUM","version":5,"bets":[]}`, second.Revision, false); err == nil {
		t.Fatal("journal backup accepted")
	}
	_ = os.WriteFile(s.file(), []byte("broken"), 0600)
	bad, err := s.Load()
	if err != nil || bad.Error == "" || bad.Recovery == "" {
		t.Fatal("corruption not visible")
	}
	if _, err = s.Save(fixture(t, 0), bad.Revision, false); err == nil {
		t.Fatal("corrupt file overwritten")
	}
	restored, err := s.Save(bad.Recovery, bad.Revision, true)
	if err != nil || restored.Error != "" {
		t.Fatal("explicit recovery", err)
	}
	_ = os.Remove(s.file())
	missing, err := s.Load()
	if err != nil || missing.Error == "" {
		t.Fatal("missing file not visible")
	}
	if _, err = s.Save(fixture(t, 0), missing.Revision, false); err == nil {
		t.Fatal("missing file replaced implicitly")
	}
}
func TestValidationBoundsAndHistory(t *testing.T) {
	for _, bad := range []string{strings.Replace(fixture(t, 0), `"completed":0`, `"completed":81`, 1), strings.Replace(fixture(t, 0), `"odds":"1.50"`, `"odds":"1"`, 1), `{"app":"AURUM.Leiter","version":1,"ladders":null}`} {
		if Validate([]byte(bad)) == nil {
			t.Fatal("invalid plan accepted")
		}
	}
	s := New(filepath.Join(t.TempDir(), "Leiter"))
	r, _ := s.Load()
	for i := 0; i < 15; i++ {
		var err error
		r, err = s.Save(fixture(t, i%14), r.Revision, false)
		if err != nil {
			t.Fatal(err)
		}
	}
	files, _ := filepath.Glob(filepath.Join(s.dir, "Backups", "stand-*.json"))
	if len(files) > 8 {
		t.Fatal("unbounded backups")
	}
}

func TestStageQuotesAndLegacyMigration(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "testdata", "ladder-stages.json"))
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Plan   Plan `json:"plan"`
		Stages int  `json:"stages"`
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for i, c := range cases {
		got, err := stages(c.Plan)
		if err != nil || got != c.Stages {
			t.Fatalf("quote fixture %d: stages %d want %d, %v", i, got, c.Stages, err)
		}
		doc := Document{App: "AURUM.Leiter", Version: 2, Ladders: []Plan{c.Plan}}
		encoded, _ := json.Marshal(doc)
		if err := Validate(encoded); err != nil {
			t.Fatalf("fixture %d: %v", i, err)
		}
	}
	s := New(filepath.Join(t.TempDir(), "Leiter"))
	first, err := s.Save(fixture(t, 4), "", false)
	if err != nil {
		t.Fatal(err)
	}
	var migrated Document
	_ = json.Unmarshal([]byte(first.Data), &migrated)
	migrated.Version = 2
	migrated.Ladders[0].StageOdds = []StageQuote{{Stage: 1, Odds: "1.40"}}
	updated, _ := json.Marshal(migrated)
	second, err := s.Save(string(updated), first.Revision, false)
	if err != nil {
		t.Fatal(err)
	}
	if second.Recovery != first.Data {
		t.Fatal("legacy ladder backup not preserved")
	}
	loaded, err := New(s.dir).Load()
	if err != nil || loaded.Error != "" || loaded.Data != second.Data {
		t.Fatal("stage quotes lost across restart", err)
	}
	for _, bad := range []string{
		strings.Replace(string(updated), `"version":2`, `"version":1`, 1),
		strings.Replace(string(updated), `"version":2`, `"version":3`, 1),
		strings.Replace(string(updated), `"stage":1`, `"stage":0`, 1),
		strings.Replace(string(updated), `"stage":1`, `"stage":80`, 1),
		strings.Replace(string(updated), `"odds":"1.40"`, `"odds":"1.001"`, 1),
	} {
		if Validate([]byte(bad)) == nil {
			t.Fatalf("invalid stage quotes accepted: %s", bad)
		}
	}
	migrated.Ladders[0].StageOdds = append(migrated.Ladders[0].StageOdds, StageQuote{Stage: 1, Odds: "1.60"})
	bad, _ := json.Marshal(migrated)
	if Validate(bad) == nil {
		t.Fatal("duplicate quote stages accepted")
	}
}
