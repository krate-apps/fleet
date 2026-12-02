package clients

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/krate-apps/fleet/internal/gateways"
)

// QueueItem is a normalized row from a download client queue.
type QueueItem struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Status      string  `json:"status"`
	Progress    float64 `json:"progress"`
	Size        int64   `json:"size"`
	Downloaded  int64   `json:"downloaded"`
	Speed       int64   `json:"speed"`
	Eta         int64   `json:"eta"`
	ClientID    string  `json:"clientId,omitempty"`
	ClientKind  string  `json:"clientKind,omitempty"`
}

func httpQueueClient() *http.Client {
	jar, _ := cookiejar.New(nil)
	return &http.Client{Timeout: 12 * time.Second, Jar: jar}
}

// ListQueue lists active downloads for a supported client kind.
func ListQueue(ctx context.Context, kind, url, user, pass string) ([]QueueItem, error) {
	k := gateways.NormalizeKind(kind)
	url = strings.TrimRight(strings.TrimSpace(url), "/")
	if url == "" {
		return nil, fmt.Errorf("url required")
	}
	switch k {
	case gateways.KindNZBGet:
		return listNZBGet(ctx, url, user, pass)
	case gateways.KindSABnzbd:
		return listSABnzbd(ctx, url, user, pass)
	case gateways.KindJDownloader:
		return listJDownloader(ctx, url, user, pass)
	case gateways.KindPyLoad:
		return listPyLoad(ctx, url, user, pass)
	default:
		return nil, fmt.Errorf("unsupported queue kind %s", kind)
	}
}

// ControlQueue applies pause, resume, or remove to queue item ids.
func ControlQueue(ctx context.Context, kind, baseURL, user, pass, action string, ids []string) error {
	if len(ids) == 0 {
		return fmt.Errorf("ids required")
	}
	action = strings.ToLower(strings.TrimSpace(action))
	k := gateways.NormalizeKind(kind)
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	switch k {
	case gateways.KindNZBGet:
		return controlNZBGet(ctx, baseURL, user, pass, action, ids)
	case gateways.KindSABnzbd:
		return controlSABnzbd(ctx, baseURL, user, pass, action, ids)
	case gateways.KindJDownloader:
		return controlJDownloader(ctx, baseURL, user, pass, action, ids)
	case gateways.KindPyLoad:
		return controlPyLoad(ctx, baseURL, user, pass, action, ids)
	default:
		return fmt.Errorf("unsupported queue kind %s", kind)
	}
}

func listNZBGet(ctx context.Context, base, user, pass string) ([]QueueItem, error) {
	raw, err := nzbgetRPC(ctx, base, user, pass, "listgroups", []any{})
	if err != nil {
		return nil, err
	}
	var groups []struct {
		NZBID          int    `json:"NZBID"`
		NZBName        string `json:"NZBName"`
		FileSize       int64  `json:"FileSize"`
		RemainingSize  int64  `json:"RemainingSize"`
		ActiveDownloads int   `json:"ActiveDownloads"`
		Status         string `json:"Status"`
	}
	if err := json.Unmarshal(raw, &groups); err != nil {
		return nil, fmt.Errorf("parse listgroups: %w", err)
	}
	out := make([]QueueItem, 0, len(groups))
	for _, g := range groups {
		done := g.FileSize - g.RemainingSize
		if done < 0 {
			done = 0
		}
		prog := 0.0
		if g.FileSize > 0 {
			prog = float64(done) / float64(g.FileSize) * 100
		}
		out = append(out, QueueItem{
			ID: fmt.Sprint(g.NZBID), Name: g.NZBName, Status: g.Status,
			Progress: prog, Size: g.FileSize, Downloaded: done,
		})
	}
	return out, nil
}

func controlNZBGet(ctx context.Context, base, user, pass, action string, ids []string) error {
	rpcAction, ok := map[string]string{
		"pause": "QueueActionPause", "resume": "QueueActionResume", "remove": "QueueActionDelete",
	}[action]
	if !ok {
		return fmt.Errorf("unsupported action %s", action)
	}
	intIDs := make([]int, 0, len(ids))
	for _, id := range ids {
		n, err := strconv.Atoi(id)
		if err != nil {
			return fmt.Errorf("invalid nzb id %q", id)
		}
		intIDs = append(intIDs, n)
	}
	_, err := nzbgetRPC(ctx, base, user, pass, "editqueue", []any{rpcAction, 0, "", intIDs})
	return err
}

func nzbgetRPC(ctx context.Context, base, user, pass, method string, params []any) (json.RawMessage, error) {
	client := httpQueueClient()
	body, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "method": method, "params": params, "id": 1})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/jsonrpc", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if user != "" || pass != "" {
		req.SetBasicAuth(user, pass)
	}
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	raw, _ := io.ReadAll(io.LimitReader(res.Body, 4<<20))
	_ = res.Body.Close()
	if res.StatusCode >= 400 {
		return nil, fmt.Errorf("HTTP %d", res.StatusCode)
	}
	var parsed struct {
		Result json.RawMessage `json:"result"`
		Error  any             `json:"error"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil, err
	}
	if parsed.Error != nil {
		return nil, fmt.Errorf("rpc error")
	}
	return parsed.Result, nil
}

func listSABnzbd(ctx context.Context, base, user, pass string) ([]QueueItem, error) {
	raw, err := sabAPI(ctx, base, user, pass, "queue", nil)
	if err != nil {
		return nil, err
	}
	var parsed struct {
		Queue struct {
			Slots []struct {
				NZO_ID      string  `json:"nzo_id"`
				Filename    string  `json:"filename"`
				Status      string  `json:"status"`
				Percentage  string  `json:"percentage"`
				Size        string  `json:"size"`
				SizeLeft    string  `json:"sizeleft"`
				TimeLeft    string  `json:"timeleft"`
				KBPerSec    string  `json:"kbpersec"`
				MB          float64 `json:"mb"`
				MBLeft      float64 `json:"mbleft"`
			} `json:"slots"`
		} `json:"queue"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil, err
	}
	out := make([]QueueItem, 0, len(parsed.Queue.Slots))
	for _, s := range parsed.Queue.Slots {
		prog, _ := strconv.ParseFloat(strings.TrimSuffix(s.Percentage, "%"), 64)
		speed, _ := strconv.ParseFloat(s.KBPerSec, 64)
		out = append(out, QueueItem{
			ID: s.NZO_ID, Name: s.Filename, Status: s.Status, Progress: prog,
			Size: int64(s.MB * 1024 * 1024), Downloaded: int64((s.MB - s.MBLeft) * 1024 * 1024),
			Speed: int64(speed * 1024),
		})
	}
	return out, nil
}

func controlSABnzbd(ctx context.Context, base, user, pass, action string, ids []string) error {
	name, ok := map[string]string{"pause": "pause", "resume": "resume", "remove": "delete"}[action]
	if !ok {
		return fmt.Errorf("unsupported action %s", action)
	}
	for _, id := range ids {
		if _, err := sabAPI(ctx, base, user, pass, "queue", map[string]string{"name": name, "value": id}); err != nil {
			return err
		}
	}
	return nil
}

func sabAPI(ctx context.Context, base, user, pass, mode string, extra map[string]string) ([]byte, error) {
	client := httpQueueClient()
	q := url.Values{}
	q.Set("mode", mode)
	q.Set("output", "json")
	q.Set("apikey", pass)
	for k, v := range extra {
		q.Set(k, v)
	}
	u := base + "/api?" + q.Encode()
	if user != "" {
		u += "&ma_username=" + url.QueryEscape(user) + "&ma_password=" + url.QueryEscape(pass)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	body, _ := io.ReadAll(io.LimitReader(res.Body, 4<<20))
	_ = res.Body.Close()
	if res.StatusCode >= 400 {
		return nil, fmt.Errorf("HTTP %d", res.StatusCode)
	}
	return body, nil
}

func listJDownloader(ctx context.Context, base, user, pass string) ([]QueueItem, error) {
	raw, err := jdPost(ctx, base, user, pass, "/downloadsV2/queryPackages", `{"params":[{"bytesTotal":true,"bytesLoaded":true,"packageStats":true,"maxResults":-1,"startAt":0}]}`, nil)
	if err != nil {
		return nil, err
	}
	var parsed struct {
		Data [][]any `json:"data"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil, err
	}
	out := make([]QueueItem, 0)
	for _, row := range parsed.Data {
		if len(row) < 3 {
			continue
		}
		id := fmt.Sprint(row[0])
		name, _ := row[1].(string)
		extra, _ := row[2].(map[string]any)
		item := QueueItem{ID: id, Name: name, Status: "unknown"}
		if extra != nil {
			if v, ok := extra["bytesTotal"].(float64); ok {
				item.Size = int64(v)
			}
			if v, ok := extra["bytesLoaded"].(float64); ok {
				item.Downloaded = int64(v)
			}
			if item.Size > 0 {
				item.Progress = float64(item.Downloaded) / float64(item.Size) * 100
			}
			if v, ok := extra["status"].(string); ok {
				item.Status = v
			}
		}
		out = append(out, item)
	}
	return out, nil
}

func controlJDownloader(ctx context.Context, base, user, pass, action string, ids []string) error {
	var path, template string
	switch action {
	case "pause":
		path, template = "/downloadcontroller/pauseDownloads", `{"params":[%s]}`
	case "resume":
		path, template = "/downloadcontroller/startDownloads", `{"params":[%s]}`
	case "remove":
		path, template = "/downloadcontroller/removeDownloads", `{"params":[{"removePackages":true,"removeLinks":true},"%s"]}`
	default:
		return fmt.Errorf("unsupported action %s", action)
	}
	quoted := make([]string, len(ids))
	for i, id := range ids {
		quoted[i] = strconv.Quote(id)
	}
	body := fmt.Sprintf(template, strings.Join(quoted, ","))
	_, err := jdPost(ctx, base, user, pass, path, body, nil)
	return err
}

func jdPost(ctx context.Context, base, user, pass, path, body string, client *http.Client) ([]byte, error) {
	if client == nil {
		client = httpQueueClient()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+path, strings.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if user != "" || pass != "" {
		req.SetBasicAuth(user, pass)
	}
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	raw, _ := io.ReadAll(io.LimitReader(res.Body, 4<<20))
	_ = res.Body.Close()
	if res.StatusCode >= 400 {
		return nil, fmt.Errorf("HTTP %d", res.StatusCode)
	}
	return raw, nil
}

func listPyLoad(ctx context.Context, base, user, pass string) ([]QueueItem, error) {
	client := httpQueueClient()
	if err := pyloadLogin(ctx, client, base, user, pass); err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/api/status", nil)
	if err != nil {
		return nil, err
	}
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	raw, _ := io.ReadAll(io.LimitReader(res.Body, 4<<20))
	_ = res.Body.Close()
	var parsed struct {
		Queue int `json:"queue"`
		Links []struct {
			ID       int     `json:"id"`
			Name     string  `json:"name"`
			Status   int     `json:"status"`
			Size     int64   `json:"size"`
			Percent  float64 `json:"percent"`
			Speed    int64   `json:"speed"`
			ETA      int     `json:"eta"`
		} `json:"links"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil, err
	}
	out := make([]QueueItem, 0, len(parsed.Links))
	for _, l := range parsed.Links {
		out = append(out, QueueItem{
			ID: strconv.Itoa(l.ID), Name: l.Name, Status: strconv.Itoa(l.Status),
			Progress: l.Percent, Size: l.Size, Speed: l.Speed, Eta: int64(l.ETA),
			Downloaded: int64(float64(l.Size) * l.Percent / 100),
		})
	}
	return out, nil
}

func controlPyLoad(ctx context.Context, base, user, pass, action string, ids []string) error {
	client := httpQueueClient()
	if err := pyloadLogin(ctx, client, base, user, pass); err != nil {
		return err
	}
	var endpoint string
	switch action {
	case "pause":
		endpoint = "/api/pause"
	case "resume":
		endpoint = "/api/unpause"
	case "remove":
		endpoint = "/api/delete"
	default:
		return fmt.Errorf("unsupported action %s", action)
	}
	for _, id := range ids {
		u := base + endpoint + "?id=" + url.QueryEscape(id)
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
		if err != nil {
			return err
		}
		res, err := client.Do(req)
		if err != nil {
			return err
		}
		_ = res.Body.Close()
		if res.StatusCode >= 400 {
			return fmt.Errorf("HTTP %d", res.StatusCode)
		}
	}
	return nil
}

func pyloadLogin(ctx context.Context, client *http.Client, base, user, pass string) error {
	if strings.HasPrefix(pass, "pl_") {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/api/status", nil)
		if err != nil {
			return err
		}
		req.Header.Set("Authorization", pass)
		res, err := client.Do(req)
		if err != nil {
			return err
		}
		_ = res.Body.Close()
		if res.StatusCode < 400 {
			return nil
		}
	}
	form := url.Values{}
	form.Set("username", user)
	form.Set("password", pass)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/api/login", strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := client.Do(req)
	if err != nil {
		return err
	}
	body, _ := io.ReadAll(io.LimitReader(res.Body, 4096))
	_ = res.Body.Close()
	if res.StatusCode >= 400 {
		return fmt.Errorf("login HTTP %d", res.StatusCode)
	}
	trim := strings.ToLower(strings.TrimSpace(string(body)))
	if trim == "false" || strings.Contains(trim, "error") {
		return fmt.Errorf("login failed")
	}
	return nil
}