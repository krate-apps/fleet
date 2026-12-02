package main

import (
	"bufio"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type request struct {
	JSONRPC string          `json:"jsonrpc"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
	ID      any             `json:"id"`
}

type settings struct {
	Enabled          bool              `json:"enabled"`
	WebhookToken     string            `json:"webhookToken"`
	Announce         []string          `json:"announce"`
	AnnounceText     string            `json:"announceText,omitempty"`
	PieceLength      int               `json:"pieceLength"`
	Private          bool              `json:"private"`
	CategoryMaps     map[string]string `json:"categoryMaps"`
	CategoryMapsText string            `json:"categoryMapsText,omitempty"`
	Label            string            `json:"label"`
	GatewayID        string            `json:"gatewayId"`
	StartOnAdd       bool              `json:"startOnAdd"`
	DryRun           bool              `json:"dryRun"`
}

type journalEntry struct {
	Time    string `json:"time"`
	Source  string `json:"source"`
	Title   string `json:"title"`
	Outcome string `json:"outcome"` // ok | reject | error | queued | dry-run
	Reason  string `json:"reason,omitempty"`
	JobID   string `json:"jobId,omitempty"`
}

type hostReply struct {
	result json.RawMessage
	err    string
}

var (
	mu       sync.Mutex
	nextHost = int64(1)
	pending  = map[int64]chan hostReply{}
	outMu    sync.Mutex
)

const journalLimit = 100
const mktorrentPollInterval = 2 * time.Second
const mktorrentPollTimeout = 14 * time.Minute

func main() {
	in := bufio.NewScanner(os.Stdin)
	in.Buffer(make([]byte, 0, 64*1024), 8<<20)
	for in.Scan() {
		line := append([]byte(nil), in.Bytes()...)
		if len(line) == 0 {
			continue
		}
		var probe map[string]json.RawMessage
		if err := json.Unmarshal(line, &probe); err != nil {
			continue
		}
		if _, hasMethod := probe["method"]; !hasMethod {
			var resp struct {
				ID     any             `json:"id"`
				Result json.RawMessage `json:"result"`
				Error  *struct {
					Message string `json:"message"`
				} `json:"error"`
			}
			if err := json.Unmarshal(line, &resp); err != nil {
				continue
			}
			idNum, ok := asInt64(resp.ID)
			if !ok {
				continue
			}
			mu.Lock()
			ch := pending[idNum]
			delete(pending, idNum)
			mu.Unlock()
			if ch == nil {
				continue
			}
			msg := ""
			if resp.Error != nil {
				msg = resp.Error.Message
			}
			ch <- hostReply{result: resp.Result, err: msg}
			continue
		}
		var req request
		if err := json.Unmarshal(line, &req); err != nil {
			continue
		}
		go handleRequest(req)
	}
}

func handleRequest(req request) {
	switch req.Method {
	case "fleet.handshake", "fleet.ping", "ext.activate", "ext.deactivate", "ext.health", "ext.upgrade":
		reply(req.ID, map[string]any{"ok": true})
	case "fleet.shutdown":
		reply(req.ID, map[string]any{"ok": true})
		os.Exit(0)
	case "ext.ddl2torrent.getSettings":
		st, err := loadSettings()
		if err != nil {
			replyErr(req.ID, err.Error())
			return
		}
		reply(req.ID, publicSettings(st))
	case "ext.ddl2torrent.saveSettings":
		handleSave(req.ID, req.Params)
	case "ext.ddl2torrent.rotateToken":
		st, err := loadSettings()
		if err != nil {
			replyErr(req.ID, err.Error())
			return
		}
		st.WebhookToken = newToken()
		if err := saveSettings(&st); err != nil {
			replyErr(req.ID, err.Error())
			return
		}
		reply(req.ID, publicSettings(st))
	case "ext.ddl2torrent.listJournal":
		list, err := loadJournal()
		if err != nil {
			replyErr(req.ID, err.Error())
			return
		}
		reply(req.ID, map[string]any{"entries": list})
	case "ext.ddl2torrent.clearJournal":
		if err := saveJournal(nil); err != nil {
			replyErr(req.ID, err.Error())
			return
		}
		reply(req.ID, map[string]any{"ok": true})
	case "ext.ddl2torrent.ingest":
		res, err := handleIngest(req.Params)
		if err != nil {
			replyErr(req.ID, err.Error())
			return
		}
		reply(req.ID, res)
	default:
		replyErr(req.ID, fmt.Sprintf("method not found: %s", req.Method))
	}
}

func handleSave(id any, params json.RawMessage) {
	var p struct {
		Enabled          bool   `json:"enabled"`
		WebhookToken     string `json:"webhookToken"`
		AnnounceText     string `json:"announceText"`
		PieceLength      int    `json:"pieceLength"`
		Private          bool   `json:"private"`
		CategoryMapsText string `json:"categoryMapsText"`
		Label            string `json:"label"`
		GatewayID        string `json:"gatewayId"`
		StartOnAdd       bool   `json:"startOnAdd"`
		DryRun           bool   `json:"dryRun"`
	}
	if err := json.Unmarshal(params, &p); err != nil {
		replyErr(id, "invalid settings")
		return
	}
	st, _ := loadSettings()
	st.Enabled = p.Enabled
	st.PieceLength = p.PieceLength
	st.Private = p.Private
	st.Label = strings.TrimSpace(p.Label)
	st.GatewayID = strings.TrimSpace(p.GatewayID)
	st.StartOnAdd = p.StartOnAdd
	st.DryRun = p.DryRun
	st.Announce = parseAnnounceList(p.AnnounceText)
	st.CategoryMaps = parseCategoryMaps(p.CategoryMapsText)
	tok := strings.TrimSpace(p.WebhookToken)
	if tok == "" {
		tok = strings.TrimSpace(st.WebhookToken)
	}
	if tok == "" {
		tok = newToken()
	}
	st.WebhookToken = tok
	if err := saveSettings(&st); err != nil {
		replyErr(id, err.Error())
		return
	}
	reply(id, publicSettings(st))
}

func handleIngest(params json.RawMessage) (map[string]any, error) {
	var p struct {
		Body   string `json:"body"`
		Source string `json:"source"`
	}
	if err := json.Unmarshal(params, &p); err != nil {
		return map[string]any{"ok": false, "status": 400, "reason": "invalid params"}, nil
	}
	st, err := loadSettings()
	if err != nil {
		return nil, err
	}
	if !st.Enabled {
		_ = appendJournal(journalEntry{
			Time: time.Now().UTC().Format(time.RFC3339), Source: "ddl", Outcome: "reject", Reason: "ddl2torrent disabled",
		})
		return map[string]any{"ok": false, "status": 400, "reason": "ddl2torrent disabled"}, nil
	}

	info, err := parseDDLPayload(p.Body)
	if err != nil {
		_ = appendJournal(journalEntry{
			Time: time.Now().UTC().Format(time.RFC3339), Source: "ddl", Outcome: "reject", Reason: err.Error(),
		})
		return map[string]any{"ok": false, "status": 400, "reason": err.Error()}, nil
	}
	if ua := strings.TrimSpace(p.Source); ua != "" && (info.Source == "" || info.Source == "ddl") {
		info.Source = truncate(ua, 64)
	}

	roots, rerr := loadRoots()
	if rerr != nil {
		_ = appendJournal(journalEntry{
			Time: time.Now().UTC().Format(time.RFC3339), Source: info.Source, Title: info.Name,
			Outcome: "error", Reason: rerr.Error(),
		})
		return map[string]any{"ok": false, "status": 400, "reason": rerr.Error()}, nil
	}
	if !pathUnderRoots(info.Path, roots) {
		_ = appendJournal(journalEntry{
			Time: time.Now().UTC().Format(time.RFC3339), Source: info.Source, Title: info.Name,
			Outcome: "reject", Reason: "path outside download_roots",
		})
		return map[string]any{"ok": false, "status": 400, "reason": "path outside download_roots"}, nil
	}

	label := mapLabel(st.CategoryMaps, info.Category, st.Label)

	if st.DryRun {
		_ = appendJournal(journalEntry{
			Time: time.Now().UTC().Format(time.RFC3339), Source: info.Source, Title: info.Name,
			Outcome: "dry-run", Reason: labelReason(label, st.GatewayID, info.Path),
		})
		return map[string]any{"ok": true, "dryRun": true, "title": info.Name, "label": label, "path": info.Path}, nil
	}

	if len(st.Announce) == 0 {
		_ = appendJournal(journalEntry{
			Time: time.Now().UTC().Format(time.RFC3339), Source: info.Source, Title: info.Name,
			Outcome: "reject", Reason: "announce URLs required",
		})
		return map[string]any{"ok": false, "status": 400, "reason": "announce URLs required"}, nil
	}

	raw, err := hostCall("fleet.tools.mktorrent", map[string]any{
		"paths":       []string{info.Path},
		"announce":    st.Announce,
		"pieceLength": st.PieceLength,
		"private":     st.Private,
		"name":        info.Name,
		"comment":     "fleet-ddl2torrent:" + info.Source,
		"outputName":  sanitizeOutputName(info.Name) + ".torrent",
	})
	if err != nil {
		_ = appendJournal(journalEntry{
			Time: time.Now().UTC().Format(time.RFC3339), Source: info.Source, Title: info.Name,
			Outcome: "error", Reason: err.Error(),
		})
		return map[string]any{"ok": false, "status": 400, "reason": err.Error()}, nil
	}
	var startRes struct {
		JobID string `json:"jobId"`
	}
	_ = json.Unmarshal(raw, &startRes)
	if strings.TrimSpace(startRes.JobID) == "" {
		_ = appendJournal(journalEntry{
			Time: time.Now().UTC().Format(time.RFC3339), Source: info.Source, Title: info.Name,
			Outcome: "error", Reason: "mktorrent job id missing",
		})
		return map[string]any{"ok": false, "status": 400, "reason": "mktorrent job id missing"}, nil
	}

	_ = appendJournal(journalEntry{
		Time: time.Now().UTC().Format(time.RFC3339), Source: info.Source, Title: info.Name,
		Outcome: "queued", Reason: "mktorrent " + startRes.JobID, JobID: startRes.JobID,
	})

	go finishAfterMktorrent(st, info, label, startRes.JobID)

	return map[string]any{
		"ok":     true,
		"queued": true,
		"jobId":  startRes.JobID,
		"title":  info.Name,
		"label":  label,
		"path":   info.Path,
	}, nil
}

func finishAfterMktorrent(st settings, info completeInfo, label, jobID string) {
	torrentB64, err := waitMktorrent(jobID)
	if err != nil {
		_ = appendJournal(journalEntry{
			Time: time.Now().UTC().Format(time.RFC3339), Source: info.Source, Title: info.Name,
			Outcome: "error", Reason: err.Error(), JobID: jobID,
		})
		return
	}
	filename := sanitizeOutputName(info.Name) + ".torrent"
	raw, err := hostCall("fleet.intake.add", map[string]any{
		"torrentBase64": torrentB64,
		"filename":      filename,
		"start":         st.StartOnAdd,
		"gatewayId":     st.GatewayID,
	})
	if err != nil {
		_ = appendJournal(journalEntry{
			Time: time.Now().UTC().Format(time.RFC3339), Source: info.Source, Title: info.Name,
			Outcome: "error", Reason: err.Error(), JobID: jobID,
		})
		return
	}
	var addRes struct {
		GatewayID string `json:"gatewayId"`
	}
	_ = json.Unmarshal(raw, &addRes)
	if label != "" {
		go applyLabelBestEffort(info.Name, label)
	}
	_ = appendJournal(journalEntry{
		Time: time.Now().UTC().Format(time.RFC3339), Source: info.Source, Title: info.Name,
		Outcome: "ok", Reason: labelReason(label, addRes.GatewayID, info.Path), JobID: jobID,
	})
}

func waitMktorrent(jobID string) (string, error) {
	deadline := time.Now().Add(mktorrentPollTimeout)
	for {
		raw, err := hostCall("fleet.jobs.get", map[string]any{"id": jobID})
		if err != nil {
			return "", err
		}
		var job struct {
			Status string          `json:"status"`
			Error  string          `json:"error"`
			Result json.RawMessage `json:"result"`
		}
		if err := json.Unmarshal(raw, &job); err != nil {
			return "", err
		}
		switch job.Status {
		case "succeeded":
			var res struct {
				TorrentBase64 string `json:"torrentBase64"`
			}
			_ = json.Unmarshal(job.Result, &res)
			if strings.TrimSpace(res.TorrentBase64) == "" {
				return "", fmt.Errorf("mktorrent succeeded without torrentBase64")
			}
			return res.TorrentBase64, nil
		case "failed":
			msg := strings.TrimSpace(job.Error)
			if msg == "" {
				msg = "mktorrent failed"
			}
			return "", fmt.Errorf("%s", msg)
		case "cancelled":
			return "", fmt.Errorf("mktorrent cancelled")
		}
		if time.Now().After(deadline) {
			return "", fmt.Errorf("mktorrent timeout")
		}
		time.Sleep(mktorrentPollInterval)
	}
}

func loadRoots() ([]string, error) {
	raw, err := hostCall("fleet.files.roots", map[string]any{})
	if err != nil {
		return nil, err
	}
	var out struct {
		Roots []string `json:"roots"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return out.Roots, nil
}

func applyLabelBestEffort(title, label string) {
	time.Sleep(2 * time.Second)
	raw, err := hostCall("fleet.torrents.list", map[string]any{})
	if err != nil {
		return
	}
	var payload struct {
		Torrents []struct {
			Hash string `json:"hash"`
			Name string `json:"name"`
		} `json:"torrents"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return
	}
	want := strings.ToLower(strings.TrimSpace(title))
	for _, t := range payload.Torrents {
		name := strings.ToLower(strings.TrimSpace(t.Name))
		if name == "" {
			continue
		}
		if name == want || strings.Contains(name, want) || strings.Contains(want, name) {
			_, _ = hostCall("fleet.torrents.setLabel", map[string]any{"hash": t.Hash, "label": label})
			return
		}
	}
}

func labelReason(label, gatewayID, path string) string {
	parts := []string{}
	if gatewayID != "" {
		parts = append(parts, "gateway="+gatewayID)
	}
	if label != "" {
		parts = append(parts, "label="+label)
	}
	if path != "" {
		parts = append(parts, "path="+path)
	}
	return strings.Join(parts, " ")
}

func sanitizeOutputName(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return "release"
	}
	name = filepath.Base(name)
	replacer := strings.NewReplacer("/", "_", "\\", "_", "\x00", "_")
	name = replacer.Replace(name)
	name = strings.TrimSuffix(name, ".torrent")
	if name == "" || name == "." || name == ".." {
		return "release"
	}
	return name
}

func defaultSettings() settings {
	return settings{
		Enabled:    false,
		Private:    true,
		StartOnAdd: true,
		Announce:   []string{},
		CategoryMaps: map[string]string{},
	}
}

func publicSettings(st settings) map[string]any {
	maps := st.CategoryMaps
	if maps == nil {
		maps = map[string]string{}
	}
	ann := st.Announce
	if ann == nil {
		ann = []string{}
	}
	return map[string]any{
		"enabled":          st.Enabled,
		"webhookToken":     st.WebhookToken,
		"announce":         ann,
		"announceText":     announceText(ann),
		"pieceLength":      st.PieceLength,
		"private":          st.Private,
		"categoryMaps":     maps,
		"categoryMapsText": categoryMapsText(maps),
		"label":            st.Label,
		"gatewayId":        st.GatewayID,
		"startOnAdd":       st.StartOnAdd,
		"dryRun":           st.DryRun,
		"hookPath":         "/api/v1/hooks/org.fleet.ddl2torrent",
		"hookAuthHint":     "Send Authorization: Bearer <webhookToken> or X-Api-Key: <webhookToken>",
	}
}

func loadSettings() (settings, error) {
	raw, err := hostCall("fleet.storage.get", map[string]any{"key": "settings"})
	if err != nil {
		return settings{}, err
	}
	if string(raw) == "null" || len(raw) == 0 {
		return defaultSettings(), nil
	}
	var st settings
	if err := json.Unmarshal(raw, &st); err != nil {
		return defaultSettings(), nil
	}
	if st.CategoryMaps == nil {
		st.CategoryMaps = map[string]string{}
	}
	if len(st.CategoryMaps) == 0 && strings.TrimSpace(st.CategoryMapsText) != "" {
		st.CategoryMaps = parseCategoryMaps(st.CategoryMapsText)
	}
	if st.Announce == nil {
		st.Announce = []string{}
	}
	if len(st.Announce) == 0 && strings.TrimSpace(st.AnnounceText) != "" {
		st.Announce = parseAnnounceList(st.AnnounceText)
	}
	return st, nil
}

func saveSettings(st *settings) error {
	if st.CategoryMaps == nil {
		st.CategoryMaps = map[string]string{}
	}
	if st.Announce == nil {
		st.Announce = []string{}
	}
	st.CategoryMapsText = ""
	st.AnnounceText = ""
	_, err := hostCall("fleet.storage.put", map[string]any{"key": "settings", "value": st})
	return err
}

func loadJournal() ([]journalEntry, error) {
	raw, err := hostCall("fleet.storage.get", map[string]any{"key": "journal"})
	if err != nil {
		return nil, err
	}
	if string(raw) == "null" || len(raw) == 0 {
		return []journalEntry{}, nil
	}
	var list []journalEntry
	if err := json.Unmarshal(raw, &list); err != nil {
		return []journalEntry{}, nil
	}
	return list, nil
}

func saveJournal(list []journalEntry) error {
	if list == nil {
		list = []journalEntry{}
	}
	_, err := hostCall("fleet.storage.put", map[string]any{"key": "journal", "value": list})
	return err
}

func appendJournal(e journalEntry) error {
	list, err := loadJournal()
	if err != nil {
		return err
	}
	list = append([]journalEntry{e}, list...)
	if len(list) > journalLimit {
		list = list[:journalLimit]
	}
	return saveJournal(list)
}

func newToken() string {
	b := make([]byte, 24)
	if _, err := rand.Read(b); err != nil {
		return hex.EncodeToString([]byte(fmt.Sprintf("%d", time.Now().UnixNano())))
	}
	return hex.EncodeToString(b)
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}

func hostCall(method string, params any) (json.RawMessage, error) {
	ch := make(chan hostReply, 1)
	mu.Lock()
	id := nextHost
	nextHost++
	pending[id] = ch
	mu.Unlock()
	b, err := json.Marshal(map[string]any{"jsonrpc": "2.0", "method": method, "params": params, "id": id})
	if err != nil {
		mu.Lock()
		delete(pending, id)
		mu.Unlock()
		return nil, err
	}
	outMu.Lock()
	fmt.Fprintf(os.Stdout, "%s\n", b)
	outMu.Unlock()
	select {
	case reply := <-ch:
		if reply.err != "" {
			return nil, fmt.Errorf("%s", reply.err)
		}
		if len(reply.result) == 0 {
			return json.RawMessage("null"), nil
		}
		return reply.result, nil
	case <-time.After(60 * time.Second):
		mu.Lock()
		delete(pending, id)
		mu.Unlock()
		return nil, fmt.Errorf("host call timeout")
	}
}

func reply(id any, result any) {
	b, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "result": result, "id": id})
	outMu.Lock()
	fmt.Fprintf(os.Stdout, "%s\n", b)
	outMu.Unlock()
}

func replyErr(id any, msg string) {
	b, _ := json.Marshal(map[string]any{
		"jsonrpc": "2.0",
		"error":   map[string]any{"code": -32000, "message": msg},
		"id":      id,
	})
	outMu.Lock()
	fmt.Fprintf(os.Stdout, "%s\n", b)
	outMu.Unlock()
}

func asInt64(v any) (int64, bool) {
	switch n := v.(type) {
	case float64:
		return int64(n), true
	case int64:
		return n, true
	case int:
		return int64(n), true
	case json.Number:
		i, err := n.Int64()
		return i, err == nil
	default:
		return 0, false
	}
}
