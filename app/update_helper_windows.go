//go:build windows

package main

import (
	"aurum.local/desktop/internal/updates"
	"fmt"
	"golang.org/x/sys/windows"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

func runUpdateHelper() bool {
	if len(os.Args) < 2 || os.Args[1] != "--aurum-update-helper" {
		return false
	}
	if len(os.Args) != 4 {
		return true
	}
	path, token := os.Args[2], os.Args[3]
	p, e := updates.LoadPlan(path, token)
	if e != nil {
		message("AURUM-Update: "+e.Error(), 0x10)
		return true
	}
	self, e := os.Executable()
	if e != nil || !strings.EqualFold(self, p.Helper) {
		return true
	}
	h, e := windows.OpenProcess(windows.SYNCHRONIZE, false, uint32(p.ParentPID))
	if e != nil {
		message("AURUM-Update konnte nicht auf das Schließen der bisherigen Version warten. Die bisherige EXE bleibt erhalten.", 0x10)
		return true
	}
	defer windows.CloseHandle(h)
	if e = os.WriteFile(path+".waiting", []byte(token), 0600); e != nil {
		return true
	}
	result, e := windows.WaitForSingleObject(h, 60000)
	if e != nil || result != windows.WAIT_OBJECT_0 {
		message("AURUM ist noch geöffnet. Das Update wurde nicht installiert. Bitte erneut versuchen.", 0x30)
		return true
	}
	if _, e = os.Stat(path + ".cancelled"); e == nil {
		_ = os.Remove(p.Staged)
		return true
	}
	var child *exec.Cmd
	hooks := updates.InstallHooks{Rename: os.Rename, Start: func(target string, args []string) error {
		cmd := exec.Command(target, args...)
		cmd.Dir = filepath.Dir(target)
		if e := cmd.Start(); e != nil {
			return e
		}
		child = cmd
		return nil
	}}
	if e = updates.ApplyInstall(*p, path, hooks); e != nil {
		_ = os.WriteFile(path+".error", []byte(e.Error()), 0600)
		message("AURUM-Update konnte nicht abgeschlossen werden.\n\n"+e.Error(), 0x10)
		return true
	}
	exited := make(chan error, 1)
	go func() { exited <- child.Wait() }()
	deadline := time.NewTimer(45 * time.Second)
	defer deadline.Stop()
	ticker := time.NewTicker(150 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			if updates.InstallConfirmed(path, token) {
				_ = os.Remove(p.Backup)
				return true
			}
		case <-exited:
			if updates.InstallConfirmed(path, token) {
				_ = os.Remove(p.Backup)
				return true
			}
			if e := updates.RollbackInstall(*p, hooks); e != nil {
				message("Die neue AURUM-Version konnte nicht starten.\n\n"+e.Error(), 0x10)
			} else {
				message("Die neue AURUM-Version konnte nicht starten. Die vorherige Version wurde wiederhergestellt.", 0x30)
			}
			return true
		case <-deadline.C:
			_ = os.WriteFile(path+".error", []byte("startup-not-confirmed"), 0600)
			message("AURUM hat den Start noch nicht bestätigt. Die vorherige EXE bleibt vorsorglich erhalten:\n\n"+p.Backup, 0x30)
			return true
		}
	}
}
func confirmAppliedUpdate() {
	if len(os.Args) == 4 && os.Args[1] == "--aurum-update-applied" {
		exe, e := os.Executable()
		if e == nil {
			e = updates.ConfirmInstall(os.Args[2], os.Args[3], exe)
		}
		if e != nil {
			log.Printf("Update confirmation: %v", e)
		}
	}
}
func startUpdateHelper(root string, d updates.Downloaded) error {
	exe, e := os.Executable()
	if e != nil {
		return e
	}
	path, p, e := updates.PrepareInstall(root, exe, os.Getpid(), d)
	if e != nil {
		return e
	}
	cmd := exec.Command(p.Helper, "--aurum-update-helper", path, p.Token)
	cmd.Dir = filepath.Dir(p.Helper)
	if e = cmd.Start(); e != nil {
		_ = os.Remove(p.Staged)
		return e
	}
	for i := 0; i < 500; i++ {
		if b, e := os.ReadFile(path + ".waiting"); e == nil && string(b) == p.Token {
			return nil
		}
		time.Sleep(10 * time.Millisecond)
	}
	_ = os.WriteFile(path+".cancelled", []byte(p.Token), 0600)
	_ = cmd.Process.Kill()
	_ = os.Remove(p.Staged)
	return fmt.Errorf("Der Update-Helfer hat nicht rechtzeitig geantwortet. AURUM bleibt geöffnet.")
}
