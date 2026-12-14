// Package ladder persists planning progress independently from the bet journal.
package ladder

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"sync"
	"time"

	"aurum.local/desktop/internal/storage"
)

const MaxBytes = 2 * 1024 * 1024
const maxMoney int64 = 1000000000000

type Checkpoint struct {
	At   int64 `json:"atCents"`
	Take int64 `json:"takeCents"`
}
type StageQuote struct {
	Stage int    `json:"stage"`
	Odds  string `json:"odds"`
}
type Plan struct {
	ID        string       `json:"id"`
	Name      string       `json:"name"`
	Variant   string       `json:"variant"`
	Odds      string       `json:"odds"`
	Start     int64        `json:"startCents"`
	Goal      int64        `json:"goalCents"`
	Points    []Checkpoint `json:"checkpoints"`
	Completed int          `json:"completed"`
	StageOdds []StageQuote `json:"stageOdds,omitempty"`
}
type Document struct {
	App     string `json:"app"`
	Version int    `json:"version"`
	Ladders []Plan `json:"ladders"`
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

var idPattern = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,80}$`)
var oddsPattern = regexp.MustCompile(`^\d+(?:\.\d{1,4})?$`)

func quote(value string) (*big.Rat, error) {
	if len(value) > 20 || !oddsPattern.MatchString(value) {
		return nil, errors.New("Ungültige Leiterquote")
	}
	q, ok := new(big.Rat).SetString(value)
	if !ok || q.Cmp(big.NewRat(101, 100)) < 0 || q.Cmp(big.NewRat(10, 1)) > 0 {
		return nil, errors.New("Ungültige Leiterquote")
	}
	return q, nil
}
func stages(p Plan) (int, error) {
	if !idPattern.MatchString(p.ID) || len([]rune(p.Name)) < 1 || len([]rune(p.Name)) > 60 || (p.Variant != "1.30" && p.Variant != "1.50") || p.Start < 1 || p.Start > 100000000 || p.Goal <= p.Start || p.Goal > maxMoney || p.Points == nil || len(p.Points) > 20 || len(p.StageOdds) > 80 {
		return 0, errors.New("Ungültiger Leiterplan")
	}
	base, err := quote(p.Odds)
	if err != nil {
		return 0, err
	}
	overrides := map[int]*big.Rat{}
	lastOverride := 0
	for _, x := range p.StageOdds {
		if x.Stage < 1 || x.Stage > 80 || overrides[x.Stage] != nil {
			return 0, errors.New("Ungültige Einzelquoten")
		}
		q, err := quote(x.Odds)
		if err != nil {
			return 0, err
		}
		overrides[x.Stage] = q
		if x.Stage > lastOverride {
			lastOverride = x.Stage
		}
	}
	points := append([]Checkpoint{}, p.Points...)
	sort.Slice(points, func(i, j int) bool { return points[i].At < points[j].At })
	for i, c := range points {
		if c.At < 1 || c.At >= p.Goal || c.Take < 1 || c.Take > c.At || (i > 0 && points[i-1].At == c.At) {
			return 0, errors.New("Ungültige Checkpoints")
		}
	}
	stake := p.Start
	index := 0
	for n := 1; n <= 80; n++ {
		q := base
		if custom := overrides[n]; custom != nil {
			q = custom
		}
		raw := new(big.Int).Mul(big.NewInt(stake), q.Num())
		raw.Quo(raw, q.Denom())
		if !raw.IsInt64() || raw.Int64() > maxMoney {
			return 0, errors.New("Leiterbetrag ist zu groß")
		}
		payout := raw.Int64()
		var take int64
		for index < len(points) && payout >= points[index].At {
			take += points[index].Take
			index++
		}
		if take >= payout {
			return 0, errors.New("Checkpoint lässt keinen Folgeeinsatz übrig")
		}
		next := payout - take
		if next >= p.Goal && index == len(points) {
			if lastOverride > n {
				return 0, errors.New("Einzelquoten liegen außerhalb des Leiterplans.")
			}
			return n, nil
		}
		if next <= stake && take == 0 && payout == stake && lastOverride <= n {
			return 0, errors.New("Leiterbetrag wächst nicht")
		}
		stake = next
	}
	return 0, errors.New("Leiterplan benötigt mehr als 80 Stufen")
}
func Validate(data []byte) error {
	if len(data) > MaxBytes {
		return errors.New("Leiterdatei ist zu groß")
	}
	var d Document
	if err := json.Unmarshal(data, &d); err != nil {
		return fmt.Errorf("Ungültige Leiterdatei: %w", err)
	}
	if d.App != "AURUM.Leiter" || (d.Version != 1 && d.Version != 2) || d.Ladders == nil || len(d.Ladders) > 20 {
		return errors.New("Unbekanntes Leiterformat")
	}
	ids := map[string]bool{}
	for _, p := range d.Ladders {
		if d.Version == 1 && len(p.StageOdds) > 0 {
			return errors.New("Einzelquoten benötigen das neue Leiterformat.")
		}
		n, err := stages(p)
		if err != nil {
			return err
		}
		if ids[p.ID] || p.Completed < 0 || p.Completed > n {
			return errors.New("Ungültiger Leiterfortschritt oder doppelte ID")
		}
		ids[p.ID] = true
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
		return nil, errors.New("Leiterdatei ist keine normale Datei")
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
		return nil, errors.New("Leiterdatei ist zu groß")
	}
	return b, nil
}
func (s *Store) file() string { return filepath.Join(s.dir, "leitern.json") }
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
			r.Error = "Leiterdatei ist beschädigt. Bitte eine Leiter-Sicherung wiederherstellen."
			r.Data = ""
		}
	} else if r.Recovery != "" {
		r.Error = "Leiterdatei fehlt, aber eine Sicherung ist vorhanden."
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
		return Snapshot{}, errors.New("Leiterdatei wurde außerhalb geändert. Bitte neu laden.")
	}
	if current == nil && !recover {
		previous, err := read(filepath.Join(s.dir, "Backups", "vorher.json"))
		if err != nil {
			return Snapshot{}, err
		}
		if previous != nil {
			return Snapshot{}, errors.New("Leiterdatei fehlt. Bitte zuerst die Sicherung wiederherstellen.")
		}
	}
	if current != nil && Validate(current) != nil && !recover {
		return Snapshot{}, errors.New("Beschädigte Leiterdatei wird nicht überschrieben.")
	}
	if info, err := os.Lstat(s.dir); err == nil {
		if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
			return Snapshot{}, errors.New("Ungültiger Leiter-Datenordner")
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
