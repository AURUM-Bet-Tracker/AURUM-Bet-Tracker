// Package live stores manual progress independently from all journal results.
package live

import (
	"aurum.local/desktop/internal/storage"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

const MaxBytes = 2 * 1024 * 1024

type Entry struct {
	BetID  string         `json:"betId"`
	ItemID string         `json:"itemId"`
	Jersey string         `json:"jersey"`
	Values map[string]int `json:"values"`
}
type Prop struct {
	ID     string `json:"id"`
	Date   string `json:"date"`
	Player string `json:"player"`
	Market string `json:"market"`
	Side   string `json:"side"`
	Line   string `json:"line"`
}
type Document struct {
	App     string  `json:"app"`
	Version int     `json:"version"`
	Entries []Entry `json:"entries"`
	Props   []Prop  `json:"props"`
}
type Snapshot struct {
	Data     string `json:"data"`
	Revision string `json:"revision"`
	Recovery string `json:"recovery"`
	File     string `json:"file"`
	Error    string `json:"error,omitempty"`
}
type Store struct {
	dir string
	mu  sync.Mutex
}

func New(dir string) *Store { return &Store{dir: dir} }

var idPattern = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,100}$`)
var jerseyPattern = regexp.MustCompile(`^\d{0,2}$`)

func Validate(data []byte) error {
	if len(data) > MaxBytes {
		return errors.New("Live-Datei ist zu groß")
	}
	var d Document
	if err := json.Unmarshal(data, &d); err != nil {
		return fmt.Errorf("Ungültige Live-Datei: %w", err)
	}
	if d.App != "AURUM.Live" || (d.Version != 1 && d.Version != 2) || d.Entries == nil || len(d.Entries) > 10000 || d.Version == 2 && d.Props == nil || d.Version == 1 && d.Props != nil || len(d.Props) > 200 {
		return errors.New("Dies ist keine unterstützte Live-Sicherung.")
	}
	allowed := map[string]bool{"points": true, "rebounds": true, "assists": true, "threes": true, "steals": true, "blocks": true, "turnovers": true, "custom": true}
	seen := map[string]bool{}
	for _, e := range d.Entries {
		k := e.BetID + "/" + e.ItemID
		if !idPattern.MatchString(e.BetID) || !idPattern.MatchString(e.ItemID) || !jerseyPattern.MatchString(e.Jersey) || e.Values == nil || seen[k] {
			return errors.New("Ungültiger Live-Zähler.")
		}
		seen[k] = true
		for field, value := range e.Values {
			if !allowed[field] || value < 0 || value > 9999 {
				return errors.New("Live-Werte müssen ganze Zahlen von 0 bis 9999 sein.")
			}
		}
	}
	markets := map[string]bool{"Punkte": true, "Rebounds": true, "Assists": true, "PRA": true, "Assists + Rebounds": true, "Dreier": true, "Steals": true, "Blocks": true, "Ballverluste": true}
	props := map[string]bool{}
	for _, p := range d.Props {
		date, err := time.Parse("2006-01-02", p.Date)
		line, parseErr := strconv.ParseFloat(strings.ReplaceAll(p.Line, ",", "."), 64)
		if !idPattern.MatchString(p.ID) || len(p.ID) > 80 || props[p.ID] || err != nil || date.Format("2006-01-02") != p.Date || date.Year() < 1900 || date.Year() > 2200 || strings.TrimSpace(p.Player) == "" || len([]rune(p.Player)) > 150 || regexp.MustCompile(`[\x00-\x1f]`).MatchString(p.Player) || !markets[p.Market] || (p.Side != "over" && p.Side != "under") || !regexp.MustCompile(`^\d{1,4}(?:[.,]\d{1,3})?$`).MatchString(p.Line) || parseErr != nil || line < 0 || line > 9999 {
			return errors.New("Ungültiger eigener Player Prop.")
		}
		props[p.ID] = true
	}
	return nil
}
func revision(data []byte) string {
	if data == nil {
		return ""
	}
	s := sha256.Sum256(data)
	return hex.EncodeToString(s[:])
}
func read(path string) ([]byte, error) {
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, errors.New("Live-Datei ist keine normale Datei")
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, MaxBytes+1))
	if err != nil {
		return nil, err
	}
	if len(b) > MaxBytes {
		return nil, errors.New("Live-Datei ist zu groß")
	}
	return b, nil
}
func (s *Store) file() string { return filepath.Join(s.dir, "live.json") }
func (s *Store) snapshot() (Snapshot, error) {
	data, err := read(s.file())
	if err != nil {
		return Snapshot{}, err
	}
	r := Snapshot{Data: string(data), Revision: revision(data), File: s.file()}
	previous, prevErr := read(filepath.Join(s.dir, "Backups", "vorher.json"))
	if prevErr == nil && previous != nil && Validate(previous) == nil {
		r.Recovery = string(previous)
	}
	if data != nil {
		if err := Validate(data); err != nil {
			r.Error = "Live-Datei ist beschädigt. Bitte eine Live-Sicherung wiederherstellen."
			r.Data = ""
		}
	} else if r.Recovery != "" {
		r.Error = "Live-Datei fehlt, aber eine Sicherung ist vorhanden."
	}
	return r, nil
}
func (s *Store) Load() (Snapshot, error) { s.mu.Lock(); defer s.mu.Unlock(); return s.snapshot() }
func (s *Store) Save(data, expected string, recover bool) (Snapshot, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := Validate([]byte(data)); err != nil {
		return Snapshot{}, err
	}
	current, err := read(s.file())
	if err != nil {
		return Snapshot{}, err
	}
	if revision(current) != expected {
		return Snapshot{}, errors.New("Live-Datei wurde außerhalb geändert. Bitte neu laden.")
	}
	if current == nil && !recover {
		previous, err := read(filepath.Join(s.dir, "Backups", "vorher.json"))
		if err != nil {
			return Snapshot{}, err
		}
		if previous != nil {
			return Snapshot{}, errors.New("Live-Datei fehlt. Bitte zuerst die Sicherung wiederherstellen.")
		}
	}
	if current != nil && Validate(current) != nil && !recover {
		return Snapshot{}, errors.New("Beschädigte Live-Datei wird nicht überschrieben.")
	}
	if info, err := os.Lstat(s.dir); err == nil {
		if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
			return Snapshot{}, errors.New("Ungültiger Live-Datenordner")
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return Snapshot{}, err
	}
	backup := filepath.Join(s.dir, "Backups")
	if err := os.MkdirAll(backup, 0700); err != nil {
		return Snapshot{}, err
	}
	if current != nil {
		name := "stand-" + time.Now().Format("20060102-150405.000000000") + ".json"
		if Validate(current) != nil {
			name = "beschaedigt-" + time.Now().Format("20060102-150405.000000000") + ".json"
		} else {
			if err := storage.AtomicWrite(filepath.Join(backup, "vorher.json"), current); err != nil {
				return Snapshot{}, err
			}
		}
		if err := storage.AtomicWrite(filepath.Join(backup, name), current); err != nil {
			return Snapshot{}, err
		}
	}
	if err := storage.AtomicWrite(s.file(), []byte(data)); err != nil {
		return Snapshot{}, err
	}
	files, _ := filepath.Glob(filepath.Join(backup, "stand-*.json"))
	sort.Strings(files)
	for len(files) > 8 {
		_ = os.Remove(files[0])
		files = files[1:]
	}
	return s.snapshot()
}
