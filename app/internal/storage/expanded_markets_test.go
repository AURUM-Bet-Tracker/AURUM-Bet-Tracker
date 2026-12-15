package storage

import (
	"os"
	"strings"
	"testing"
)

func TestExpandedMarketsAllBrowserRecords(t *testing.T) {
	data, err := os.ReadFile("testdata/expanded-markets-browser.json")
	if err != nil {
		t.Fatal(err)
	}
	if err = Validate(data); err != nil {
		t.Fatal("Browser/native market catalogue mismatch", err)
	}
	legacyNBA := strings.ReplaceAll(string(data), `"sport": "Basketball"`, `"sport": "NBA"`)
	if err = Validate([]byte(legacyNBA)); err != nil {
		t.Fatal("NBA alias must accept old and expanded basketball markets", err)
	}
	s, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	saved, err := s.Save(string(data), "", false)
	if err != nil {
		t.Fatal(err)
	}
	loaded, err := s.Load()
	if err != nil || loaded.Data != string(data) || saved.Data != loaded.Data {
		t.Fatal("Expanded market persistence failed", err)
	}
	bad := strings.ReplaceAll(string(data), `"sport": "Darts"`, `"sport": "BadSport"`)
	if Validate([]byte(bad)) == nil {
		t.Fatal("Invalid sport accepted")
	}
}
