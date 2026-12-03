package gateways

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	delugeclient "github.com/gdm85/go-libdeluge"
)

// delugeCaller talks to Deluge either via WebUI JSON (/json) or native daemon RPC (deluge://).
type delugeCaller struct {
	client       *http.Client
	endpoint     string
	cookieHeader string
	daemon       delugeclient.DelugeClient
	daemonHost   string
	daemonPort   uint
	timeout      time.Duration
}

func isDelugeDaemonURL(raw string) bool {
	u := strings.TrimSpace(raw)
	if u == "" {
		return false
	}
	lower := strings.ToLower(u)
	if strings.HasPrefix(lower, "deluge://") {
		return true
	}
	if strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://") {
		return false
	}
	host, port, err := net.SplitHostPort(u)
	return err == nil && host != "" && port != ""
}

func parseDelugeDaemonEndpoint(raw string) (host string, port uint, err error) {
	u := strings.TrimSpace(raw)
	if strings.HasPrefix(strings.ToLower(u), "deluge://") {
		parsed, perr := url.Parse(u)
		if perr != nil {
			return "", 0, perr
		}
		host = parsed.Hostname()
		if host == "" {
			host = "127.0.0.1"
		}
		if parsed.Port() == "" {
			return host, 58846, nil
		}
		p, perr := strconv.Atoi(parsed.Port())
		if perr != nil || p <= 0 {
			return "", 0, fmt.Errorf("invalid deluge port")
		}
		return host, uint(p), nil
	}
	h, p, err := net.SplitHostPort(u)
	if err != nil {
		return "", 0, err
	}
	pi, err := strconv.Atoi(p)
	if err != nil || pi <= 0 {
		return "", 0, fmt.Errorf("invalid deluge port")
	}
	return h, uint(pi), nil
}

func newDelugeCaller(baseURL string, timeout time.Duration) *delugeCaller {
	if timeout <= 0 {
		timeout = 20 * time.Second
	}
	d := &delugeCaller{timeout: timeout}
	if isDelugeDaemonURL(baseURL) {
		host, port, err := parseDelugeDaemonEndpoint(baseURL)
		if err == nil {
			d.daemonHost = host
			d.daemonPort = port
			return d
		}
	}
	d.client = &http.Client{Timeout: timeout}
	d.endpoint = strings.TrimRight(baseURL, "/") + "/json"
	return d
}

func (d *delugeCaller) call(ctx context.Context, method string, params []any, id int) (json.RawMessage, error) {
	if d.daemonHost != "" {
		return d.callDaemon(ctx, method, params)
	}
	reqBody, _ := json.Marshal(map[string]any{
		"method": method,
		"params": params,
		"id":     id,
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, d.endpoint, bytes.NewReader(reqBody))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if d.cookieHeader != "" {
		req.Header.Set("Cookie", d.cookieHeader)
	}
	res, err := d.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(res.Body, 8<<20))
	if res.StatusCode >= 400 {
		return nil, fmt.Errorf("HTTP %d", res.StatusCode)
	}
	var envelope struct {
		Result json.RawMessage `json:"result"`
		Error  *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		return nil, fmt.Errorf("invalid JSON response")
	}
	if envelope.Error != nil && envelope.Error.Message != "" {
		return nil, fmt.Errorf("%s", envelope.Error.Message)
	}
	if cookies := res.Cookies(); len(cookies) > 0 {
		if joined := joinCookies(cookies); joined != "" {
			d.cookieHeader = joined
		}
	}
	return envelope.Result, nil
}

func (d *delugeCaller) login(ctx context.Context, password string) error {
	if d.daemonHost != "" {
		_ = ctx
		login := "localclient"
		// When Fleet stores username=localclient, password is the auth secret.
		// delugePassword(username, password) already prefers password.
		pass := password
		if d.daemon != nil {
			_ = d.daemon.Close()
			d.daemon = nil
		}
		d.daemon = delugeclient.NewV2(delugeclient.Settings{
			Hostname:         d.daemonHost,
			Port:             d.daemonPort,
			Login:            login,
			Password:         pass,
			ReadWriteTimeout: d.timeout,
		})
		return d.daemon.Connect()
	}
	result, err := d.call(ctx, "auth.login", []any{password}, 1)
	if err != nil {
		return err
	}
	if string(result) == "false" {
		return fmt.Errorf("login failed")
	}
	return nil
}

func (d *delugeCaller) daemonVersion(ctx context.Context) (string, error) {
	if d.daemonHost != "" {
		_ = ctx
		if d.daemon == nil {
			return "", fmt.Errorf("deluge daemon not connected")
		}
		return d.daemon.DaemonVersion()
	}
	info, err := d.call(ctx, "daemon.get_version", []any{}, 10)
	if err != nil {
		info, err = d.call(ctx, "daemon.info", []any{}, 11)
	}
	if err != nil {
		return "", err
	}
	return strings.Trim(string(info), `"`), nil
}

func (d *delugeCaller) connected(ctx context.Context) (bool, error) {
	if d.daemonHost != "" {
		return d.daemon != nil, nil
	}
	raw, err := d.call(ctx, "web.connected", []any{}, 6)
	if err != nil {
		return false, err
	}
	return string(raw) == "true", nil
}

func (d *delugeCaller) ensureDaemon(ctx context.Context) (string, error) {
	if d.daemonHost != "" {
		return d.daemonVersion(ctx)
	}
	if ver, err := d.daemonVersion(ctx); err == nil && ver != "" {
		return ver, nil
	}

	if ok, err := d.connected(ctx); err == nil && ok {
		if ver, verr := d.daemonVersion(ctx); verr == nil && ver != "" {
			return ver, nil
		}
	}

	hostsRaw, err := d.call(ctx, "web.get_hosts", []any{}, 3)
	if err != nil {
		return "", fmt.Errorf("web UI reachable; cannot list daemons: %w", err)
	}
	var hosts [][]any
	if err := json.Unmarshal(hostsRaw, &hosts); err != nil || len(hosts) == 0 {
		return "", fmt.Errorf("web UI reachable; no daemon hosts configured")
	}

	var last error
	for i, host := range hosts {
		id, ok := host[0].(string)
		if !ok || id == "" {
			continue
		}
		label := id
		if len(host) >= 3 {
			label = fmt.Sprintf("%v:%v", host[1], host[2])
		}
		connectCtx, cancel := context.WithTimeout(ctx, 12*time.Second)
		_, cerr := d.call(connectCtx, "web.connect", []any{id}, 100+i)
		cancel()
		if cerr != nil {
			last = fmt.Errorf("connect %s: %w", label, classifyDelugeTimeout(cerr))
			continue
		}
		ver, verr := d.daemonVersion(ctx)
		if verr != nil {
			last = fmt.Errorf("connected to %s but daemon RPC failed: %w", label, classifyDelugeTimeout(verr))
			continue
		}
		if ver != "" {
			return ver, nil
		}
	}
	if last != nil {
		return "", fmt.Errorf("web UI reachable; daemon not connected (%v)", last)
	}
	return "", fmt.Errorf("web UI reachable; daemon not connected")
}

func classifyDelugeTimeout(err error) error {
	if err == nil {
		return nil
	}
	msg := err.Error()
	if strings.Contains(msg, "context deadline exceeded") ||
		strings.Contains(msg, "Client.Timeout") ||
		strings.Contains(msg, "timeout") {
		return fmt.Errorf("timed out — Deluge web may be wedged; restart deluge-web / deluge@user")
	}
	return err
}

func delugePassword(username, password string) string {
	if password != "" {
		return password
	}
	return username
}

func (d *delugeCaller) callDaemon(ctx context.Context, method string, params []any) (json.RawMessage, error) {
	_ = ctx
	if d.daemon == nil {
		return nil, fmt.Errorf("deluge daemon not connected")
	}
	switch method {
	case "core.get_torrents_status":
		status, err := d.daemon.TorrentsStatus(delugeclient.StateUnspecified, nil)
		if err != nil {
			return nil, err
		}
		out := map[string]map[string]any{}
		for hash, st := range status {
			if st == nil {
				continue
			}
			out[hash] = map[string]any{
				"name":                  st.Name,
				"total_size":            st.TotalSize,
				"progress":              st.Progress,
				"download_payload_rate": st.DownloadPayloadRate,
				"upload_payload_rate":   st.UploadPayloadRate,
				"total_done":            st.TotalDone,
				"total_uploaded":        int64(0),
				"ratio":                 st.Ratio,
				"state":                 st.State,
				"save_path":             st.DownloadLocation,
				"label":                 "",
				"num_seeds":             st.NumSeeds,
				"num_peers":             st.NumPeers,
				"eta":                   int64(st.ETA),
				"is_seed":               st.IsSeed,
				"paused":                strings.EqualFold(st.State, "Paused"),
			}
		}
		return json.Marshal(out)
	case "core.get_torrent_status":
		hash, _ := params[0].(string)
		st, err := d.daemon.TorrentStatus(hash)
		if err != nil {
			return nil, err
		}
		m := map[string]any{}
		if st != nil {
			m = map[string]any{
				"name":                  st.Name,
				"total_size":            st.TotalSize,
				"progress":              st.Progress,
				"download_payload_rate": st.DownloadPayloadRate,
				"upload_payload_rate":   st.UploadPayloadRate,
				"total_done":            st.TotalDone,
				"ratio":                 st.Ratio,
				"state":                 st.State,
				"save_path":             st.DownloadLocation,
				"num_seeds":             st.NumSeeds,
				"num_peers":             st.NumPeers,
				"eta":                   int64(st.ETA),
				"is_seed":               st.IsSeed,
				"files":                 st.Files,
				"trackers":              []any{},
			}
		}
		return json.Marshal(m)
	case "core.add_torrent_file":
		name, _ := params[0].(string)
		meta, _ := params[1].(string)
		opts := delugeOptionsFromMap(params, 2)
		_, err := d.daemon.AddTorrentFile(name, meta, opts)
		return marshalTrue(err)
	case "core.add_torrent_magnet":
		magnet, _ := params[0].(string)
		opts := delugeOptionsFromMap(params, 1)
		_, err := d.daemon.AddTorrentMagnet(magnet, opts)
		return marshalTrue(err)
	case "core.resume_torrent":
		ids := stringSliceParam(params, 0)
		return marshalTrue(d.daemon.ResumeTorrents(ids...))
	case "core.pause_torrent":
		ids := stringSliceParam(params, 0)
		return marshalTrue(d.daemon.PauseTorrents(ids...))
	case "core.remove_torrent":
		hash, _ := params[0].(string)
		rm := false
		if len(params) > 1 {
			if b, ok := params[1].(bool); ok {
				rm = b
			}
		}
		_, err := d.daemon.RemoveTorrent(hash, rm)
		return marshalTrue(err)
	case "core.force_reannounce":
		ids := stringSliceParam(params, 0)
		return marshalTrue(d.daemon.ForceReannounce(ids))
	case "core.force_recheck":
		return nil, fmt.Errorf("force recheck not available via daemon client")
	case "core.set_torrent_options":
		hash, _ := params[0].(string)
		opts := delugeOptionsFromMap(params, 1)
		return marshalTrue(d.daemon.SetTorrentOptions(hash, opts))
	case "label.add":
		lp, err := delugeLabelPlugin(d.daemon)
		if err != nil {
			return nil, err
		}
		name, _ := params[0].(string)
		return marshalTrue(lp.AddLabel(name))
	case "label.set_torrent":
		lp, err := delugeLabelPlugin(d.daemon)
		if err != nil {
			return nil, err
		}
		hash, _ := params[0].(string)
		label, _ := params[1].(string)
		return marshalTrue(lp.SetTorrentLabel(hash, label))
	case "auth.login", "web.connected", "web.get_hosts", "web.connect", "daemon.get_version", "daemon.info":
		return marshalTrue(nil)
	default:
		return nil, fmt.Errorf("unsupported deluge daemon method %s", method)
	}
}

func marshalTrue(err error) (json.RawMessage, error) {
	if err != nil {
		return nil, err
	}
	return json.Marshal(true)
}

func delugeLabelPlugin(client delugeclient.DelugeClient) (*delugeclient.LabelPlugin, error) {
	switch c := client.(type) {
	case *delugeclient.ClientV2:
		lp, err := c.LabelPlugin()
		if err != nil {
			return nil, err
		}
		if lp == nil {
			return nil, fmt.Errorf("label plugin not enabled")
		}
		return lp, nil
	case *delugeclient.Client:
		lp, err := c.LabelPlugin()
		if err != nil {
			return nil, err
		}
		if lp == nil {
			return nil, fmt.Errorf("label plugin not enabled")
		}
		return lp, nil
	default:
		return nil, fmt.Errorf("label plugin not available")
	}
}

func stringSliceParam(params []any, idx int) []string {
	if idx >= len(params) {
		return nil
	}
	switch v := params[idx].(type) {
	case []string:
		return v
	case []any:
		out := make([]string, 0, len(v))
		for _, item := range v {
			if s, ok := item.(string); ok {
				out = append(out, s)
			}
		}
		return out
	case string:
		return []string{v}
	default:
		return nil
	}
}

func delugeOptionsFromMap(params []any, idx int) *delugeclient.Options {
	if idx >= len(params) {
		return nil
	}
	m, ok := params[idx].(map[string]any)
	if !ok || m == nil {
		return nil
	}
	opts := &delugeclient.Options{}
	if v, ok := m["download_location"].(string); ok && v != "" {
		opts.DownloadLocation = &v
	}
	if v, ok := m["add_paused"].(bool); ok {
		opts.AddPaused = &v
	}
	if v, ok := m["max_download_speed"].(float64); ok {
		i := int(v)
		opts.MaxDownloadSpeed = &i
	}
	if v, ok := m["max_upload_speed"].(float64); ok {
		i := int(v)
		opts.MaxUploadSpeed = &i
	}
	return opts
}
