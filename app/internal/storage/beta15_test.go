package storage

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestFormat6SettlementAndPreferences(t *testing.T) {
	raw := map[string]any{"app": "AURUM", "version": 6, "currency": "EUR", "oddsFormat": "american", "dateBasis": "settled", "entryDefaults": map[string]any{"sport": "Basketball", "kind": "player"}, "bets": []any{map[string]any{"id": "settled", "type": "single", "date": "2026-12-16", "settledDate": "2026-12-17", "event": "Player", "selection": "Over 17.5", "sport": "Basketball", "status": "won", "stakeCents": 5000, "odds": "1.4", "bookedOdds": "1.9", "settlementReason": "cashout", "profitOverrideCents": 2000}}}
	encode := func() []byte {
		b, e := json.Marshal(raw)
		if e != nil {
			t.Fatal(e)
		}
		return b
	}
	b := encode()
	if err := Validate(b); err != nil {
		t.Fatal(err)
	}
	store, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if _, err = store.Save(string(b), "", false); err != nil {
		t.Fatal(err)
	}
	snapshot, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if snapshot.Data != string(b) {
		t.Fatal("New settlement fields or preferences lost during native persistence")
	}
	for _, change := range []struct {
		key   string
		value any
	}{{"version", 7}, {"oddsFormat", "fractional"}, {"dateBasis", "guessed"}} {
		old := raw[change.key]
		raw[change.key] = change.value
		if Validate(encode()) == nil {
			t.Fatalf("Accepted invalid %s", change.key)
		}
		raw[change.key] = old
	}
	bet := raw["bets"].([]any)[0].(map[string]any)
	for _, bad := range []string{"2026-02-30", "2026-12-17oops", "1800-01-01"} {
		bet["settledDate"] = bad
		if Validate(encode()) == nil {
			t.Fatalf("Accepted invalid date %s", bad)
		}
	}
	bet["settledDate"] = "2026-12-17"
	bet["status"] = "pending"
	delete(bet, "profitOverrideCents")
	if Validate(encode()) == nil {
		t.Fatal("Pending bet has a settlement date")
	}
	delete(bet, "settledDate")
	delete(bet, "settlementReason")
	bet["status"] = "won"
	if Validate(encode()) != nil {
		t.Fatal("Legacy unknown settlement date must remain readable")
	}
	for _, bad := range []string{"-111", "NaN", "0.5", "1001"} {
		bet["bookedOdds"] = bad
		if Validate(encode()) == nil {
			t.Fatalf("Accepted invalid booked quote %s", bad)
		}
	}
}

func TestFormat6MigrationRetainsOriginal(t *testing.T) {
	store, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	original := `{"app":"AURUM","version":5,"currency":"EUR","bets":[]}`
	before, err := store.Save(original, "", false)
	if err != nil {
		t.Fatal(err)
	}
	updated := `{"app":"AURUM","version":6,"currency":"EUR","oddsFormat":"american","dateBasis":"settled","bets":[]}`
	if _, err = store.Save(updated, before.Revision, false); err != nil {
		t.Fatal(err)
	}
	paths, err := filepath.Glob(filepath.Join(store.Dir, "Backups", "migration-v5-*.json"))
	if err != nil || len(paths) != 1 {
		t.Fatalf("Missing preserved v5 snapshot: %v", paths)
	}
	b, err := os.ReadFile(paths[0])
	if err != nil || string(b) != original {
		t.Fatal("Migration did not retain the exact original bytes")
	}
}
