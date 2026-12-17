//go:build windows

package main

import (
	"aurum.local/desktop/internal/updates"
	"context"
	"encoding/json"
	"errors"
	"strings"
	"sync"
)

type updateHost struct {
	service                 *updates.Service
	ctx                     context.Context
	cancel                  context.CancelFunc
	wg                      sync.WaitGroup
	mu                      sync.Mutex
	root                    string
	downloading, installing bool
	downloadCancel          context.CancelFunc
	prepared                *updates.Downloaded
	dispatch                func(func())
	eval                    func(string)
	restart                 func()
}

func newUpdateHost(root string, dispatch func(func()), eval func(string), restart func()) *updateHost {
	ctx, cancel := context.WithCancel(context.Background())
	return &updateHost{service: updates.New(root, Version), ctx: ctx, cancel: cancel, root: root, dispatch: dispatch, eval: eval, restart: restart}
}
func (h *updateHost) IsInstalling() bool { h.mu.Lock(); defer h.mu.Unlock(); return h.installing }
func (h *updateHost) Close()             { h.cancel(); h.wg.Wait() }
func (h *updateHost) emit(channel string, data any) {
	b, _ := json.Marshal(data)
	h.dispatch(func() {
		if h.ctx.Err() == nil {
			h.eval("window.dispatchEvent(new CustomEvent('" + channel + "',{detail:" + string(b) + "}));")
		}
	})
}
func requestID(payload string) (string, error) {
	var r struct {
		RequestID string `json:"requestId"`
	}
	if len(payload) > 512 || json.Unmarshal([]byte(payload), &r) != nil || len(r.RequestID) < 1 || len(r.RequestID) > 80 {
		return "", errors.New("Ungültiger Update-Auftrag.")
	}
	return r.RequestID, nil
}
func (h *updateHost) Handle(operation, payload string) (any, error) {
	if TestBuild == "1" {
		result := updates.Result{Current: Version, Enabled: false, Status: "disabled"}
		switch operation {
		case "updates-status":
			return map[string]any{"current": Version, "enabled": false, "status": "disabled", "testBuild": true}, nil
		case "updates-preferences":
			return result, nil
		case "updates-check":
			id, err := requestID(payload)
			if err != nil {
				return nil, err
			}
			h.emit("aurum-updates-result", map[string]any{"requestId": id, "result": result})
			return true, nil
		default:
			return nil, errors.New("Öffentliche Updates sind in dieser isolierten Testversion deaktiviert.")
		}
	}

	switch operation {
	case "updates-status":
		return h.service.Status(), nil
	case "updates-check":
		var r struct {
			RequestID string `json:"requestId"`
			Manual    bool   `json:"manual"`
		}
		if len(payload) > 512 || json.Unmarshal([]byte(payload), &r) != nil || len(r.RequestID) < 1 || len(r.RequestID) > 80 {
			return nil, errors.New("Ungültige Updateprüfung")
		}
		h.wg.Add(1)
		go func() {
			defer h.wg.Done()
			result := h.service.Check(h.ctx, r.Manual)
			h.emit("aurum-updates-result", map[string]any{"requestId": r.RequestID, "result": result})
		}()
		return true, nil
	case "updates-preferences":
		var r struct {
			Enabled *bool `json:"enabled"`
			Skip    bool  `json:"skip"`
		}
		if len(payload) > 512 {
			return nil, errors.New("Ungültige Update-Einstellung")
		}
		decoder := json.NewDecoder(strings.NewReader(payload))
		decoder.DisallowUnknownFields()
		if decoder.Decode(&r) != nil {
			return nil, errors.New("Ungültige Update-Einstellung")
		}
		return h.service.Preferences(r.Enabled, r.Skip)
	case "updates-download":
		id, e := requestID(payload)
		if e != nil {
			return nil, e
		}
		h.mu.Lock()
		if h.downloading || h.installing {
			h.mu.Unlock()
			return nil, errors.New("Ein Update wird bereits vorbereitet.")
		}
		h.downloading = true
		h.prepared = nil
		ctx, cancel := context.WithCancel(h.ctx)
		h.downloadCancel = cancel
		h.mu.Unlock()
		h.wg.Add(1)
		go func() {
			defer h.wg.Done()
			defer cancel()
			d, e := h.service.Download(ctx, func(p updates.Progress) {
				h.emit("aurum-update-transfer", map[string]any{"requestId": id, "state": "downloading", "received": p.Received, "total": p.Total})
			})
			h.mu.Lock()
			h.downloading = false
			h.downloadCancel = nil
			if e == nil {
				h.prepared = d
			}
			h.mu.Unlock()
			if e != nil {
				state := "error"
				if errors.Is(e, context.Canceled) {
					state = "cancelled"
				}
				h.emit("aurum-update-transfer", map[string]any{"requestId": id, "state": state, "error": e.Error()})
			} else {
				h.emit("aurum-update-transfer", map[string]any{"requestId": id, "state": "ready", "version": d.Version, "received": d.Size, "total": d.Size})
			}
		}()
		return true, nil
	case "updates-cancel":
		h.mu.Lock()
		if h.downloadCancel != nil {
			h.downloadCancel()
		}
		h.mu.Unlock()
		return true, nil
	case "updates-install":
		id, e := requestID(payload)
		if e != nil {
			return nil, e
		}
		h.mu.Lock()
		if h.downloading || h.installing || h.prepared == nil {
			h.mu.Unlock()
			return nil, errors.New("Bitte das Update zuerst vollständig herunterladen.")
		}
		d := *h.prepared
		h.installing = true
		h.mu.Unlock()
		h.wg.Add(1)
		go func() {
			defer h.wg.Done()
			e := startUpdateHelper(h.root, d)
			if e != nil {
				h.mu.Lock()
				h.installing = false
				h.mu.Unlock()
				h.emit("aurum-update-install", map[string]any{"requestId": id, "error": e.Error()})
				return
			}
			h.emit("aurum-update-install", map[string]any{"requestId": id, "started": true})
			h.dispatch(func() {
				if h.ctx.Err() == nil {
					h.restart()
				}
			})
		}()
		return true, nil
	}
	return nil, errors.New("Unbekannte Update-Funktion")
}
