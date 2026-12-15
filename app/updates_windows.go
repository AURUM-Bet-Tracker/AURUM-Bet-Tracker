//go:build windows

package main

import (
	"aurum.local/desktop/internal/updates"
	"context"
	"encoding/json"
	"errors"
	"os/exec"
	"strings"
	"sync"
)

type updateHost struct {
	service  *updates.Service
	ctx      context.Context
	cancel   context.CancelFunc
	wg       sync.WaitGroup
	dispatch func(func())
	eval     func(string)
}

func newUpdateHost(root string, dispatch func(func()), eval func(string)) *updateHost {
	ctx, cancel := context.WithCancel(context.Background())
	return &updateHost{service: updates.New(root, Version), ctx: ctx, cancel: cancel, dispatch: dispatch, eval: eval}
}
func (h *updateHost) Close() { h.cancel(); h.wg.Wait() }
func (h *updateHost) Handle(operation, payload string) (any, error) {
	switch operation {
	case "updates-status":
		return h.service.Status(), nil
	case "updates-check":
		var req struct {
			RequestID string `json:"requestId"`
			Manual    bool   `json:"manual"`
		}
		if len(payload) > 512 || json.Unmarshal([]byte(payload), &req) != nil || len(req.RequestID) < 1 || len(req.RequestID) > 80 {
			return nil, errors.New("Ungültige Updateprüfung")
		}
		h.wg.Add(1)
		go func() {
			defer h.wg.Done()
			result := h.service.Check(h.ctx, req.Manual)
			if h.ctx.Err() != nil {
				return
			}
			data, _ := json.Marshal(struct {
				RequestID string         `json:"requestId"`
				Result    updates.Result `json:"result"`
			}{req.RequestID, result})
			h.dispatch(func() {
				if h.ctx.Err() == nil {
					h.eval("window.dispatchEvent(new CustomEvent('aurum-updates-result',{detail:" + string(data) + "}));")
				}
			})
		}()
		return true, nil
	case "updates-preferences":
		var req struct {
			Enabled *bool `json:"enabled"`
			Skip    bool  `json:"skip"`
		}
		if len(payload) > 512 {
			return nil, errors.New("Ungültige Update-Einstellung")
		}
		decoder := json.NewDecoder(strings.NewReader(payload))
		decoder.DisallowUnknownFields()
		if decoder.Decode(&req) != nil {
			return nil, errors.New("Ungültige Update-Einstellung")
		}
		return h.service.Preferences(req.Enabled, req.Skip)
	case "updates-download":
		// The trusted service supplies an exact, validated official asset URL.
		uri, err := h.service.DownloadURL()
		if err != nil {
			return nil, err
		}
		return true, exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", uri).Start()
	}
	return nil, errors.New("Unbekannte Update-Funktion")
}
