package ui

import (
	"os"
	"path/filepath"
	"testing"
)

func TestValidateLocalePacks_ok(t *testing.T) {
	c := &Contribution{
		Schema:      2,
		ExtensionID: "org.fleet.rssfeeds",
		Pages:       []Page{{ID: "feeds", Title: "pages.feeds.title", Route: "/ext/org.fleet.rssfeeds/feeds"}},
	}
	packs := LocalePacks{
		"en": {"pages.feeds.title": "RSS Feeds", "vue.extra": "Extra"},
		"fr": {"pages.feeds.title": "Flux RSS", "vue.extra": "Extra"},
	}
	if err := ValidateLocalePacks(c, packs, true); err != nil {
		t.Fatal(err)
	}
}

func TestValidateLocalePacks_missingEn(t *testing.T) {
	c := &Contribution{Schema: 2, ExtensionID: "x", Pages: []Page{{ID: "a", Title: "pages.a.title", Route: "/ext/x/a"}}}
	if err := ValidateLocalePacks(c, LocalePacks{}, false); err == nil {
		t.Fatal("expected error")
	}
}

func TestValidateLocalePacks_officialNeedsFr(t *testing.T) {
	c := &Contribution{Schema: 2, ExtensionID: "x", Pages: []Page{{ID: "a", Title: "pages.a.title", Route: "/ext/x/a"}}}
	packs := LocalePacks{"en": {"pages.a.title": "A"}}
	if err := ValidateLocalePacks(c, packs, true); err == nil {
		t.Fatal("expected fr required")
	}
}

func TestLoadLocalePacks(t *testing.T) {
	dir := t.TempDir()
	i18n := filepath.Join(dir, "i18n")
	if err := os.MkdirAll(i18n, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(i18n, "en.json"), []byte(`{"pages.a.title":"A"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	packs, err := LoadLocalePacks(i18n)
	if err != nil {
		t.Fatal(err)
	}
	if packs["en"]["pages.a.title"] != "A" {
		t.Fatalf("%+v", packs)
	}
}
