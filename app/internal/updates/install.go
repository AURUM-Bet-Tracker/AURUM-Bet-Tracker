package updates

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type InstallPlan struct {
	Version   string `json:"version"`
	Target    string `json:"target"`
	Staged    string `json:"staged"`
	Backup    string `json:"backup"`
	Helper    string `json:"helper"`
	ParentPID int    `json:"parentPID"`
	Token     string `json:"token"`
	OldSHA256 string `json:"oldSHA256"`
	NewSHA256 string `json:"newSHA256"`
	NewSize   int64  `json:"newSize"`
}

func copyExclusive(from, to string) error {
	src, e := os.Open(from)
	if e != nil {
		return e
	}
	defer src.Close()
	dst, e := os.OpenFile(to, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0700)
	if e != nil {
		return e
	}
	n, e := io.Copy(dst, io.LimitReader(src, MaxDownloadBytes+1))
	if e == nil && n > MaxDownloadBytes {
		e = errors.New("Anwendungsdatei ist zu groß.")
	}
	if e == nil {
		e = dst.Sync()
	}
	ce := dst.Close()
	if e != nil || ce != nil {
		os.Remove(to)
		return errors.Join(e, ce)
	}
	return nil
}
func PrepareInstall(root, target string, parentPID int, d Downloaded) (string, *InstallPlan, error) {
	if e := VerifyExecutable(d.File, d.SHA256, d.Size); e != nil {
		return "", nil, e
	}
	target, e := filepath.Abs(target)
	if e != nil {
		return "", nil, e
	}
	old, e := FileSHA256(target)
	if e != nil {
		return "", nil, e
	}
	b := make([]byte, 32)
	if _, e = rand.Read(b); e != nil {
		return "", nil, e
	}
	token := hex.EncodeToString(b)
	dir := filepath.Join(root, "Updates", "Installer", token)
	if e = os.MkdirAll(dir, 0700); e != nil {
		return "", nil, e
	}
	p := &InstallPlan{Version: d.Version, Target: target, Staged: filepath.Join(filepath.Dir(target), ".AURUM-new-"+token+".exe"), Backup: filepath.Join(filepath.Dir(target), ".AURUM-previous-"+token+".exe"), Helper: filepath.Join(dir, "AURUM-Update.exe"), ParentPID: parentPID, Token: token, OldSHA256: old, NewSHA256: d.SHA256, NewSize: d.Size}
	failed := true
	defer func() {
		if failed {
			os.Remove(p.Staged)
			os.RemoveAll(dir)
		}
	}()
	if e = copyExclusive(d.File, p.Staged); e != nil {
		return "", nil, fmt.Errorf("AURUM kann in diesem Ordner nicht aktualisiert werden. Bitte AURUM in einen beschreibbaren Ordner verschieben: %w", e)
	}
	if e = VerifyExecutable(p.Staged, p.NewSHA256, p.NewSize); e != nil {
		return "", nil, e
	}
	if e = copyExclusive(target, p.Helper); e != nil {
		return "", nil, e
	}
	if hash, e := FileSHA256(p.Helper); e != nil || hash != p.OldSHA256 {
		return "", nil, errors.New("Die laufende Anwendung hat sich geändert. Bitte AURUM neu starten.")
	}
	name := filepath.Join(dir, "plan.json")
	encoded, _ := json.Marshal(p)
	if e = os.WriteFile(name, encoded, 0600); e != nil {
		return "", nil, e
	}
	failed = false
	return name, p, nil
}
func LoadPlan(path, token string) (*InstallPlan, error) {
	if len(token) != 64 {
		return nil, errors.New("Ungültiger Update-Auftrag.")
	}
	if _, e := hex.DecodeString(token); e != nil {
		return nil, e
	}
	f, e := os.Open(path)
	if e != nil {
		return nil, e
	}
	defer f.Close()
	b, e := io.ReadAll(io.LimitReader(f, 16385))
	if e != nil || len(b) > 16384 {
		return nil, errors.New("Ungültiger Update-Auftrag.")
	}
	var p InstallPlan
	if json.Unmarshal(b, &p) != nil || p.Token != token || p.ParentPID <= 0 || !ValidVersion(p.Version) {
		return nil, errors.New("Ungültiger Update-Auftrag.")
	}
	dir := filepath.Dir(path)
	if filepath.Base(path) != "plan.json" || filepath.Base(dir) != token || !filepath.IsAbs(path) || !filepath.IsAbs(p.Target) || !strings.EqualFold(filepath.Ext(p.Target), ".exe") {
		return nil, errors.New("Ungültiger Update-Pfad.")
	}
	if p.Helper != filepath.Join(dir, "AURUM-Update.exe") || p.Staged != filepath.Join(filepath.Dir(p.Target), ".AURUM-new-"+token+".exe") || p.Backup != filepath.Join(filepath.Dir(p.Target), ".AURUM-previous-"+token+".exe") {
		return nil, errors.New("Ungültiger Update-Pfad.")
	}
	for _, s := range []string{p.OldSHA256, p.NewSHA256} {
		b, e := hex.DecodeString(s)
		if e != nil || len(b) != 32 {
			return nil, errors.New("Ungültige Update-Prüfsumme.")
		}
	}
	return &p, nil
}

type InstallHooks struct {
	Rename func(string, string) error
	Start  func(string, []string) error
}

func ApplyInstall(p InstallPlan, path string, h InstallHooks) error {
	if e := VerifyExecutable(p.Staged, p.NewSHA256, p.NewSize); e != nil {
		return e
	}
	old, e := FileSHA256(p.Target)
	if e != nil || old != p.OldSHA256 {
		return errors.New("Die bisherige AURUM.exe wurde inzwischen geändert. Update abgebrochen.")
	}
	if _, e = os.Lstat(p.Backup); !errors.Is(e, os.ErrNotExist) {
		return errors.New("Eine vorherige Update-Datei existiert bereits.")
	}
	if e = h.Rename(p.Target, p.Backup); e != nil {
		return errors.Join(e, h.Start(p.Target, nil))
	}
	if e = h.Rename(p.Staged, p.Target); e != nil {
		restore := h.Rename(p.Backup, p.Target)
		if restore == nil {
			return errors.Join(e, h.Start(p.Target, nil))
		}
		return errors.Join(e, restore)
	}
	if e = h.Start(p.Target, []string{"--aurum-update-applied", path, p.Token}); e != nil {
		return errors.Join(e, RollbackInstall(p, h))
	}
	return nil
}
func RollbackInstall(p InstallPlan, h InstallHooks) error {
	current, e := FileSHA256(p.Target)
	if e != nil || current != p.NewSHA256 {
		return errors.New("AURUM.exe wurde inzwischen verändert. Die vorherige EXE bleibt als Sicherung erhalten.")
	}
	backup, e := FileSHA256(p.Backup)
	if e != nil || backup != p.OldSHA256 {
		return errors.New("Die vorherige EXE konnte nicht geprüft werden.")
	}
	failed := p.Staged + ".failed"
	if e = h.Rename(p.Target, failed); e != nil {
		return e
	}
	if e = h.Rename(p.Backup, p.Target); e != nil {
		_ = h.Rename(failed, p.Target)
		return e
	}
	_ = os.Remove(failed)
	return h.Start(p.Target, nil)
}
func ConfirmInstall(path, token, exe string) error {
	p, e := LoadPlan(path, token)
	if e != nil {
		return e
	}
	exe, e = filepath.Abs(exe)
	if e != nil || !strings.EqualFold(exe, p.Target) {
		return errors.New("Update-Bestätigung gehört zu einer anderen Anwendung.")
	}
	if e = VerifyExecutable(exe, p.NewSHA256, p.NewSize); e != nil {
		return e
	}
	return os.WriteFile(path+".ok", []byte(token), 0600)
}
func InstallConfirmed(path, token string) bool {
	b, e := os.ReadFile(path + ".ok")
	return e == nil && string(b) == token
}
