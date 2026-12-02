package main

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
)

type completeInfo struct {
	Source  string
	Path    string
	Name    string
	Category string
	NZBName string
}

func parseDDLPayload(body string) (completeInfo, error) {
	body = strings.TrimSpace(body)
	if body == "" {
		return completeInfo{}, fmt.Errorf("empty body")
	}
	var root map[string]json.RawMessage
	if err := json.Unmarshal([]byte(body), &root); err != nil {
		return completeInfo{}, fmt.Errorf("invalid json")
	}

	info := completeInfo{
		Source:   firstString(root, "source", "client", "Source"),
		Path:     firstString(root, "path", "dir", "directory", "finaldir", "FinalDir", "outputpath", "OutputPath"),
		Name:     firstString(root, "name", "title", "job", "Job", "nzbname", "NZBName"),
		Category: firstString(root, "category", "cat", "Category"),
		NZBName:  firstString(root, "nzbName", "nzbname", "NZBName", "filename"),
	}

	// Nested "download" / "job" objects (some scripts wrap fields).
	for _, key := range []string{"download", "job", "result"} {
		raw, ok := root[key]
		if !ok {
			continue
		}
		var nested map[string]json.RawMessage
		if json.Unmarshal(raw, &nested) != nil {
			continue
		}
		if info.Path == "" {
			info.Path = firstString(nested, "path", "dir", "directory", "finaldir", "FinalDir")
		}
		if info.Name == "" {
			info.Name = firstString(nested, "name", "title", "nzbname", "NZBName")
		}
		if info.Category == "" {
			info.Category = firstString(nested, "category", "cat")
		}
		if info.NZBName == "" {
			info.NZBName = firstString(nested, "nzbName", "nzbname", "NZBName")
		}
	}

	info.Path = strings.TrimSpace(info.Path)
	info.Name = strings.TrimSpace(info.Name)
	info.Category = strings.TrimSpace(info.Category)
	info.NZBName = strings.TrimSpace(info.NZBName)
	info.Source = strings.ToLower(strings.TrimSpace(info.Source))

	if info.Path == "" {
		return completeInfo{}, fmt.Errorf("path required")
	}
	if info.Name == "" {
		info.Name = filepath.Base(info.Path)
	}
	if info.Source == "" {
		info.Source = "ddl"
	}
	return info, nil
}

func firstString(m map[string]json.RawMessage, keys ...string) string {
	for _, k := range keys {
		raw, ok := m[k]
		if !ok {
			continue
		}
		var s string
		if err := json.Unmarshal(raw, &s); err == nil {
			if t := strings.TrimSpace(s); t != "" {
				return t
			}
			continue
		}
		var n json.Number
		if err := json.Unmarshal(raw, &n); err == nil {
			return n.String()
		}
	}
	return ""
}

func parseCategoryMaps(text string) map[string]string {
	out := map[string]string{}
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}
		k := strings.TrimSpace(parts[0])
		v := strings.TrimSpace(parts[1])
		if k == "" || v == "" {
			continue
		}
		out[strings.ToLower(k)] = v
	}
	return out
}

func categoryMapsText(m map[string]string) string {
	if len(m) == 0 {
		return ""
	}
	lines := make([]string, 0, len(m))
	for k, v := range m {
		lines = append(lines, k+"="+v)
	}
	return strings.Join(lines, "\n")
}

func mapLabel(maps map[string]string, category, fallback string) string {
	cat := strings.ToLower(strings.TrimSpace(category))
	if cat != "" && maps != nil {
		if v, ok := maps[cat]; ok && strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return strings.TrimSpace(fallback)
}

func parseAnnounceList(text string) []string {
	out := []string{}
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		out = append(out, line)
	}
	return out
}

func announceText(list []string) string {
	if len(list) == 0 {
		return ""
	}
	return strings.Join(list, "\n")
}

func pathUnderRoots(path string, roots []string) bool {
	clean := filepath.Clean(path)
	if !filepath.IsAbs(clean) {
		return false
	}
	for _, root := range roots {
		r := filepath.Clean(strings.TrimSpace(root))
		if r == "" {
			continue
		}
		if clean == r || strings.HasPrefix(clean, r+string(filepath.Separator)) {
			return true
		}
	}
	return false
}
