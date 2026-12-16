package updates

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"testing"
)

func image(marker byte) []byte {
	b := make([]byte, 600)
	copy(b, "MZ")
	binary.LittleEndian.PutUint32(b[60:], 128)
	copy(b[128:], "PE\x00\x00")
	binary.LittleEndian.PutUint16(b[132:], 0x8664)
	binary.LittleEndian.PutUint16(b[148:], 240)
	binary.LittleEndian.PutUint16(b[150:], 0x22)
	binary.LittleEndian.PutUint16(b[152:], 0x20b)
	binary.LittleEndian.PutUint16(b[152+68:], 2)
	binary.LittleEndian.PutUint32(b[152+108:], 16)
	b[599] = marker
	return b
}
func sum(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func downloader(t *testing.T, want, body []byte, code int) (*Service, *int) {
	t.Helper()
	s := New(t.TempDir(), "0.1.0-beta.14")
	s.lastGood = &Offer{Version: "v0.1.0-beta.15", DownloadURL: releaseRoot + "download/v0.1.0-beta.15/" + AssetName, ReleaseURL: releaseRoot + "tag/v0.1.0-beta.15", Digest: "sha256:" + sum(want), Size: int64(len(want))}
	n := 0
	s.downloadClient = &http.Client{Transport: roundTrip(func(req *http.Request) (*http.Response, error) {
		n++
		if req.URL.String() != s.lastGood.DownloadURL {
			t.Fatal("wrong URL")
		}
		return &http.Response{StatusCode: code, Body: io.NopCloser(bytes.NewReader(body)), ContentLength: -1, Header: make(http.Header)}, nil
	})}
	return s, &n
}
func TestDownloadVerifiedAndCached(t *testing.T) {
	b := image(1)
	s, n := downloader(t, b, b, 200)
	var last Progress
	d, e := s.Download(context.Background(), func(p Progress) { last = p })
	if e != nil {
		t.Fatal(e)
	}
	if *n != 1 || last.Received != int64(len(b)) {
		t.Fatal(n, last)
	}
	if VerifyExecutable(d.File, d.SHA256, d.Size) != nil {
		t.Fatal("unverified result")
	}
	again, e := s.Download(context.Background(), nil)
	if e != nil || again.File != d.File || *n != 1 {
		t.Fatal("cache not reused", e)
	}
}
func TestInvalidDownloadsCleanPartialFiles(t *testing.T) {
	for _, c := range []struct {
		name       string
		want, body []byte
		code       int
	}{{"hash", image(1), image(2), 200}, {"partial", image(1), image(1)[:400], 200}, {"oversize", image(1), append(image(1), 1), 200}, {"not-pe", []byte("not a Windows application"), []byte("not a Windows application"), 200}, {"http", image(1), image(1), 503}} {
		t.Run(c.name, func(t *testing.T) {
			s, _ := downloader(t, c.want, c.body, c.code)
			if _, e := s.Download(context.Background(), nil); e == nil {
				t.Fatal("invalid download accepted")
			}
			parts, _ := filepath.Glob(filepath.Join(filepath.Dir(s.path), "Downloads", "*.part"))
			if len(parts) > 0 {
				t.Fatal("partial file retained")
			}
		})
	}
}
func TestMissingDigestSizeAndCancellation(t *testing.T) {
	for _, kind := range []string{"digest", "size", "cancel"} {
		t.Run(kind, func(t *testing.T) {
			s, n := downloader(t, image(1), image(1), 200)
			ctx := context.Background()
			if kind == "digest" {
				s.lastGood.Digest = ""
			}
			if kind == "size" {
				s.lastGood.Size = MaxDownloadBytes + 1
			}
			if kind == "cancel" {
				var cancel context.CancelFunc
				ctx, cancel = context.WithCancel(ctx)
				cancel()
			}
			if _, e := s.Download(ctx, nil); e == nil {
				t.Fatal("accepted")
			}
			if *n != 0 {
				t.Fatal("unnecessary network")
			}
		})
	}
}
func TestAssetRedirectRules(t *testing.T) {
	for _, v := range []string{"https://github.com/" + repository + "/releases/download/v1/AURUM.exe", "https://release-assets.githubusercontent.com/path?token=x", "https://objects.githubusercontent.com/path"} {
		u, _ := url.Parse(v)
		if !assetURLAllowed(u) {
			t.Fatal(v)
		}
	}
	for _, v := range []string{"http://release-assets.githubusercontent.com/x", "https://evil.test/x", "https://github.com/other/project/releases/download/v1/AURUM.exe", "https://github.com:443/" + repository + "/releases/download/v1/AURUM.exe", "https://user@release-assets.githubusercontent.com/x"} {
		u, _ := url.Parse(v)
		if assetURLAllowed(u) {
			t.Fatal(v)
		}
	}
}
func prepare(t *testing.T) (string, *InstallPlan, []byte, []byte) {
	t.Helper()
	root := filepath.Join(t.TempDir(), "AURUM mit Leerzeichen. ä")
	_ = os.Mkdir(root, 0700)
	old, new := image(1), image(2)
	target := filepath.Join(root, "AURUM.exe")
	download := filepath.Join(root, "download.exe")
	_ = os.WriteFile(target, old, 0700)
	_ = os.WriteFile(download, new, 0700)
	_ = os.Mkdir(filepath.Join(root, "Daten"), 0700)
	_ = os.WriteFile(filepath.Join(root, "Daten", "journal.json"), []byte("journal unchanged"), 0600)
	path, p, e := PrepareInstall(root, target, 123, Downloaded{download, "v0.1.0-beta.15", sum(new), int64(len(new))})
	if e != nil {
		t.Fatal(e)
	}
	return path, p, old, new
}
func TestInstallAcknowledgementAndJournal(t *testing.T) {
	path, p, old, new := prepare(t)
	q, e := LoadPlan(path, p.Token)
	if e != nil || q.Target != p.Target {
		t.Fatal(e)
	}
	calls := 0
	h := InstallHooks{os.Rename, func(target string, args []string) error {
		calls++
		if target != p.Target || len(args) != 3 || args[0] != "--aurum-update-applied" {
			t.Fatal(args)
		}
		return nil
	}}
	if e = ApplyInstall(*p, path, h); e != nil {
		t.Fatal(e)
	}
	b, _ := os.ReadFile(p.Target)
	backup, _ := os.ReadFile(p.Backup)
	if !bytes.Equal(b, new) || !bytes.Equal(backup, old) || calls != 1 {
		t.Fatal("bad install")
	}
	if InstallConfirmed(path, p.Token) {
		t.Fatal("ack too early")
	}
	if e = ConfirmInstall(path, p.Token, p.Target); e != nil {
		t.Fatal(e)
	}
	if !InstallConfirmed(path, p.Token) {
		t.Fatal("no ack")
	}
	journal, _ := os.ReadFile(filepath.Join(filepath.Dir(p.Target), "Daten", "journal.json"))
	if string(journal) != "journal unchanged" {
		t.Fatal("journal changed")
	}
}
func TestReplacementFailureRestoresOld(t *testing.T) {
	path, p, old, _ := prepare(t)
	calls, renames := 0, 0
	h := InstallHooks{func(a, b string) error {
		renames++
		if renames == 2 {
			return errors.New("blocked replacement")
		}
		return os.Rename(a, b)
	}, func(_ string, args []string) error {
		calls++
		if len(args) != 0 {
			t.Fatal("new launched")
		}
		return nil
	}}
	if ApplyInstall(*p, path, h) == nil {
		t.Fatal("expected failure")
	}
	b, _ := os.ReadFile(p.Target)
	if !bytes.Equal(b, old) || calls != 1 {
		t.Fatal("old not retained")
	}
}
func TestFailedNewLaunchRollsBack(t *testing.T) {
	path, p, old, _ := prepare(t)
	calls := 0
	h := InstallHooks{os.Rename, func(_ string, args []string) error {
		calls++
		if len(args) > 0 {
			return errors.New("new exe launch blocked")
		}
		return nil
	}}
	if ApplyInstall(*p, path, h) == nil {
		t.Fatal("expected error")
	}
	b, _ := os.ReadFile(p.Target)
	if !bytes.Equal(b, old) || calls != 2 {
		t.Fatal("rollback failed")
	}
}
func TestChangedTargetAndTamperedPlanRejected(t *testing.T) {
	path, p, _, _ := prepare(t)
	_ = os.WriteFile(p.Target, image(3), 0700)
	if ApplyInstall(*p, path, InstallHooks{os.Rename, func(string, []string) error { t.Fatal("launched"); return nil }}) == nil {
		t.Fatal("changed target replaced")
	}
	b, _ := os.ReadFile(path)
	var changed InstallPlan
	_ = json.Unmarshal(b, &changed)
	changed.Staged = filepath.Join(filepath.Dir(p.Staged), "other.exe")
	b, _ = json.Marshal(changed)
	_ = os.WriteFile(path, b, 0600)
	if _, e := LoadPlan(path, p.Token); e == nil {
		t.Fatal("tampered paths accepted")
	}
}
func TestRejectsWrongArchitectureConsoleAndDLL(t *testing.T) {
	for _, kind := range []string{"arch", "console", "dll"} {
		t.Run(kind, func(t *testing.T) {
			b := image(1)
			switch kind {
			case "arch":
				binary.LittleEndian.PutUint16(b[132:], 0x14c)
			case "console":
				binary.LittleEndian.PutUint16(b[152+68:], 3)
			case "dll":
				binary.LittleEndian.PutUint16(b[150:], 0x2022)
			}
			p := filepath.Join(t.TempDir(), "AURUM.exe")
			_ = os.WriteFile(p, b, 0700)
			if VerifyExecutable(p, sum(b), int64(len(b))) == nil {
				t.Fatal("wrong format accepted")
			}
		})
	}
}

func TestRejectsCOFFWithoutExecutableSignature(t *testing.T) {
	// debug/pe also reads raw COFF objects. Executable-like flags alone do not
	// make such a file a Windows application.
	b := image(1)[132:]
	p := filepath.Join(t.TempDir(), "AURUM.exe")
	if e := os.WriteFile(p, b, 0700); e != nil {
		t.Fatal(e)
	}
	if VerifyExecutable(p, sum(b), int64(len(b))) == nil {
		t.Fatal("raw COFF accepted as an executable")
	}
}

func TestCancellationDuringTransferRemovesPartialFile(t *testing.T) {
	b := image(1)
	s, _ := downloader(t, b, b, 200)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if _, e := s.Download(ctx, func(Progress) { cancel() }); !errors.Is(e, context.Canceled) {
		t.Fatalf("expected cancellation, got %v", e)
	}
	files, e := os.ReadDir(filepath.Join(filepath.Dir(s.path), "Downloads"))
	if e != nil || len(files) != 0 {
		t.Fatalf("cancelled download retained files: %v, %v", files, e)
	}
}
