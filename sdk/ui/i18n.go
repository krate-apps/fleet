package ui

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// LocalePacks maps locale code → message key → text.
type LocalePacks map[string]map[string]string

// LoadLocalePacks reads ui/i18n/<locale>.json files (flat string maps).
func LoadLocalePacks(dir string) (LocalePacks, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("ui i18n directory missing: %s", dir)
		}
		return nil, fmt.Errorf("read ui i18n: %w", err)
	}
	out := LocalePacks{}
	for _, ent := range entries {
		if ent.IsDir() {
			continue
		}
		name := ent.Name()
		if !strings.HasSuffix(name, ".json") {
			continue
		}
		locale := strings.TrimSuffix(name, ".json")
		if locale == "" {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", name, err)
		}
		var table map[string]string
		if err := json.Unmarshal(raw, &table); err != nil {
			return nil, fmt.Errorf("parse %s: %w", name, err)
		}
		if table == nil {
			table = map[string]string{}
		}
		out[locale] = table
	}
	return out, nil
}

// MessageKeys returns every user-facing string field from the contribution (schema 2 keys).
func (c *Contribution) MessageKeys() []string {
	if c == nil {
		return nil
	}
	seen := map[string]struct{}{}
	add := func(s string) {
		s = strings.TrimSpace(s)
		if s == "" {
			return
		}
		seen[s] = struct{}{}
	}
	for _, col := range c.Columns {
		add(col.Label)
	}
	for _, a := range c.Actions {
		add(a.Label)
	}
	for _, p := range c.Pages {
		add(p.Title)
	}
	for _, p := range c.Panels {
		add(p.Title)
	}
	for _, f := range c.Forms {
		add(f.Title)
		add(f.Description)
		add(f.SubmitLabel)
		for _, field := range f.Fields {
			add(field.Label)
			add(field.Help)
			add(field.Placeholder)
			for _, opt := range field.Options {
				add(opt.Label)
			}
		}
	}
	keys := make([]string, 0, len(seen))
	for k := range seen {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// ValidateLocalePacks ensures en exists, contribution keys are in en, and official packages have FR/EN parity.
func ValidateLocalePacks(c *Contribution, packs LocalePacks, official bool) error {
	if c == nil {
		return nil
	}
	if packs == nil {
		packs = LocalePacks{}
	}
	en, ok := packs["en"]
	if !ok || en == nil {
		return fmt.Errorf("ui i18n: en.json required")
	}
	keys := c.MessageKeys()
	var missing []string
	for _, k := range keys {
		if _, ok := en[k]; !ok {
			missing = append(missing, k)
		}
	}
	if len(missing) > 0 {
		shown := missing
		if len(shown) > 8 {
			shown = append(shown[:8], "…")
		}
		return fmt.Errorf("ui i18n en.json missing keys: %s", strings.Join(shown, ", "))
	}
	if !official {
		return nil
	}
	fr, ok := packs["fr"]
	if !ok || fr == nil {
		return fmt.Errorf("ui i18n: fr.json required for official packages")
	}
	var missFR []string
	for k := range en {
		if _, ok := fr[k]; !ok {
			missFR = append(missFR, k)
		}
	}
	sort.Strings(missFR)
	if len(missFR) > 0 {
		shown := missFR
		if len(shown) > 8 {
			shown = append(shown[:8], "…")
		}
		return fmt.Errorf("ui i18n FR/EN parity: missing in fr: %s", strings.Join(shown, ", "))
	}
	return nil
}
