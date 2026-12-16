// Package backup snapshots the current application data as one versioned file.
// Imports are validated before any write, with a durable undo log for rollback
// after a failed write or interrupted process. Incoming files never supply paths.
package backup

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"aurum.local/desktop/internal/analysis"
	"aurum.local/desktop/internal/entry"
	"aurum.local/desktop/internal/ladder"
	"aurum.local/desktop/internal/live"
	"aurum.local/desktop/internal/storage"
	"aurum.local/desktop/internal/updates"
)

const MaxBytes = 48 * 1024 * 1024
const transactionLimit = 64 * 1024 * 1024

type Preferences struct {
	Enabled bool   `json:"enabled"`
	Skipped string `json:"skipped"`
}

func (p *Preferences) UnmarshalJSON(data []byte) error {
	var raw struct {
		Enabled *bool  `json:"enabled"`
		Skipped string `json:"skipped"`
	}
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	if d.Decode(&raw) != nil || raw.Enabled == nil {
		return errors.New("Die Update-Einstellungen müssen eine ausdrückliche Ja-/Nein-Auswahl enthalten")
	}
	p.Enabled = *raw.Enabled
	p.Skipped = raw.Skipped
	return validatePrefs(p)
}

type Bundle struct {
	App         string          `json:"app"`
	Version     int             `json:"version"`
	ExportedAt  string          `json:"exportedAt"`
	AppVersion  string          `json:"appVersion"`
	Demo        bool            `json:"demo,omitempty"`
	Journal     json.RawMessage `json:"journal"`
	PlayerProps json.RawMessage `json:"playerProps"`
	Ladders     json.RawMessage `json:"ladders"`
	Analysis    json.RawMessage `json:"analysis"`
	Entry       json.RawMessage `json:"entry,omitempty"`
	Updates     *Preferences    `json:"updates"`
}
type Info struct {
	EntryIncluded bool   `json:"entryIncluded"`
	Bets          int    `json:"bets"`
	Props         int    `json:"props"`
	Counters      int    `json:"counters"`
	Ladders       int    `json:"ladders"`
	Sites         int    `json:"sites"`
	Currency      string `json:"currency"`
	ExportedAt    string `json:"exportedAt"`
	Demo          bool   `json:"demo"`
	Revision      string `json:"revision"`
}
type Snapshot struct {
	Data     string `json:"data"`
	Revision string `json:"revision"`
}
type fileState struct {
	ID     string `json:"id"`
	Exists bool   `json:"exists"`
	Data   []byte `json:"data"`
}
type transaction struct {
	Version int         `json:"version"`
	Files   []fileState `json:"files"`
}
type Manager struct {
	root, version string
	mu            sync.Mutex
	write         func(string, []byte) error
}
type domain struct {
	id, path string
	max      int
	empty    []byte
	validate func([]byte) error
}

func New(root, version string) *Manager {
	return &Manager{root: root, version: version, write: storage.AtomicWrite}
}
func validatePrefs(p *Preferences) error {
	if p == nil || len(p.Skipped) > 100 || (p.Skipped != "" && !updates.ValidVersion(p.Skipped)) {
		return errors.New("Ungültige Update-Einstellungen in der Sicherung")
	}
	return nil
}
func prefsFromFile(data []byte) (*Preferences, error) {
	if data == nil {
		return &Preferences{Enabled: true}, nil
	}
	var f struct {
		Enabled *bool  `json:"enabled"`
		Skipped string `json:"skipped"`
	}
	if json.Unmarshal(data, &f) != nil {
		return nil, errors.New("Update-Einstellungen sind beschädigt")
	}
	p := &Preferences{Enabled: true, Skipped: f.Skipped}
	if f.Enabled != nil {
		p.Enabled = *f.Enabled
	}
	return p, validatePrefs(p)
}
func (m *Manager) domains() []domain {
	return []domain{
		{"journal", "Daten/journal.json", storage.MaxBytes, []byte(`{"app":"AURUM","version":5,"bets":[],"currency":"EUR"}`), storage.Validate},
		{"props", "Live/live.json", live.MaxBytes, []byte(`{"app":"AURUM.Live","version":2,"entries":[],"props":[]}`), live.Validate},
		{"ladders", "Leiter/leitern.json", ladder.MaxBytes, []byte(`{"app":"AURUM.Leiter","version":2,"ladders":[]}`), ladder.Validate},
		{"analysis", "Analysen/seiten.json", analysis.MaxCatalogBytes, analysis.DefaultBackupFile(), analysis.ValidateBackupFile},
		{"updates", "Updates/preferences.json", 2 * 1024 * 1024, []byte(`{"enabled":true}`), func(b []byte) error { _, e := prefsFromFile(b); return e }},
		{"entry", "Eingabe/workflow.json", entry.MaxBytes, entry.Default(), entry.Validate},
	}
}
func (m *Manager) safe(path string) error {
	rel, err := filepath.Rel(m.root, path)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) || filepath.IsAbs(rel) {
		return errors.New("Ungültiger Sicherungspfad")
	}
	current := m.root
	for _, part := range append([]string{""}, splitPath(rel)...) {
		if part != "" {
			current = filepath.Join(current, part)
		}
		info, e := os.Lstat(current)
		if errors.Is(e, os.ErrNotExist) {
			continue
		}
		if e != nil {
			return e
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return errors.New("Verknüpfungen sind im Sicherungspfad nicht erlaubt")
		}
		if current != path && !info.IsDir() {
			return errors.New("Ungültiger Sicherungsordner")
		}
		if current == path && !info.Mode().IsRegular() {
			return errors.New("Datendatei ist keine normale Datei")
		}
	}
	return nil
}
func splitPath(path string) []string {
	var parts []string
	for path != "." && path != "" {
		dir, base := filepath.Split(path)
		if base != "" {
			parts = append([]string{base}, parts...)
		}
		path = filepath.Clean(dir)
	}
	return parts
}
func (m *Manager) read(path string, max int) ([]byte, error) {
	if e := m.safe(path); e != nil {
		return nil, e
	}
	f, e := os.Open(path)
	if errors.Is(e, os.ErrNotExist) {
		return nil, nil
	}
	if e != nil {
		return nil, e
	}
	defer f.Close()
	b, e := io.ReadAll(io.LimitReader(f, int64(max)+1))
	if e == nil && len(b) > max {
		e = errors.New("Datendatei ist zu groß")
	}
	return b, e
}
func (m *Manager) put(path string, b []byte) error {
	if e := m.safe(path); e != nil {
		return e
	}
	if e := os.MkdirAll(filepath.Dir(path), 0700); e != nil {
		return e
	}
	return m.write(path, b)
}
func (m *Manager) readFiles() ([]fileState, error) {
	var files []fileState
	for _, d := range m.domains() {
		b, e := m.read(filepath.Join(m.root, d.path), d.max)
		if e != nil {
			return nil, fmt.Errorf("%s: %w", d.id, e)
		}
		files = append(files, fileState{d.id, b != nil, b})
	}
	return files, nil
}
func revision(files []fileState) string {
	normalized := append([]fileState{}, files...)
	for i, f := range normalized {
		if f.ID == "updates" {
			if p, e := prefsFromFile(f.Data); e == nil {
				b, _ := json.Marshal(p)
				normalized[i] = fileState{ID: f.ID, Exists: true, Data: b}
			}
		}
	}
	b, _ := json.Marshal(normalized)
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}
func (m *Manager) makeBundle(files []fileState) (Bundle, error) {
	values := map[string]json.RawMessage{}
	for i, d := range m.domains() {
		var b []byte
		if i < len(files) {
			b = files[i].Data
		}
		if i >= len(files) || !files[i].Exists {
			b = d.empty
		}
		if e := d.validate(b); e != nil {
			return Bundle{}, fmt.Errorf("%s: %w", d.id, e)
		}
		values[d.id] = b
	}
	prefs, e := prefsFromFile(values["updates"])
	if e != nil {
		return Bundle{}, e
	}
	return Bundle{App: "AURUM.Backup", Version: 1, ExportedAt: time.Now().UTC().Format(time.RFC3339), AppVersion: m.version, Journal: values["journal"], PlayerProps: values["props"], Ladders: values["ladders"], Analysis: values["analysis"], Updates: prefs, Entry: values["entry"]}, nil
}
func Decode(data []byte) (Bundle, error) {
	var b Bundle
	if len(data) > MaxBytes {
		return b, errors.New("Die Gesamtsicherung ist größer als 48 MB")
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if e := decoder.Decode(&b); e != nil {
		return b, fmt.Errorf("Ungültige Gesamtsicherung: %w", e)
	}
	var extra any
	if decoder.Decode(&extra) != io.EOF {
		return b, errors.New("Die Gesamtsicherung enthält zusätzliche Daten")
	}
	if b.App != "AURUM.Backup" || b.Version != 1 || len(b.AppVersion) > 100 || !updates.ValidVersion(b.AppVersion) {
		return b, errors.New("Dies ist keine unterstützte AURUM-Gesamtsicherung")
	}
	if _, e := time.Parse(time.RFC3339, b.ExportedAt); e != nil {
		return b, errors.New("Ungültiges Sicherungsdatum")
	}
	for _, d := range []struct {
		name  string
		data  []byte
		check func([]byte) error
	}{{"Journal", b.Journal, storage.Validate}, {"Player Props", b.PlayerProps, live.Validate}, {"Leiter", b.Ladders, ladder.Validate}, {"Analyseseiten", b.Analysis, analysis.ValidateBackupFile}} {
		if len(d.data) == 0 {
			return b, fmt.Errorf("%s fehlt in der Gesamtsicherung", d.name)
		}
		if e := d.check(d.data); e != nil {
			return b, fmt.Errorf("%s: %w", d.name, e)
		}
	}
	if len(b.Entry) > 0 {
		if e := entry.Validate(b.Entry); e != nil {
			return b, e
		}
	}
	return b, validatePrefs(b.Updates)
}
func info(b Bundle) Info {
	var j struct {
		Bets     []json.RawMessage `json:"bets"`
		Currency string            `json:"currency"`
	}
	var p struct {
		Props   []json.RawMessage `json:"props"`
		Entries []json.RawMessage `json:"entries"`
	}
	var l struct {
		Ladders []json.RawMessage `json:"ladders"`
	}
	var a struct {
		Sites []json.RawMessage `json:"sites"`
	}
	_ = json.Unmarshal(b.Journal, &j)
	_ = json.Unmarshal(b.PlayerProps, &p)
	_ = json.Unmarshal(b.Ladders, &l)
	_ = json.Unmarshal(b.Analysis, &a)
	if j.Currency == "" {
		j.Currency = "EUR"
	}
	return Info{EntryIncluded: len(b.Entry) > 0, Bets: len(j.Bets), Props: len(p.Props), Counters: len(p.Entries), Ladders: len(l.Ladders), Sites: len(a.Sites), Currency: j.Currency, ExportedAt: b.ExportedAt, Demo: b.Demo}
}
func (m *Manager) Capture() (Snapshot, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if e := m.noPending(); e != nil {
		return Snapshot{}, e
	}
	files, e := m.readFiles()
	if e != nil {
		return Snapshot{}, e
	}
	b, e := m.makeBundle(files)
	if e != nil {
		return Snapshot{}, e
	}
	data, e := json.MarshalIndent(b, "", "  ")
	if e == nil {
		_, e = Decode(data)
	}
	return Snapshot{Data: string(data), Revision: revision(files)}, e
}
func (m *Manager) Inspect(data []byte) (Info, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if e := m.noPending(); e != nil {
		return Info{}, e
	}
	b, e := Decode(data)
	if e != nil {
		return Info{}, e
	}
	files, e := m.readFiles()
	if e != nil {
		return Info{}, e
	}
	i := info(b)
	i.Revision = revision(files)
	return i, nil
}
func (m *Manager) marker() string {
	return filepath.Join(m.root, "Sicherungen", "wiederherstellung-aktiv.json")
}
func (m *Manager) previous() string {
	return filepath.Join(m.root, "Sicherungen", "vor-wiederherstellung.json")
}
func (m *Manager) noPending() error {
	b, e := m.read(m.marker(), transactionLimit)
	if e != nil {
		return e
	}
	if b != nil {
		return errors.New("Eine unterbrochene Wiederherstellung muss zuerst durch einen AURUM-Neustart zurückgesetzt werden")
	}
	return nil
}
func (m *Manager) validateTransaction(t transaction) error {
	ds := m.domains()
	if t.Version != 1 || (len(t.Files) != len(ds) && len(t.Files) != len(ds)-1) {
		return errors.New("Ungültiger Wiederherstellungsstand")
	}
	for i, f := range t.Files {
		if f.ID != ds[i].id || len(f.Data) > ds[i].max || (!f.Exists && len(f.Data) > 0) {
			return errors.New("Ungültiger Wiederherstellungsstand")
		}
	}
	return nil
}
func (m *Manager) rollback(t transaction) error {
	var problems []error
	for i, d := range m.domains()[:len(t.Files)] {
		path := filepath.Join(m.root, d.path)
		f := t.Files[i]
		var e error
		if f.Exists {
			e = m.put(path, f.Data)
		} else if e = m.safe(path); e == nil {
			e = os.Remove(path)
			if errors.Is(e, os.ErrNotExist) {
				e = nil
			}
		}
		if e != nil {
			problems = append(problems, e)
		}
	}
	return errors.Join(problems...)
}

// Recover must run before any data stores or browser/update services are created.
func (m *Manager) Recover() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	raw, e := m.read(m.marker(), transactionLimit)
	if e != nil || raw == nil {
		return e
	}
	var t transaction
	if json.Unmarshal(raw, &t) != nil {
		return errors.New("Wiederherstellungsprotokoll ist beschädigt")
	}
	if e = m.validateTransaction(t); e != nil {
		return e
	}
	if e = m.rollback(t); e != nil {
		return fmt.Errorf("Voriger Gesamtstand konnte nicht zurückgesetzt werden: %w", e)
	}
	return os.Remove(m.marker())
}
func (m *Manager) Pending() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	b, e := m.read(m.marker(), transactionLimit)
	return e != nil || b != nil
}
func (m *Manager) Restore(data []byte, expected string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if e := m.noPending(); e != nil {
		return e
	}
	b, e := Decode(data)
	if e != nil {
		return e
	}
	before, e := m.readFiles()
	if e != nil {
		return e
	}
	if expected == "" || revision(before) != expected {
		return errors.New("AURUM-Daten wurden inzwischen geändert. Bitte die Sicherung erneut auswählen")
	}
	pref, _ := json.Marshal(struct {
		Repository string `json:"repository"`
		Enabled    bool   `json:"enabled"`
		Skipped    string `json:"skipped"`
	}{"LowkeyPicks/AURUM-Bet-Tracker", b.Updates.Enabled, b.Updates.Skipped})
	entryData := b.Entry
	if len(entryData) == 0 {
		entryData = before[5].Data
		if !before[5].Exists {
			entryData = entry.Default()
		}
	}
	after := [][]byte{b.Journal, b.PlayerProps, b.Ladders, b.Analysis, pref, entryData}
	for _, d := range m.domains() {
		if e = m.safe(filepath.Join(m.root, d.path)); e != nil {
			return e
		}
	}
	t := transaction{Version: 1, Files: before}
	raw, _ := json.Marshal(t)
	if len(raw) > transactionLimit {
		return errors.New("Der vorherige Datenstand ist zu groß")
	}
	if e = m.put(m.previous(), raw); e != nil {
		return e
	}
	if e = m.put(m.marker(), raw); e != nil {
		return e
	}
	for i, d := range m.domains() {
		if e = m.put(filepath.Join(m.root, d.path), after[i]); e != nil {
			break
		}
	}
	if e == nil {
		e = os.Remove(m.marker())
	}
	if e != nil {
		rollbackErr := m.rollback(t)
		if rollbackErr == nil {
			rollbackErr = os.Remove(m.marker())
		}
		if rollbackErr != nil {
			return fmt.Errorf("Wiederherstellung unterbrochen; bitte AURUM neu starten: %w", errors.Join(e, rollbackErr))
		}
		return fmt.Errorf("Wiederherstellung fehlgeschlagen. Der vorherige Gesamtstand wurde beibehalten: %w", e)
	}
	return nil
}
func (m *Manager) Previous() (Snapshot, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	raw, e := m.read(m.previous(), transactionLimit)
	if e != nil {
		return Snapshot{}, e
	}
	if raw == nil {
		return Snapshot{}, errors.New("Es gibt noch keinen vorherigen Gesamtstand")
	}
	var t transaction
	if json.Unmarshal(raw, &t) != nil {
		return Snapshot{}, errors.New("Der vorige Gesamtstand ist beschädigt")
	}
	if e = m.validateTransaction(t); e != nil {
		return Snapshot{}, e
	}
	b, e := m.makeBundle(t.Files)
	if e != nil {
		return Snapshot{}, e
	}
	data, e := json.MarshalIndent(b, "", "  ")
	return Snapshot{Data: string(data)}, e
}
func (m *Manager) NoteExport() (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	stamp := time.Now().UTC().Format(time.RFC3339)
	data, _ := json.Marshal(struct {
		Version int    `json:"version"`
		At      string `json:"at"`
	}{1, stamp})
	return stamp, m.put(filepath.Join(m.root, "Sicherungen", "letzter-export.json"), data)
}
func (m *Manager) LastExport() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	data, e := m.read(filepath.Join(m.root, "Sicherungen", "letzter-export.json"), 4096)
	if e != nil {
		return ""
	}
	var state struct {
		Version int    `json:"version"`
		At      string `json:"at"`
	}
	if json.Unmarshal(data, &state) != nil || state.Version != 1 {
		return ""
	}
	if _, e = time.Parse(time.RFC3339, state.At); e != nil {
		return ""
	}
	return state.At
}
