package backup

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"aurum.local/desktop/internal/storage"
)

func populated(t *testing.T) *Manager {
	t.Helper()
	m := New(t.TempDir(), "0.1.0-beta.12+backup.1")
	files := map[string]string{
		"Daten/journal.json":       `{"app":"AURUM","version":5,"currency":"USD","language":"en","accent":"blue","designTheme":"court","stakePresetsCents":[500,1700],"bets":[{"id":"b1","date":"2026-12-15","event":"Tatum","eventType":"player","selection":"Over 20.5 Points","market":"Punkte","side":"over","line":"20.5","sport":"Basketball","status":"pending","odds":"1.5","stakeCents":5000}]}`,
		"Live/live.json":           `{"app":"AURUM.Live","version":2,"entries":[{"betId":"b1","itemId":"single","jersey":"0","values":{"points":19}}],"props":[{"id":"own1","date":"2026-12-15","player":"Jayson Tatum","market":"PRA","side":"over","line":"35.5"}]}`,
		"Leiter/leitern.json":      `{"app":"AURUM.Leiter","version":2,"ladders":[{"id":"l1","name":"My ladder","variant":"1.30","odds":"1.42","startCents":500,"goalCents":1000,"completed":1,"checkpoints":[],"stageOdds":[{"stage":2,"odds":"1.60"}]}]}`,
		"Analysen/seiten.json":     `{"version":1,"sites":[{"id":"own","name":"My research","url":"https://example.com/stats","description":"My note"}]}`,
		"Updates/preferences.json": `{"repository":"LowkeyPicks/AURUM-Bet-Tracker","enabled":false,"skipped":"v0.1.0-beta.99","releases":[],"etag":"do-not-export-cache"}`,
	}
	for name, text := range files {
		if e := m.put(filepath.Join(m.root, name), []byte(text)); e != nil {
			t.Fatal(e)
		}
	}
	return m
}
func sameFiles(t *testing.T, m *Manager, before []fileState) {
	t.Helper()
	after, e := m.readFiles()
	if e != nil || !reflect.DeepEqual(before, after) {
		t.Fatalf("Data changed unexpectedly: %v", e)
	}
}
func TestFullExportRestoreAndPrevious(t *testing.T) {
	source := populated(t)
	snap, e := source.Capture()
	if e != nil {
		t.Fatal(e)
	}
	b, e := Decode([]byte(snap.Data))
	if e != nil {
		t.Fatal(e)
	}
	i := info(b)
	if i.Bets != 1 || i.Props != 1 || i.Counters != 1 || i.Ladders != 1 || i.Sites != 1 || i.Currency != "USD" {
		t.Fatal(i)
	}
	if strings.Contains(snap.Data, "do-not-export-cache") || b.Updates.Enabled {
		t.Fatal("cache leaked or preference changed")
	}
	dest := New(t.TempDir(), "0.1.0-beta.12+backup.1")
	old, e := dest.Capture()
	if e != nil {
		t.Fatal(e)
	}
	preview, e := dest.Inspect([]byte(snap.Data))
	if e != nil {
		t.Fatal(e)
	}
	if e = dest.Restore([]byte(snap.Data), preview.Revision); e != nil {
		t.Fatal(e)
	}
	out, e := dest.Capture()
	if e != nil {
		t.Fatal(e)
	}
	got, _ := Decode([]byte(out.Data))
	if string(got.Journal) != string(b.Journal) || string(got.PlayerProps) != string(b.PlayerProps) || string(got.Ladders) != string(b.Ladders) || string(got.Analysis) != string(b.Analysis) || !reflect.DeepEqual(got.Updates, b.Updates) {
		t.Fatal("A domain was lost")
	}
	previous, e := dest.Previous()
	if e != nil {
		t.Fatal(e)
	}
	prior, _ := Decode([]byte(previous.Data))
	empty, _ := Decode([]byte(old.Data))
	if string(prior.Journal) != string(empty.Journal) || len(prior.PlayerProps) == 0 {
		t.Fatal("Previous full state missing")
	}
	reloaded := New(dest.root, "0.1.0-beta.12+backup.1")
	if e = reloaded.Recover(); e != nil {
		t.Fatal(e)
	}
	if _, e = reloaded.Capture(); e != nil {
		t.Fatal(e)
	}
	stamp, e := reloaded.NoteExport()
	if e != nil || reloaded.LastExport() != stamp {
		t.Fatal("Full export timestamp not retained", e)
	}
}
func TestEveryInvalidSectionRejectsBeforeWrites(t *testing.T) {
	m := populated(t)
	before, _ := m.readFiles()
	s, _ := m.Capture()
	for _, key := range []string{"journal", "playerProps", "ladders", "analysis", "updates"} {
		t.Run(key, func(t *testing.T) {
			var b map[string]json.RawMessage
			_ = json.Unmarshal([]byte(s.Data), &b)
			b[key] = json.RawMessage(`{}`)
			raw, _ := json.Marshal(b)
			if _, e := m.Inspect(raw); e == nil {
				t.Fatal("Invalid domain accepted")
			}
			if e := m.Restore(raw, s.Revision); e == nil {
				t.Fatal("Invalid restore accepted")
			}
			sameFiles(t, m, before)
		})
	}
	for _, raw := range [][]byte{[]byte(`{`), append([]byte(s.Data), []byte(` {}`)...), []byte(strings.Replace(s.Data, `"version": 1`, `"version": 99`, 1)), []byte(strings.Replace(s.Data, `https://example.com/stats`, `file:///etc/passwd`, 1))} {
		if e := m.Restore(raw, s.Revision); e == nil {
			t.Fatal("Invalid file accepted")
		}
		sameFiles(t, m, before)
	}
}
func TestStalePreviewAndCacheOnlyChanges(t *testing.T) {
	m := populated(t)
	s, _ := m.Capture()
	before, _ := m.readFiles()
	path := filepath.Join(m.root, "Updates/preferences.json")
	raw, _ := os.ReadFile(path)
	raw = []byte(strings.Replace(string(raw), "do-not-export-cache", "different-network-cache", 1))
	_ = storage.AtomicWrite(path, raw)
	p, e := m.Inspect([]byte(s.Data))
	if e != nil || p.Revision != s.Revision {
		t.Fatal("Network cache invalidated preview", e)
	}
	if e = m.Restore([]byte(s.Data), s.Revision); e != nil {
		t.Fatal(e)
	}
	current, _ := m.Capture()
	j := filepath.Join(m.root, "Daten/journal.json")
	_ = storage.AtomicWrite(j, []byte(strings.Replace(string(before[0].Data), "Tatum", "Other player", 1)))
	files, _ := m.readFiles()
	if e = m.Restore([]byte(current.Data), current.Revision); e == nil {
		t.Fatal("Stale overwrite accepted")
	}
	sameFiles(t, m, files)
}
func TestWriteFailureRollsBackEveryDomain(t *testing.T) {
	source := populated(t)
	incoming, _ := source.Capture()
	for fail := 1; fail <= len(source.domains()); fail++ {
		t.Run(string(rune('0'+fail)), func(t *testing.T) {
			m := New(t.TempDir(), source.version)
			before, _ := m.readFiles()
			p, _ := m.Inspect([]byte(incoming.Data))
			count := 0
			failed := false
			m.write = func(path string, data []byte) error {
				for _, d := range m.domains() {
					if path == filepath.Join(m.root, d.path) {
						count++
						if count == fail && !failed {
							failed = true
							return errors.New("disk full")
						}
					}
				}
				return storage.AtomicWrite(path, data)
			}
			if e := m.Restore([]byte(incoming.Data), p.Revision); e == nil {
				t.Fatal("Injected failure ignored")
			}
			sameFiles(t, m, before)
			if m.Pending() {
				t.Fatal("Rollback marker left after successful rollback")
			}
		})
	}
}
func TestInterruptedRestoreIsRecoveredAtStartup(t *testing.T) {
	m := populated(t)
	before, _ := m.readFiles()
	tx := transaction{Version: 1, Files: before}
	raw, _ := json.Marshal(tx)
	if e := m.put(m.marker(), raw); e != nil {
		t.Fatal(e)
	}
	_ = storage.AtomicWrite(filepath.Join(m.root, "Daten/journal.json"), []byte(`{"partial":true}`))
	if _, e := m.Capture(); e == nil {
		t.Fatal("Export accepted mixed state")
	}
	fresh := New(m.root, m.version)
	if e := fresh.Recover(); e != nil {
		t.Fatal(e)
	}
	sameFiles(t, fresh, before)
	if fresh.Pending() {
		t.Fatal("Recovery did not clear marker")
	}
}
func TestFailedRollbackBlocksUntilRecovery(t *testing.T) {
	source := populated(t)
	incoming, _ := source.Capture()
	m := populated(t)
	before, _ := m.readFiles()
	p, _ := m.Inspect([]byte(incoming.Data))
	count := 0
	m.write = func(path string, b []byte) error {
		count++
		if count >= 4 {
			return errors.New("persistent disk failure")
		}
		return storage.AtomicWrite(path, b)
	}
	if e := m.Restore([]byte(incoming.Data), p.Revision); e == nil {
		t.Fatal("Failed import succeeded")
	}
	if !m.Pending() {
		t.Fatal("Incomplete rollback was not recorded")
	}
	fresh := New(m.root, m.version)
	if e := fresh.Recover(); e != nil {
		t.Fatal(e)
	}
	sameFiles(t, fresh, before)
}
func TestRejectsSymlinkAndOversize(t *testing.T) {
	source := populated(t)
	incoming, _ := source.Capture()
	m := New(t.TempDir(), source.version)
	outside := t.TempDir()
	if e := os.Symlink(outside, filepath.Join(m.root, "Live")); e == nil {
		if _, e = m.Inspect([]byte(incoming.Data)); e == nil {
			t.Fatal("Symlink path accepted")
		}
	}
	if _, e := Decode(make([]byte, MaxBytes+1)); e == nil {
		t.Fatal("Oversized data accepted")
	}
}

func TestCorruptSourceIsNeverExportedAndValidImportCanRepairIt(t *testing.T) {
	source := populated(t)
	incoming, e := source.Capture()
	if e != nil {
		t.Fatal(e)
	}
	dest := populated(t)
	path := filepath.Join(dest.root, "Live/live.json")
	if e = dest.put(path, []byte(`{"broken":`)); e != nil {
		t.Fatal(e)
	}
	before, _ := dest.readFiles()
	if _, e = dest.Capture(); e == nil {
		t.Fatal("Damaged data exported as complete")
	}
	preview, e := dest.Inspect([]byte(incoming.Data))
	if e != nil {
		t.Fatal(e)
	}
	sameFiles(t, dest, before)
	if e = dest.Restore([]byte(incoming.Data), preview.Revision); e != nil {
		t.Fatal(e)
	}
	if _, e = dest.Capture(); e != nil {
		t.Fatalf("Valid backup failed to repair data: %v", e)
	}
}
func TestInvalidUpdateVersionCannotSilentlyLoseSkipPreference(t *testing.T) {
	m := populated(t)
	snap, _ := m.Capture()
	for _, tag := range []string{"v01.1.1", "0.1.0-beta.01", "0.1.0..1", "99999999999999999999999999.0.0"} {
		var b Bundle
		if e := json.Unmarshal([]byte(snap.Data), &b); e != nil {
			t.Fatal(e)
		}
		b.Updates.Skipped = tag
		raw, _ := json.Marshal(b)
		if _, e := Decode(raw); e == nil {
			t.Fatalf("Accepted an updater-incompatible version %s", tag)
		}
	}
}

func TestCompleteBackupIncludesEntryAndReadsOlderBundle(t *testing.T) {
	source := populated(t)
	file, e := os.ReadFile("../../testdata/entry-workflow.json")
	if e != nil {
		t.Fatal(e)
	}
	if e = source.put(filepath.Join(source.root, "Eingabe/workflow.json"), file); e != nil {
		t.Fatal(e)
	}
	snap, e := source.Capture()
	if e != nil {
		t.Fatal(e)
	}
	b, e := Decode([]byte(snap.Data))
	if e != nil {
		t.Fatal(e)
	}
	if len(b.Entry) == 0 {
		t.Fatal("Entry workflow omitted")
	}
	target := populated(t)
	preview, e := target.Inspect([]byte(snap.Data))
	if e != nil {
		t.Fatal(e)
	}
	if e = target.Restore([]byte(snap.Data), preview.Revision); e != nil {
		t.Fatal(e)
	}
	got, e := os.ReadFile(filepath.Join(target.root, "Eingabe/workflow.json"))
	if e != nil || string(got) != string(b.Entry) {
		t.Fatal("Draft/favourites not restored", e)
	}
	b.Entry = nil
	old, _ := json.Marshal(b)
	preview, e = target.Inspect(old)
	if e != nil {
		t.Fatal(e)
	}
	if e = target.Restore(old, preview.Revision); e != nil {
		t.Fatal(e)
	}
	kept, _ := os.ReadFile(filepath.Join(target.root, "Eingabe/workflow.json"))
	if string(kept) != string(got) {
		t.Fatal("Old backup destroyed new entry preferences")
	}
}
