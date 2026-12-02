package api

import (
	"encoding/json"
	"net/http"
	"strings"
	"sync"

	"github.com/krate-apps/fleet/internal/clients"
	"github.com/krate-apps/fleet/internal/gateways"
)

type downloadQueueControlRequest struct {
	ClientID string   `json:"clientId"`
	Action   string   `json:"action"`
	IDs      []string `json:"ids"`
}

func (s *Server) handleListDownloadQueues(w http.ResponseWriter, r *http.Request) {
	if s.store == nil {
		writeJSON(w, http.StatusOK, map[string]any{"items": []any{}})
		return
	}
	family := strings.TrimSpace(r.URL.Query().Get("family"))
	f, ok := gateways.FamilyFromQuery(family)
	if !ok {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "family must be nzb or hoster"})
		return
	}
	list, err := s.store.ListGatewayClientsWithSecrets()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	type result struct {
		items []clients.QueueItem
		err   error
	}
	ch := make(chan result, len(list))
	var wg sync.WaitGroup
	for _, c := range list {
		if !c.Enabled || gateways.FamilyOf(c.Kind) != f {
			continue
		}
		c := c
		wg.Add(1)
		go func() {
			defer wg.Done()
			rows, err := clients.ListQueue(r.Context(), string(c.Kind), c.URL, c.Username, c.Password)
			if err != nil {
				ch <- result{err: err}
				return
			}
			for i := range rows {
				rows[i].ClientID = c.ID
				rows[i].ClientKind = string(c.Kind)
			}
			ch <- result{items: rows}
		}()
	}
	go func() {
		wg.Wait()
		close(ch)
	}()
	out := make([]clients.QueueItem, 0)
	var problems []string
	for res := range ch {
		if res.err != nil {
			problems = append(problems, res.err.Error())
			continue
		}
		out = append(out, res.items...)
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out, "problems": problems})
}

func (s *Server) handleControlDownloadQueue(w http.ResponseWriter, r *http.Request) {
	if s.store == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "storage unavailable"})
		return
	}
	var req downloadQueueControlRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
		return
	}
	id := strings.TrimSpace(req.ClientID)
	if id == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "clientId required"})
		return
	}
	c, err := s.store.GetGatewayClient(id)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
		return
	}
	if !c.Enabled {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "client disabled"})
		return
	}
	if err := clients.ControlQueue(r.Context(), string(c.Kind), c.URL, c.Username, c.Password, req.Action, req.IDs); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}