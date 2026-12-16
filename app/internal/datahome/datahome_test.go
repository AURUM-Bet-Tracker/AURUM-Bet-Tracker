package datahome

import (
	"aurum.local/desktop/internal/backup"
	"aurum.local/desktop/internal/entry"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"aurum.local/desktop/internal/analysis"
	"aurum.local/desktop/internal/storage"
)

func write(t *testing.T, root, name string, b []byte) {
	t.Helper()
	path := filepath.Join(root, name)
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, b, 0600); err != nil {
		t.Fatal(err)
	}
}

func contents(t *testing.T, root string) map[string]string {
	t.Helper()
	result := map[string]string{}
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.IsDir() {
			b, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			rel, _ := filepath.Rel(root, path)
			result[rel] = string(b)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func seed(t *testing.T, root string) {
	t.Helper()
	journal := []byte("{\"app\":\"AURUM\",\"version\":5,\"currency\":\"EUR\",\"accent\":\"blue\",\"language\":\"en\",\"bets\":[]}\n")
	write(t, root, "Daten/journal.json", journal)
	write(t, root, "Daten/Backups/vorher.json", journal)
	write(t, root, "Daten/Backups/tag-20261209.json", journal)
	write(t, root, "Analysen/seiten.json", []byte(`{"version":1,"sites":[{"id":"outlier","name":"Outlier","mark":"O","url":"https://app.outlier.bet/NBA/trending/picks","description":"Meine Seite"}]}`))
	write(t, root, "AURUM.log", []byte("AURUM 4.8.0-beta.7 started\nAURUM public 0.1.0-beta.1 started\n"))
	write(t, root, "Analyseprofil/Default/Network/Cookies", []byte{0, 1, 2, 255, 42})
	write(t, root, "Browsercache/Default/Preferences", []byte(`{"language":"en"}`))
	write(t, root, "Live/live.json", []byte(`{"app":"AURUM.Live","version":2,"entries":[{"betId":"old1","itemId":"single","values":{"points":19},"jersey":"0"}],"props":[{"id":"own1","player":"Jayson Tatum","date":"2026-12-15","market":"PRA","side":"over","line":"35.5"}]}`))
	write(t, root, "Leiter/leitern.json", []byte(`{"app":"AURUM.Leiter","version":2,"ladders":[{"id":"ladder1","name":"My ladder","variant":"1.30","odds":"1.42","startCents":500,"goalCents":1000,"completed":1,"checkpoints":[],"stageOdds":[]}]}`))
	write(t, root, "Updates/preferences.json", []byte(`{"enabled":false,"skipped":"v0.1.0-beta.12","repository":"LowkeyPicks/AURUM-Bet-Tracker"}`))
	write(t, root, "Eingabe/workflow.json", entry.Default())
	write(t, root, "Sicherungen/letzter-export.json", []byte(`{"version":1,"at":"2026-12-15T12:00:00Z"}`))
	write(t, root, "Meine eigenen Dateien/Notiz.bin", []byte{0, 255, 42, 128})
	if err := os.MkdirAll(filepath.Join(root, "Analyseprofil/Empty"), 0700); err != nil {
		t.Fatal(err)
	}
}

func TestFreshAndRestartUseNewFolder(t *testing.T) {
	base := t.TempDir()
	home, err := Resolve(base)
	if err != nil || home.Dir != filepath.Join(base, Name) || home.Migrated {
		t.Fatalf("Fresh: %+v %v", home, err)
	}
	if _, err := os.Stat(filepath.Join(base, LegacyName)); !os.IsNotExist(err) {
		t.Fatal("Fresh launch created a legacy folder")
	}
	seed(t, home.Dir)
	before := contents(t, home.Dir)
	restarted, err := Resolve(base)
	if err != nil || restarted != home || !reflect.DeepEqual(before, contents(t, home.Dir)) {
		t.Fatalf("Restart changed data: %+v %v", restarted, err)
	}
}

func TestWholeFolderMigrationPreservesJournalBackupsAndProfiles(t *testing.T) {
	for _, emptyDestination := range []bool{false, true} {
		t.Run(map[bool]string{false: "absent destination", true: "empty destination"}[emptyDestination], func(t *testing.T) {
			base := t.TempDir()
			legacy, current := filepath.Join(base, LegacyName), filepath.Join(base, Name)
			seed(t, legacy)
			before := contents(t, legacy)
			if emptyDestination {
				if err := os.MkdirAll(current, 0700); err != nil {
					t.Fatal(err)
				}
			}
			home, err := Resolve(base)
			if err != nil || home.Dir != current || !home.Migrated {
				t.Fatalf("Migration: %+v %v", home, err)
			}
			if _, err := os.Stat(legacy); !os.IsNotExist(err) {
				t.Fatal("Legacy folder not renamed")
			}
			if !reflect.DeepEqual(before, contents(t, current)) {
				t.Fatal("Moved bytes changed")
			}
			if s, err := os.Stat(filepath.Join(current, "Analyseprofil/Empty")); err != nil || !s.IsDir() {
				t.Fatal("Empty profile directory lost")
			}
			store, err := storage.New(filepath.Join(current, "Daten"))
			if err != nil {
				t.Fatal(err)
			}
			snapshot, err := store.Load()
			if err != nil || snapshot.Error != "" || snapshot.Data != before[filepath.FromSlash("Daten/journal.json")] || snapshot.Recovery != snapshot.Data {
				t.Fatalf("Journal/recovery: %+v %v", snapshot, err)
			}
			catalog := analysis.NewCatalogStore(filepath.Join(current, "Analysen", "seiten.json"))
			if err := catalog.PreserveLegacyDefaults(filepath.Join(current, "AURUM.log")); err != nil {
				t.Fatal(err)
			}
			if site, err := catalog.Find("outlier"); err != nil || site.Description != "Meine Seite" {
				t.Fatal("Saved Outlier lost")
			}
			restarted, err := Resolve(base)
			if err != nil || restarted.Migrated || !reflect.DeepEqual(before, contents(t, current)) {
				t.Fatal("Repeat launch remigrated or rewrote data")
			}
		})
	}
}

func TestTwoNonemptyFoldersNeverMergeOrOverwrite(t *testing.T) {
	base := t.TempDir()
	legacy, current := filepath.Join(base, LegacyName), filepath.Join(base, Name)
	seed(t, legacy)
	seed(t, current)
	write(t, current, "Daten/journal.json", []byte("different newer journal"))
	oldBefore, newBefore := contents(t, legacy), contents(t, current)
	if _, err := Resolve(base); err == nil {
		t.Fatal("Conflicting data silently selected")
	}
	if !reflect.DeepEqual(oldBefore, contents(t, legacy)) || !reflect.DeepEqual(newBefore, contents(t, current)) {
		t.Fatal("Conflict changed user data")
	}
}

func TestRenameFailurePreservesOldDataAndDoesNotStartEmpty(t *testing.T) {
	base := t.TempDir()
	legacy, current := filepath.Join(base, LegacyName), filepath.Join(base, Name)
	seed(t, legacy)
	before := contents(t, legacy)
	home, err := resolve(base, func(from, to string) error {
		if from != legacy || to != current {
			t.Fatal("Wrong migration paths")
		}
		return os.ErrPermission
	})
	if !errors.Is(err, os.ErrPermission) || home.Dir != "" {
		t.Fatalf("Failure not propagated: %+v %v", home, err)
	}
	if !reflect.DeepEqual(before, contents(t, legacy)) {
		t.Fatal("Failed rename changed old data")
	}
	if _, err := os.Stat(current); !os.IsNotExist(err) {
		t.Fatal("Failure left a fresh empty journal root")
	}
}

func TestFilesAndMissingBaseAreNotTreatedAsDataFolders(t *testing.T) {
	if _, err := Resolve(""); err == nil {
		t.Fatal("Empty base accepted")
	}
	for _, name := range []string{Name, PreviousName, LegacyName} {
		base := t.TempDir()
		path := filepath.Join(base, name)
		if err := os.WriteFile(path, []byte("keep"), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := Resolve(base); err == nil {
			t.Fatal("Regular file accepted as data folder")
		}
		if b, _ := os.ReadFile(path); string(b) != "keep" {
			t.Fatal("Existing file changed")
		}
	}
}

func TestMovedStartupLogRetainsOnlyGenuineLegacyDefaults(t *testing.T) {
	for _, test := range []struct {
		log  string
		want int
	}{
		{"AURUM 4.8.0-beta.7 started\n", 6},
		{"AURUM public 0.1.0-beta.1 started\n", 5},
	} {
		base := t.TempDir()
		legacy := filepath.Join(base, LegacyName)
		seed(t, legacy)
		if err := os.Remove(filepath.Join(legacy, "Analysen", "seiten.json")); err != nil {
			t.Fatal(err)
		}
		write(t, legacy, "AURUM.log", []byte(test.log))
		home, err := Resolve(base)
		if err != nil {
			t.Fatal(err)
		}
		catalog := analysis.NewCatalogStore(filepath.Join(home.Dir, "Analysen", "seiten.json"))
		if err := catalog.PreserveLegacyDefaults(filepath.Join(home.Dir, "AURUM.log")); err != nil {
			t.Fatal(err)
		}
		snapshot, err := catalog.Load()
		if err != nil || len(snapshot.Sites) != test.want {
			t.Fatalf("Moved catalog: %+v %v", snapshot, err)
		}
	}
}

func TestBothHistoricalNamesAndEmptyOldSiblings(t *testing.T) {
	for _, oldName := range []string{PreviousName, LegacyName} {
		for _, emptyTarget := range []bool{false, true} {
			t.Run(oldName+map[bool]string{true: " empty target", false: " absent target"}[emptyTarget], func(t *testing.T) {
				base := t.TempDir()
				old, target := filepath.Join(base, oldName), filepath.Join(base, Name)
				seed(t, old)
				// A previous app leaving a second empty root must not block migration.
				other := LegacyName
				if oldName == LegacyName {
					other = PreviousName
				}
				if e := os.MkdirAll(filepath.Join(base, other), 0700); e != nil {
					t.Fatal(e)
				}
				if emptyTarget {
					if e := os.MkdirAll(target, 0700); e != nil {
						t.Fatal(e)
					}
				}
				before := contents(t, old)
				home, e := Resolve(base)
				if e != nil || !home.Migrated || home.Dir != target {
					t.Fatal(home, e)
				}
				if !reflect.DeepEqual(before, contents(t, target)) {
					t.Fatal("Migration lost a domain or profile file")
				}
				if _, e = os.Stat(old); !os.IsNotExist(e) {
					t.Fatal("Migration copied instead of moving the whole root")
				}
				again, e := Resolve(base)
				if e != nil || again.Migrated || again.Dir != target || !reflect.DeepEqual(before, contents(t, target)) {
					t.Fatal("Restart changed migrated data", e)
				}
			})
		}
	}
}
func TestNewRootWithEmptyOlderRootsIsUsable(t *testing.T) {
	base := t.TempDir()
	target := filepath.Join(base, Name)
	seed(t, target)
	before := contents(t, target)
	for _, name := range []string{PreviousName, LegacyName} {
		os.MkdirAll(filepath.Join(base, name), 0700)
	}
	home, e := Resolve(base)
	if e != nil || home.Migrated || home.Dir != target || !reflect.DeepEqual(before, contents(t, target)) {
		t.Fatal(home, e)
	}
}
func TestAllNonemptyRootConflictsLeaveEveryTreeUntouched(t *testing.T) {
	for _, names := range [][]string{{PreviousName, LegacyName}, {Name, PreviousName}, {Name, LegacyName}, {Name, PreviousName, LegacyName}} {
		t.Run(strings.Join(names, " + "), func(t *testing.T) {
			base := t.TempDir()
			before := map[string]map[string]string{}
			for i, name := range names {
				root := filepath.Join(base, name)
				seed(t, root)
				write(t, root, "unique", []byte{byte(i)})
				before[name] = contents(t, root)
			}
			if _, e := Resolve(base); e == nil {
				t.Fatal("Conflict selected one of several real histories")
			}
			for name, want := range before {
				if !reflect.DeepEqual(want, contents(t, filepath.Join(base, name))) {
					t.Fatal("Conflict changed", name)
				}
			}
			if names[0] != Name {
				if _, e := os.Stat(filepath.Join(base, Name)); !os.IsNotExist(e) {
					t.Fatal("Conflict created a fresh empty root")
				}
			}
		})
	}
}
func TestPreviousRootRenameFailureAndDestinationRace(t *testing.T) {
	for _, emptyTarget := range []bool{false, true} {
		base := t.TempDir()
		old, target := filepath.Join(base, PreviousName), filepath.Join(base, Name)
		seed(t, old)
		before := contents(t, old)
		if emptyTarget {
			os.MkdirAll(target, 0700)
		}
		_, e := resolve(base, func(from, to string) error {
			if from != old || to != target {
				t.Fatal("Unexpected paths")
			}
			return os.ErrPermission
		})
		if !errors.Is(e, os.ErrPermission) || !reflect.DeepEqual(before, contents(t, old)) {
			t.Fatal("Denied rename lost old data", e)
		}
		if _, e = os.Stat(target); !os.IsNotExist(e) {
			t.Fatal("Failed rename opened a new data root")
		}
	}
	base := t.TempDir()
	old, target := filepath.Join(base, PreviousName), filepath.Join(base, Name)
	seed(t, old)
	before := contents(t, old)
	_, e := resolve(base, func(from, to string) error {
		if e := os.MkdirAll(to, 0700); e != nil {
			return e
		}
		if e := os.WriteFile(filepath.Join(to, "racing-data"), []byte("keep"), 0600); e != nil {
			return e
		}
		return os.Rename(from, to)
	})
	if e == nil || !reflect.DeepEqual(before, contents(t, old)) {
		t.Fatal("Racing destination overwrote old data")
	}
	b, e := os.ReadFile(filepath.Join(target, "racing-data"))
	if e != nil || string(b) != "keep" {
		t.Fatal("Racing destination overwritten")
	}
}
func TestLinksAreNotFollowedOrMoved(t *testing.T) {
	for _, name := range []string{Name, PreviousName, LegacyName} {
		base, outside := t.TempDir(), t.TempDir()
		seed(t, outside)
		before := contents(t, outside)
		if e := os.Symlink(outside, filepath.Join(base, name)); e != nil {
			t.Skip("Creating symlinks is unavailable")
		}
		if _, e := Resolve(base); e == nil {
			t.Fatal("Link accepted as data root")
		}
		if !reflect.DeepEqual(before, contents(t, outside)) {
			t.Fatal("Link target modified")
		}
	}
}
func TestMigrationPreservesAndRecoversInterruptedCompleteRestore(t *testing.T) {
	base := t.TempDir()
	old := filepath.Join(base, PreviousName)
	seed(t, old)
	before := contents(t, old)
	type fileState struct {
		ID     string `json:"id"`
		Exists bool   `json:"exists"`
		Data   []byte `json:"data"`
	}
	var files []fileState
	for _, d := range []struct{ id, path string }{{"journal", "Daten/journal.json"}, {"props", "Live/live.json"}, {"ladders", "Leiter/leitern.json"}, {"analysis", "Analysen/seiten.json"}, {"updates", "Updates/preferences.json"}, {"entry", "Eingabe/workflow.json"}} {
		files = append(files, fileState{d.id, true, []byte(before[filepath.FromSlash(d.path)])})
	}
	raw, e := json.Marshal(struct {
		Version int         `json:"version"`
		Files   []fileState `json:"files"`
	}{1, files})
	if e != nil {
		t.Fatal(e)
	}
	write(t, old, "Sicherungen/wiederherstellung-aktiv.json", raw)
	write(t, old, "Daten/journal.json", []byte("interrupted partial write"))
	write(t, old, "Live/live.json", []byte("interrupted counter write"))
	home, e := Resolve(base)
	if e != nil {
		t.Fatal(e)
	}
	manager := backup.New(home.Dir, "0.1.0-beta.13")
	if !manager.Pending() {
		t.Fatal("Restore marker lost during root migration")
	}
	if e = manager.Recover(); e != nil {
		t.Fatal(e)
	}
	if !reflect.DeepEqual(before, contents(t, home.Dir)) {
		t.Fatal("Startup recovery after root migration lost prior bytes")
	}
	if _, e = manager.Capture(); e != nil {
		t.Fatal("Migrated and recovered data cannot form a full backup", e)
	}
}
