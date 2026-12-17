//go:build windows

package main

import (
	"crypto/rand"
	"crypto/subtle"
	_ "embed"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"aurum.local/desktop/internal/analysis"
	"aurum.local/desktop/internal/backup"
	"aurum.local/desktop/internal/datahome"
	"aurum.local/desktop/internal/entry"
	"aurum.local/desktop/internal/ladder"
	"aurum.local/desktop/internal/live"
	"aurum.local/desktop/internal/storage"
	webview "github.com/jchv/go-webview2"
	"github.com/jchv/go-webview2/webviewloader"
	"golang.org/x/sys/windows"
)

const Version = "0.1.0-beta.15"
const runtimeDownload = "https://developer.microsoft.com/microsoft-edge/webview2/"

//go:embed ui.html
var applicationHTML string

//go:embed native_bridge.js
var nativeBridgeJS string

var messageBoxW = syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW")

func message(text string, flags uintptr) uintptr {
	title, _ := syscall.UTF16PtrFromString("AURUM Desktop")
	content, _ := syscall.UTF16PtrFromString(text)
	result, _, _ := messageBoxW.Call(0, uintptr(unsafe.Pointer(content)), uintptr(unsafe.Pointer(title)), flags)
	return result
}

// TestBuild is set by the private test build only. Production resolves and migrates the public data directory.
var TestBuild string

func main() {
	if runUpdateHelper() {
		return
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	base, err := os.UserCacheDir()
	if err != nil {
		message("Der lokale Datenordner konnte nicht ermittelt werden: "+err.Error(), 0x10)
		return
	}
	// Keep the same instance-lock name as old releases. Acquire it before
	// opening or moving data so an older running version cannot race migration.
	instanceName := "Local\\AURUM.Desktop.Journal"
	if TestBuild == "1" {
		instanceName += ".Beta15Test"
	}
	lockName, _ := windows.UTF16PtrFromString(instanceName)
	lock, err := windows.CreateMutex(nil, false, lockName)
	if lock != 0 {
		defer windows.CloseHandle(lock)
	}
	if errors.Is(err, windows.ERROR_ALREADY_EXISTS) {
		message("AURUM ist bereits geöffnet. Bitte nutze das vorhandene Fenster.", 0x40)
		return
	}
	if err != nil {
		message("AURUM konnte den Datenspeicher nicht exklusiv öffnen: "+err.Error(), 0x10)
		return
	}
	var home datahome.Home
	if TestBuild == "1" {
		home.Dir = filepath.Join(base, "AURUM Testlabor Beta15")
		err = os.MkdirAll(home.Dir, 0700)
	} else {
		home, err = datahome.Resolve(base)
	}
	if err != nil {
		message("Der Datenordner konnte nicht vorbereitet werden:\n\n"+err.Error(), 0x10)
		return
	}
	root := home.Dir
	backups := backup.New(root, Version)
	if err := backups.Recover(); err != nil {
		message("Eine unterbrochene Wiederherstellung konnte nicht sicher zurückgesetzt werden. Es werden keine Daten überschrieben.\n\n"+err.Error(), 0x10)
		return
	}
	if TestBuild == "1" {
		path := filepath.Join(root, "Updates", "preferences.json")
		if _, e := os.Stat(path); errors.Is(e, os.ErrNotExist) {
			if e = os.MkdirAll(filepath.Dir(path), 0700); e == nil {
				e = storage.AtomicWrite(path, []byte(`{"enabled":false,"repository":"LowkeyPicks/AURUM-Bet-Tracker"}`))
			}
			if e != nil {
				log.Printf("Test update preference: %v", e)
			}
		}
	}
	entryStore := entry.New(root)
	ladderStore := ladder.New(filepath.Join(root, "Leiter"))
	liveStore := live.New(filepath.Join(root, "Live"))
	store, err := storage.New(filepath.Join(root, "Daten"))
	if err != nil {
		message("Der Datenordner konnte nicht geöffnet werden: "+err.Error(), 0x10)
		return
	}
	logFile, err := os.OpenFile(filepath.Join(root, "AURUM.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if err == nil {
		defer logFile.Close()
		log.SetOutput(logFile)
		if err := debug.SetCrashOutput(logFile, debug.CrashOptions{}); err != nil {
			log.Printf("Crash diagnostics unavailable: %v", err)
		}
		log.Printf("AURUM public %s started", Version)
		defer log.Printf("AURUM public %s stopped", Version)
		if home.Migrated {
			log.Print("Application data folder renamed; existing journal and profiles retained")
		}
	}
	installed, err := webviewloader.GetInstalledVersion()
	if err != nil || installed == "" {
		result := message("Für AURUM wird die kostenlose Microsoft Edge WebView2 Runtime benötigt.\n\nJetzt die offizielle Microsoft-Downloadseite öffnen?", 0x24)
		if result == 6 {
			_ = exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", runtimeDownload).Start()
		}
		return
	}
	secretBytes := make([]byte, 32)
	if _, err := rand.Read(secretBytes); err != nil {
		message("Die Anwendung konnte nicht initialisiert werden.", 0x10)
		return
	}
	secret := hex.EncodeToString(secretBytes)
	catalog := analysis.NewCatalogStore(filepath.Join(root, "Analysen", "seiten.json"))
	if err := catalog.PreserveLegacyDefaults(filepath.Join(root, "AURUM.log")); err != nil {
		log.Printf("Analysis catalog upgrade: %v", err)
	}
	w := webview.NewWithOptions(webview.WebViewOptions{Debug: false, DataPath: filepath.Join(root, "Browsercache"), AutoFocus: true, WindowOptions: webview.WindowOptions{Title: func() string {
		if TestBuild == "1" {
			return "AURUM · Statistik-Testversion"
		}
		return "AURUM - Dein privates Wettjournal"
	}(), Width: 1380, Height: 930, Center: true, IconId: applicationIconID}})
	if w == nil {
		message("Das Anwendungsfenster konnte nicht geöffnet werden. Bitte die WebView2 Runtime prüfen. Details: "+filepath.Join(root, "AURUM.log"), 0x10)
		return
	}
	defer w.Destroy()
	var closeAllowed bool
	updater := newUpdateHost(root, w.Dispatch, w.Eval, func() { closeAllowed = true; w.Destroy() })
	defer func() { updater.Close() }()
	w.SetSize(760, 640, webview.HintMin)
	applyWindowIcons(uintptr(w.Window()))
	applyWindowAppearance(uintptr(w.Window()))
	analyses := newAnalysisHost(uintptr(w.Window()), root, catalog, w.Dispatch, w.SetContentHeight, func(state analysisState) {
		encoded, _ := json.Marshal(state)
		w.Dispatch(func() {
			w.Eval("window.dispatchEvent(new CustomEvent('aurum-analysis-state',{detail:" + string(encoded) + "}));")
		})
	})
	w.SetClientResizeHandler(func(_, _ int32) { analyses.Resize() })
	defer analyses.Close()
	uiLanguage := "de"
	var reloadUI func()
	backupLocked := false
	backupGeneration := 0
	restoreNotice := false
	uiReady, closePending := false, false
	var closeAt time.Time
	w.SetCloseHandler(func() bool {
		if !closeAllowed && updater.IsInstalling() {
			return false
		}
		if !uiReady || closeAllowed {
			return true
		}
		if backupLocked {
			// An incomplete rollback explicitly requires a restart. Its durable
			// marker is recovered before stores open on the next launch.
			return backups.Pending()
		}
		if closePending {
			if time.Since(closeAt) > 3*time.Second && message("AURUM wartet noch auf das Speichern. Trotzdem schließen? Ungespeicherte Eingaben können dabei verloren gehen.", 0x34) == 6 {
				closeAllowed = true
				return true
			}
			return false
		}
		closePending = true
		closeAt = time.Now()
		w.Dispatch(func() { w.Eval("window.dispatchEvent(new Event('aurum-app-close'))") })
		return false
	})
	err = w.Bind("aurumRPC", func(token, operation, payload, expected string, recoverCorrupt bool) (any, error) {
		if subtle.ConstantTimeCompare([]byte(token), []byte(secret)) != 1 {
			return nil, errors.New("Nicht erlaubter Anwendungszugriff")
		}
		if backupLocked && operation != "backup-reload" {
			return nil, errors.New("Eine Gesamtsicherung wird wiederhergestellt. Bitte auf den Abschluss warten oder AURUM neu starten")
		}
		switch operation {
		case "app-ready":
			uiReady = true
			confirmAppliedUpdate()
			return true, nil
		case "app-close-result":
			closePending = false
			if payload == "saved" {
				closeAllowed = true
				w.Destroy()
			} else if payload == "stay" {
				// A failed save must not trap the user in an unclosable window.
				// Keep native modal loops outside WebMessageReceived.
				w.Dispatch(func() {
					text := "Die Speicherung ist noch nicht sicher abgeschlossen. Ungespeicherte Eingaben können verloren gehen. Trotzdem AURUM schließen?"
					if uiLanguage == "en" {
						text = "Saving has not completed safely. Unsaved entries may be lost. Close AURUM anyway?"
					}
					if message(text, 0x34) == 6 {
						closeAllowed = true
						w.Destroy()
					}
				})
			}
			return true, nil
		case "entry-load":
			return entryStore.Load()
		case "entry-save":
			var request struct {
				Data     string `json:"data"`
				Expected string `json:"expected"`
			}
			if len(payload) > entry.MaxBytes*3+1024 || json.Unmarshal([]byte(payload), &request) != nil {
				return nil, errors.New("Ungültige Eingabe-Einstellungen")
			}
			return entryStore.Save([]byte(request.Data), request.Expected)
		case "backup-create":
			if _, e := entryStore.Load(); e != nil {
				return nil, e
			}
			j, e := store.Load()
			if e != nil {
				return nil, e
			}
			if j.Error != "" {
				return nil, errors.New(j.Error)
			}
			p, e := liveStore.Load()
			if e != nil {
				return nil, e
			}
			if p.Error != "" {
				return nil, errors.New(p.Error)
			}
			l, e := ladderStore.Load()
			if e != nil {
				return nil, e
			}
			if l.Error != "" {
				return nil, errors.New(l.Error)
			}
			if _, e = catalog.Load(); e != nil {
				return nil, e
			}
			return backups.Capture()
		case "backup-inspect":
			return backups.Inspect([]byte(payload))
		case "backup-previous":
			return backups.Previous()
		case "backup-restore":
			var request struct {
				Data      string `json:"data"`
				Expected  string `json:"expected"`
				RequestID string `json:"requestId"`
			}
			if len(payload) > backup.MaxBytes*3+1024 || json.Unmarshal([]byte(payload), &request) != nil || len(request.RequestID) < 1 || len(request.RequestID) > 64 {
				return nil, errors.New("Ungültiger Wiederherstellungsauftrag")
			}
			if _, e := backup.Decode([]byte(request.Data)); e != nil {
				return nil, e
			}
			backupLocked = true
			backupGeneration++
			w.Dispatch(func() {
				before, _ := catalog.Current()
				updater.Close()
				err := backups.Restore([]byte(request.Data), request.Expected)
				updater = newUpdateHost(root, w.Dispatch, w.Eval, func() { closeAllowed = true; w.Destroy() })
				if err == nil {
					after, e := catalog.Load()
					if e != nil {
						log.Printf("Restore complete, analysis reload needs retry: %v", e)
					} else {
						analyses.CatalogChanged(before.Sites, after.Sites)
						analyses.Hide()
					}
				}
				if err != nil && !backups.Pending() {
					backupLocked = false
				}
				result := map[string]any{"requestId": request.RequestID, "result": map[string]bool{"restored": err == nil}, "error": ""}
				if err != nil {
					result["error"] = err.Error()
				}
				encoded, _ := json.Marshal(result)
				w.Eval("window.dispatchEvent(new CustomEvent('aurum-backup-result',{detail:" + string(encoded) + "}));")
			})
			return true, nil
		case "backup-reload":
			if !backupLocked || backups.Pending() {
				return nil, errors.New("Die Wiederherstellung ist noch nicht sicher abgeschlossen")
			}
			w.Dispatch(func() {
				backupLocked = false
				restoreNotice = true
				if reloadUI != nil {
					reloadUI()
				}
			})
			return true, nil
		case "updates-status", "updates-check", "updates-preferences", "updates-download", "updates-cancel", "updates-install":
			return updater.Handle(operation, payload)
		case "live-load":
			return liveStore.Load()
		case "live-save":
			if len(payload) > live.MaxBytes+1024 {
				return nil, errors.New("Live-Datei ist zu groß")
			}
			var request struct {
				Data     string `json:"data"`
				Expected string `json:"expected"`
				Recover  bool   `json:"recover"`
			}
			if err := json.Unmarshal([]byte(payload), &request); err != nil {
				return nil, err
			}
			return liveStore.Save(request.Data, request.Expected, request.Recover)

		case "ladder-load":
			return ladderStore.Load()
		case "ladder-save":
			if len(payload) > ladder.MaxBytes+1024 {
				return nil, errors.New("Leiterdatei ist zu groß")
			}
			var request struct {
				Data     string `json:"data"`
				Expected string `json:"expected"`
				Recover  bool   `json:"recover"`
			}
			if err := json.Unmarshal([]byte(payload), &request); err != nil {
				return nil, err
			}
			return ladderStore.Save(request.Data, request.Expected, request.Recover)

		case "analysis-catalog-load":
			return catalog.Load()
		case "analysis-catalog-save":
			var request struct {
				Sites     []analysis.Site `json:"sites"`
				Expected  string          `json:"expected"`
				RequestID string          `json:"requestId"`
			}
			if len(payload) > analysis.MaxCatalogBytes {
				return nil, errors.New("Die Analyseliste ist zu groß")
			}
			if err := json.Unmarshal([]byte(payload), &request); err != nil {
				return nil, err
			}
			if len(request.RequestID) < 1 || len(request.RequestID) > 64 {
				return nil, errors.New("Ungültiger Webseitenauftrag")
			}
			// Updating a destination/removing a bookmark can close a controller.
			// Persist and reconcile outside WebMessageReceived, as with tab close.
			generation := backupGeneration
			w.Dispatch(func() {
				if backupLocked || generation != backupGeneration {
					return
				}
				before, saveErr := catalog.Current()
				var snapshot analysis.CatalogSnapshot
				if saveErr == nil {
					snapshot, saveErr = catalog.Save(request.Sites, request.Expected)
				}
				if saveErr == nil {
					snapshot.Invalidated = analyses.CatalogChanged(before.Sites, snapshot.Sites)
				}
				result := struct {
					RequestID string                   `json:"requestId"`
					Result    analysis.CatalogSnapshot `json:"result"`
					Error     string                   `json:"error"`
				}{RequestID: request.RequestID, Result: snapshot}
				if saveErr != nil {
					result.Error = saveErr.Error()
				}
				encoded, _ := json.Marshal(result)
				w.Eval("window.dispatchEvent(new CustomEvent('aurum-analysis-catalog-result',{detail:" + string(encoded) + "}));")
			})
			return true, nil
		case "analysis-open":
			var request struct {
				Site      string        `json:"site"`
				Rect      analysis.Rect `json:"rect"`
				RequestID string        `json:"requestId"`
				Fresh     bool          `json:"fresh"`
			}
			if err := analysisPayload(payload, &request); err != nil {
				return nil, err
			}
			if len(request.RequestID) < 1 || len(request.RequestID) > 64 {
				return nil, errors.New("Ungültiger Webseitenauftrag")
			}
			if _, err := catalog.Find(request.Site); err != nil {
				return nil, err
			}
			// WebView2 forbids nested message pumps inside its event callbacks.
			// Bind runs in WebMessageReceived: create the controller only after that
			// callback has returned, then complete the trusted request by ID.
			generation := backupGeneration
			w.Dispatch(func() {
				if backupLocked || generation != backupGeneration {
					return
				}
				state, openErr := analyses.Open(request.Site, request.Rect, request.Fresh)
				result := struct {
					RequestID string        `json:"requestId"`
					Result    analysisState `json:"result"`
					Error     string        `json:"error"`
				}{RequestID: request.RequestID, Result: state}
				if openErr != nil {
					result.Error = openErr.Error()
				}
				encoded, _ := json.Marshal(result)
				w.Eval("window.dispatchEvent(new CustomEvent('aurum-analysis-open-result',{detail:" + string(encoded) + "}));")
			})
			return true, nil
		case "analysis-layout":
			var rect analysis.Rect
			if err := analysisPayload(payload, &rect); err != nil {
				return nil, err
			}
			return analyses.Resume(rect)
		case "analysis-hide":
			analyses.Hide()
			return true, nil
		case "analysis-close":
			var request struct {
				Site      string `json:"site"`
				RequestID string `json:"requestId"`
			}
			if err := analysisPayload(payload, &request); err != nil {
				return nil, err
			}
			if len(request.RequestID) < 1 || len(request.RequestID) > 64 {
				return nil, errors.New("Ungültiger Webseitenauftrag")
			}
			generation := backupGeneration
			closeTab := func(id string) error {
				if backupLocked || generation != backupGeneration {
					return errors.New("Die Ansicht wird neu geladen")
				}
				return analyses.CloseTab(id)
			}
			err := analysis.ScheduleClose(request.Site, w.Dispatch, closeTab, func(closeErr error) {
				if backupLocked || generation != backupGeneration {
					return
				}
				result := struct {
					RequestID string `json:"requestId"`
					Result    bool   `json:"result"`
					Error     string `json:"error"`
				}{RequestID: request.RequestID, Result: closeErr == nil}
				if closeErr != nil {
					result.Error = closeErr.Error()
				}
				encoded, _ := json.Marshal(result)
				w.Eval("window.dispatchEvent(new CustomEvent('aurum-analysis-close-result',{detail:" + string(encoded) + "}));")
			}, catalog.Find)
			return true, err
		case "analysis-command":
			var command string
			if err := analysisPayload(payload, &command); err != nil {
				return nil, err
			}
			return analyses.Command(command)
		case "analysis-site-external":
			var id string
			if err := analysisPayload(payload, &id); err != nil {
				return nil, err
			}
			site, err := catalog.Find(id)
			if err != nil {
				return nil, err
			}
			return true, openAnalysisURL(uintptr(w.Window()), site.URL)
		case "language":
			if payload != "de" && payload != "en" {
				return nil, errors.New("Invalid language")
			}
			uiLanguage = payload
			title := "AURUM - Dein privates Wettjournal"
			if payload == "en" {
				title = "AURUM - Your private betting journal"
			}
			w.SetTitle(title)
			return true, nil
		case "appearance":
			switch payload {
			case "classic", "court":
			default:
				return nil, errors.New("Ungültiges Design")
			}
			w.Dispatch(func() { applyWindowDesign(uintptr(w.Window()), payload) })
			return true, nil
		case "clipboard-read":
			return readClipboard(uintptr(w.Window()))
		case "clipboard-write":
			if len(payload) > clipboardLimit {
				return nil, errors.New("Der Text ist zu groß oder enthält ungültige Zeichen.")
			}
			return true, writeClipboard(uintptr(w.Window()), payload)
		case "load":
			snapshot, e := store.Load()
			notice := restoreNotice
			restoreNotice = false
			return struct {
				storage.Snapshot
				FullBackupAt string `json:"fullBackupAt"`
				Restored     bool   `json:"restored"`
			}{snapshot, backups.LastExport(), notice}, e
		case "save":
			return store.Save(payload, expected, recoverCorrupt)
		case "noteBackup":
			return backups.NoteExport()
		case "folder":
			return true, exec.Command("explorer.exe", store.Dir).Start()
		case "export":
			var file struct {
				Name   string `json:"name"`
				Base64 string `json:"base64"`
			}
			if len(payload) > 90*1024*1024 {
				return nil, errors.New("Export ist zu groß")
			}
			if err := json.Unmarshal([]byte(payload), &file); err != nil {
				return nil, err
			}
			name := filepath.Base(file.Name)
			extension := strings.ToLower(filepath.Ext(name))
			if extension != ".json" && extension != ".csv" && extension != ".png" && extension != ".pdf" {
				return nil, errors.New("Nicht unterstütztes Exportformat")
			}
			data, err := base64.StdEncoding.DecodeString(file.Base64)
			if err != nil {
				return nil, err
			}
			if len(data) > 64*1024*1024 {
				return nil, errors.New("Export ist zu groß")
			}
			destination, cancelled, err := saveDialog(uintptr(w.Window()), name, extension, uiLanguage)
			if err != nil {
				return nil, err
			}
			if cancelled {
				return map[string]any{"saved": false}, nil
			}
			relative, err := filepath.Rel(root, destination)
			if err == nil && relative != ".." && !strings.HasPrefix(relative, ".."+string(os.PathSeparator)) {
				return nil, errors.New("Bitte Exporte außerhalb des internen AURUM-Datenordners speichern")
			}
			if err := storage.AtomicWrite(destination, data); err != nil {
				return nil, fmt.Errorf("Datei konnte nicht gespeichert werden: %w", err)
			}
			return map[string]any{"saved": true, "path": destination}, nil
		default:
			return nil, errors.New("Unbekannte Anwendungsfunktion")
		}
	})
	if err != nil {
		message("Die Datenschnittstelle konnte nicht eingerichtet werden: "+err.Error(), 0x10)
		return
	}
	// The secret exists only in this embedded document. Other pages can never
	// call native filesystem functions merely by navigating inside the WebView.
	tokenJSON, _ := json.Marshal(secret)
	bootstrap := strings.Replace(nativeBridgeJS, "/*__SESSION_TOKEN__*/\"\"", string(tokenJSON), 1)
	html := strings.Replace(applicationHTML, "/*__NATIVE_BOOTSTRAP__*/", bootstrap, 1)
	if TestBuild == "1" {
		html = strings.Replace(html, "<body>", `<body><p class="test-build-note">AURUM Test 1 · Eigener Datenordner · Öffentliches Journal bleibt unverändert</p>`, 1)
	}
	reloadUI = func() { uiReady = false; w.SetHtml(html) }
	w.SetHtml(html)
	w.Run()
}
