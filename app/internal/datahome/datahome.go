// Package datahome resolves the version-independent application data directory.
// Call Resolve before opening data files and while holding the existing shared
// app instance lock, including the lock used by older releases.
package datahome

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const Name = "AURUM-Bet-Tracker"
const PreviousName = "AURUM . Wettjournal"
const LegacyName = "AURUM-Desktop"

type Home struct {
	Dir      string
	Migrated bool
}

func directoryExists(path string) (bool, error) {
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	// Do not move symbolic links or treat a file as an empty data directory.
	if info.Mode()&os.ModeSymlink != 0 {
		return false, fmt.Errorf("Verknüpfungen sind als AURUM-Datenordner nicht erlaubt: %s", path)
	}
	if !info.IsDir() {
		return false, fmt.Errorf("Kein Datenordner: %s", path)
	}
	return true, nil
}

func Resolve(base string) (Home, error) { return resolve(base, os.Rename) }

func resolve(base string, rename func(string, string) error) (Home, error) {
	if base == "" {
		return Home{}, errors.New("Der lokale Datenordner wurde nicht angegeben")
	}
	type candidate struct {
		path           string
		exists, filled bool
	}
	roots := []candidate{{path: filepath.Join(base, Name)}, {path: filepath.Join(base, PreviousName)}, {path: filepath.Join(base, LegacyName)}}
	var filled []string
	// Inspect every known location before creating/removing anything. Empty old
	// siblings are harmless; multiple nonempty roots must never be guessed/merged.
	for i := range roots {
		exists, err := directoryExists(roots[i].path)
		if err != nil {
			return Home{}, err
		}
		roots[i].exists = exists
		if exists {
			entries, err := os.ReadDir(roots[i].path)
			if err != nil {
				return Home{}, err
			}
			roots[i].filled = len(entries) > 0
			if roots[i].filled {
				filled = append(filled, roots[i].path)
			}
		}
	}
	if len(filled) > 1 {
		return Home{}, fmt.Errorf("Es existieren mehrere gefüllte AURUM-Datenordner:\n%s\n\nEs wurde nichts zusammengeführt oder überschrieben. Bitte alle AURUM-Fenster schließen und die Bestände prüfen", strings.Join(filled, "\n"))
	}
	target := roots[0]
	if len(filled) == 0 || filled[0] == target.path {
		if !target.exists {
			if err := os.MkdirAll(target.path, 0700); err != nil {
				return Home{}, err
			}
		}
		return Home{Dir: target.path}, nil
	}
	source := filled[0]
	if target.exists {
		// Only a confirmed empty destination is removed. If another file arrives
		// meanwhile, Remove fails instead of deleting somebody's data.
		if err := os.Remove(target.path); err != nil {
			return Home{}, err
		}
	}
	// Sibling paths stay on the same volume. Rename moves the entire tree, with
	// backups, restore markers, counters, drafts, profiles and permissions intact.
	// A failed move never opens a newly empty journal or starts a partial copy.
	if err := rename(source, target.path); err != nil {
		return Home{}, fmt.Errorf("Der bisherige Datenordner konnte nicht umbenannt werden. Die Daten bleiben unter %s. Bitte alle AURUM-Fenster schließen und erneut versuchen: %w", source, err)
	}
	return Home{Dir: target.path, Migrated: true}, nil
}
