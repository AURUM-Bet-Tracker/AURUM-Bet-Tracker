package updates

import (
	"context"
	"crypto/sha256"
	"debug/pe"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const MaxDownloadBytes int64 = 256 << 20

type Progress struct {
	Received int64 `json:"received"`
	Total    int64 `json:"total"`
}
type Downloaded struct {
	File    string `json:"-"`
	Version string `json:"version"`
	SHA256  string `json:"sha256"`
	Size    int64  `json:"size"`
}

func digestValue(value string) (string, error) {
	if !strings.HasPrefix(value, "sha256:") {
		return "", errors.New("Für diesen Release fehlt die SHA-256-Prüfsumme. Bitte den Entwickler informieren.")
	}
	s := strings.TrimPrefix(value, "sha256:")
	b, e := hex.DecodeString(s)
	if e != nil || len(b) != 32 {
		return "", errors.New("Ungültige SHA-256-Prüfsumme im Release.")
	}
	return strings.ToLower(s), nil
}
func assetURLAllowed(u *url.URL) bool {
	if u == nil || u.Scheme != "https" || u.User != nil || u.Port() != "" {
		return false
	}
	switch u.Hostname() {
	case "github.com":
		return strings.HasPrefix(u.EscapedPath(), "/"+repository+"/releases/download/")
	case "release-assets.githubusercontent.com", "objects.githubusercontent.com":
		return true
	}
	return false
}
func assetClient() *http.Client {
	return &http.Client{Timeout: 10 * time.Minute, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) > 5 || !assetURLAllowed(req.URL) {
			return errors.New("Unerwartete Weiterleitung beim Update-Download.")
		}
		return nil
	}}
}
func FileSHA256(path string) (string, error) {
	f, e := os.Open(path)
	if e != nil {
		return "", e
	}
	defer f.Close()
	h := sha256.New()
	if _, e = io.Copy(h, io.LimitReader(f, MaxDownloadBytes+1)); e != nil {
		return "", e
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
func VerifyExecutable(path, hash string, size int64) error {
	info, e := os.Lstat(path)
	if e != nil {
		return e
	}
	if !info.Mode().IsRegular() || size <= 0 || size > MaxDownloadBytes || info.Size() != size {
		return errors.New("Die Update-Datei ist unvollständig oder ungültig.")
	}
	actual, e := FileSHA256(path)
	if e != nil {
		return e
	}
	if actual != hash {
		return errors.New("Die Prüfsumme der Update-Datei stimmt nicht. Bitte erneut herunterladen.")
	}
	file, e := os.Open(path)
	if e != nil {
		return e
	}
	defer file.Close()
	var magic [2]byte
	if _, e = file.ReadAt(magic[:], 0); e != nil || magic != [2]byte{'M', 'Z'} {
		return errors.New("Die Update-Datei ist keine gültige Windows-Anwendung.")
	}
	f, e := pe.NewFile(file)
	if e != nil {
		return errors.New("Die Update-Datei ist keine gültige Windows-Anwendung.")
	}
	header, ok := f.OptionalHeader.(*pe.OptionalHeader64)
	if !ok || f.Machine != pe.IMAGE_FILE_MACHINE_AMD64 || header.Subsystem != pe.IMAGE_SUBSYSTEM_WINDOWS_GUI || f.Characteristics&pe.IMAGE_FILE_EXECUTABLE_IMAGE == 0 || f.Characteristics&pe.IMAGE_FILE_DLL != 0 {
		return errors.New("Die Update-Datei ist nicht für AURUM unter Windows 64 Bit geeignet.")
	}
	return nil
}

type progressWriter struct {
	written, total int64
	last           time.Time
	notify         func(Progress)
}

func (p *progressWriter) Write(b []byte) (int, error) {
	p.written += int64(len(b))
	if p.notify != nil && (p.last.IsZero() || time.Since(p.last) >= 100*time.Millisecond || p.written >= p.total) {
		p.notify(Progress{p.written, p.total})
		p.last = time.Now()
	}
	return len(b), nil
}
func (s *Service) Download(ctx context.Context, notify func(Progress)) (*Downloaded, error) {
	if e := ctx.Err(); e != nil {
		return nil, e
	}
	s.mu.Lock()
	var o Offer
	if validOffer(s.lastGood) {
		o = *s.lastGood
	}
	root := filepath.Dir(s.path)
	s.mu.Unlock()
	if !validOffer(&o) {
		return nil, errors.New("Kein gültiges AURUM-Update angeboten.")
	}
	hash, e := digestValue(o.Digest)
	if e != nil {
		return nil, e
	}
	if o.Size <= 0 || o.Size > MaxDownloadBytes {
		return nil, errors.New("Ungültige Größe der Update-Datei.")
	}
	dir := filepath.Join(root, "Downloads")
	if e = os.MkdirAll(dir, 0700); e != nil {
		return nil, e
	}
	dest := filepath.Join(dir, hash+".exe")
	d := &Downloaded{dest, o.Version, hash, o.Size}
	if VerifyExecutable(dest, hash, o.Size) == nil {
		if notify != nil {
			notify(Progress{o.Size, o.Size})
		}
		return d, nil
	}
	req, e := http.NewRequestWithContext(ctx, http.MethodGet, o.DownloadURL, nil)
	if e != nil {
		return nil, e
	}
	req.Header.Set("User-Agent", "AURUM/"+s.current)
	req.Header.Set("Accept", "application/octet-stream")
	client := s.downloadClient
	if client == nil {
		client = assetClient()
	}
	res, e := client.Do(req)
	if e != nil {
		return nil, fmt.Errorf("Update-Download fehlgeschlagen: %w", e)
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return nil, fmt.Errorf("Update-Download fehlgeschlagen (HTTP %d).", res.StatusCode)
	}
	if res.ContentLength > 0 && res.ContentLength != o.Size {
		return nil, errors.New("Die Größe des Downloads stimmt nicht mit dem Release überein.")
	}
	f, e := os.CreateTemp(dir, "aurum-download-*.part")
	if e != nil {
		return nil, e
	}
	name := f.Name()
	defer os.Remove(name)
	n, e := io.Copy(io.MultiWriter(f, &progressWriter{total: o.Size, notify: notify}), io.LimitReader(res.Body, o.Size+1))
	if e == nil && n != o.Size {
		e = errors.New("Die Update-Datei ist unvollständig. Bitte erneut herunterladen.")
	}
	if e == nil {
		e = f.Sync()
	}
	ce := f.Close()
	if e != nil {
		return nil, e
	}
	if ce != nil {
		return nil, ce
	}
	if e = ctx.Err(); e != nil {
		return nil, e
	}
	if e = VerifyExecutable(name, hash, o.Size); e != nil {
		return nil, e
	}
	if e = replaceFile(name, dest); e != nil {
		return nil, e
	}
	return d, nil
}
