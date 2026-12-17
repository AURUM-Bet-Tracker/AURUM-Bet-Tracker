// Package entry persists entry preferences and one unfinished editor draft.
// This file is separate from bets: saving a draft never changes the journal.
package entry

import (
	"aurum.local/desktop/internal/storage"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sync"
	"time"
	"unicode/utf8"
)

const MaxBytes = 256 * 1024

type Market struct {
	Sport  string `json:"sport"`
	Kind   string `json:"kind"`
	Market string `json:"market"`
}
type Subject struct {
	Kind    string                 `json:"kind"`
	Home    string                 `json:"home"`
	Away    string                 `json:"away"`
	Player  string                 `json:"player"`
	Dirty   bool                   `json:"dirty"`
	Markets map[string]MarketDraft `json:"marketDrafts,omitempty"`
}
type MarketDraft struct {
	Market string `json:"market"`
	Choice string `json:"choice"`
	Line   string `json:"line"`
	Side   string `json:"side"`
}
type Leg struct {
	ID             string  `json:"id"`
	Event          string  `json:"event"`
	Choice         string  `json:"choice"`
	Sport          string  `json:"sport"`
	Market         string  `json:"market"`
	Side           string  `json:"side"`
	Line           string  `json:"line"`
	Odds           string  `json:"odds"`
	Status         string  `json:"status"`
	Selection      string  `json:"selection"`
	SelectionDirty bool    `json:"selectionDirty"`
	Subject        Subject `json:"eventDraft"`
}
type Draft struct {
	NewID          string            `json:"newID"`
	SavedAt        string            `json:"savedAt"`
	Source         string            `json:"source"`
	Fields         map[string]string `json:"fields"`
	ProfitCustom   bool              `json:"profitCustom"`
	Subject        Subject           `json:"eventDraft"`
	Legs           []Leg             `json:"legs"`
	ComboName      string            `json:"comboName"`
	SelectionDirty bool              `json:"selectionDirty"`
	SportDirty     bool              `json:"sportDirty"`
}
type Document struct {
	App       string   `json:"app"`
	Version   int      `json:"version"`
	Favorites []Market `json:"favorites"`
	Recent    []Market `json:"recent"`
	Draft     *Draft   `json:"draft"`
}
type Snapshot struct {
	Data     string `json:"data"`
	Revision string `json:"revision"`
}

var ids = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,100}$`)
var sports = map[string]bool{"Fußball": true, "Basketball": true, "Handball": true, "Eishockey": true, "Tennis": true, "Darts": true, "E-Sport": true, "Sonstiges": true}
var fields = map[string]bool{}

func init() {
	for _, s := range []string{"bet-id", "bet-type", "bet-date", "bet-sport", "bet-event", "bet-home-team", "bet-away-team", "bet-selection", "bet-market", "bet-pick", "bet-side", "bet-line", "bet-odds", "bet-stake", "bet-status", "bet-profit-override", "bet-settled-date", "bet-profit-input-mode", "bet-settlement-reason", "combo-rest-odds", "combo-odds-mode", "combo-settlement"} {
		fields[s] = true
	}
}
func Default() []byte {
	return []byte(`{"app":"AURUM.Entry","version":1,"favorites":[],"recent":[],"draft":null}`)
}
func text(s string, n int) bool {
	return utf8.ValidString(s) && utf8.RuneCountInString(s) <= n && !bytes.ContainsRune([]byte(s), 0)
}
func subject(s Subject) bool {
	if s.Kind != "match" && s.Kind != "player" {
		return false
	}
	if !text(s.Home, 176) || !text(s.Away, 176) || !text(s.Player, 180) || len(s.Markets) > 2 {
		return false
	}
	for k, v := range s.Markets {
		if (k != "match" && k != "player") || !text(v.Market, 180) || !text(v.Choice, 180) || !text(v.Line, 24) || !text(v.Side, 10) {
			return false
		}
	}
	return true
}
func Validate(data []byte) error {
	if len(data) > MaxBytes {
		return errors.New("Eingabe-Einstellungen sind zu groß")
	}
	var d Document
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if dec.Decode(&d) != nil {
		return errors.New("Eingabe-Einstellungen sind beschädigt")
	}
	var extra any
	if dec.Decode(&extra) != io.EOF {
		return errors.New("Zusätzliche Eingabe-Daten")
	}
	if d.App != "AURUM.Entry" || d.Version != 1 || d.Favorites == nil || d.Recent == nil || len(d.Favorites) > 100 || len(d.Recent) > 60 {
		return errors.New("Ungültige Eingabe-Einstellungen")
	}
	for _, list := range [][]Market{d.Favorites, d.Recent} {
		seen := map[Market]bool{}
		for _, m := range list {
			if !text(m.Sport, 40) || !sports[m.Sport] || (m.Kind != "match" && m.Kind != "player") || !text(m.Market, 180) || m.Market == "" || seen[m] {
				return errors.New("Ungültige Wettmarkt-Favoriten")
			}
			seen[m] = true
		}
	}
	if q := d.Draft; q != nil {
		if _, e := time.Parse(time.RFC3339, q.SavedAt); e != nil {
			return errors.New("Ungültiges Entwurfsdatum")
		}
		if len(q.Source) > 32768 || !text(q.ComboName, 180) || len(q.Fields) > len(fields) || len(q.Legs) > 20 || !subject(q.Subject) {
			return errors.New("Ungültiger Eingabeentwurf")
		}
		for k, v := range q.Fields {
			if !fields[k] || !text(v, 2000) {
				return errors.New("Ungültiges Entwurfsfeld")
			}
		}
		if q.NewID != "" && !ids.MatchString(q.NewID) {
			return errors.New("Ungültige Entwurfs-ID")
		}
		if v := q.Fields["bet-id"]; v != "" && !ids.MatchString(v) {
			return errors.New("Ungültige Entwurfs-ID")
		}
		if q.Fields["bet-type"] != "single" && q.Fields["bet-type"] != "combo" {
			return errors.New("Ungültige Entwurfsart")
		}
		seen := map[string]bool{}
		for _, l := range q.Legs {
			if !ids.MatchString(l.ID) || seen[l.ID] || !subject(l.Subject) {
				return errors.New("Ungültiger Kombi-Entwurf")
			}
			seen[l.ID] = true
			for _, v := range []string{l.Event, l.Choice, l.Sport, l.Market, l.Side, l.Line, l.Odds, l.Status, l.Selection} {
				if !text(v, 180) {
					return errors.New("Ungültiger Kombi-Entwurf")
				}
			}
		}
	}
	return nil
}

type Store struct {
	file string
	mu   sync.Mutex
}

func New(root string) *Store      { return &Store{file: filepath.Join(root, "Eingabe", "workflow.json")} }
func revision(data []byte) string { h := sha256.Sum256(data); return hex.EncodeToString(h[:]) }
func (s *Store) read() ([]byte, error) {
	f, e := os.Open(s.file)
	if errors.Is(e, os.ErrNotExist) {
		return nil, nil
	}
	if e != nil {
		return nil, e
	}
	defer f.Close()
	b, e := io.ReadAll(io.LimitReader(f, MaxBytes+1))
	if e == nil && len(b) > MaxBytes {
		e = errors.New("Eingabe-Einstellungen sind zu groß")
	}
	return b, e
}
func (s *Store) Load() (Snapshot, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	b, e := s.read()
	if e != nil {
		return Snapshot{}, e
	}
	hash := revision(b)
	if b == nil {
		b = Default()
	}
	if e = Validate(b); e != nil {
		return Snapshot{}, e
	}
	return Snapshot{string(b), hash}, nil
}
func (s *Store) Save(data []byte, expected string) (Snapshot, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if e := Validate(data); e != nil {
		return Snapshot{}, e
	}
	b, e := s.read()
	if e != nil {
		return Snapshot{}, e
	}
	if expected == "" || revision(b) != expected {
		return Snapshot{}, errors.New("Eingabe-Einstellungen wurden außerhalb geändert. Bitte AURUM neu starten")
	}
	if b != nil {
		if e = Validate(b); e != nil {
			return Snapshot{}, e
		}
	}
	if e = os.MkdirAll(filepath.Dir(s.file), 0700); e == nil {
		e = storage.AtomicWrite(s.file, data)
	}
	if e != nil {
		return Snapshot{}, e
	}
	return Snapshot{string(data), revision(data)}, nil
}
