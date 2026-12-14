package storage

import (
	"os"
	"strings"
	"testing"
)

func TestTeamGoalsBrowserNativeParity(t *testing.T) {
	data, err := os.ReadFile("testdata/team-goals-browser.json")
	if err != nil {
		t.Fatal(err)
	}
	if err = Validate(data); err != nil {
		t.Fatal("Browser/native market mismatch", err)
	}
	store, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	saved, err := store.Save(string(data), "", false)
	if err != nil {
		t.Fatal(err)
	}
	loaded, err := store.Load()
	if err != nil || loaded.Data != string(data) || loaded.Data != saved.Data {
		t.Fatal("Team goal metadata changed", err)
	}
	if err = Validate([]byte(strings.ReplaceAll(string(data), `"sport": "Fußball"`, `"sport": "Handball"`))); err == nil {
		t.Fatal("Football-only combo market accepted for another sport")
	}
}
