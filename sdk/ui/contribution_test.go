package ui

import "testing"

func TestParseJSON_valid(t *testing.T) {
	raw := []byte(`{
  "schema": 2,
  "extensionId": "org.fleet.rssfeeds",
  "pages": [{"id": "feeds", "title": "pages.feeds.title", "route": "/ext/org.fleet.rssfeeds/feeds"}],
  "actions": [{"id": "refresh", "label": "actions.refresh.label", "target": "global"}]
}`)
	c, err := ParseJSON(raw)
	if err != nil {
		t.Fatalf("ParseJSON: %v", err)
	}
	if len(c.Pages) != 1 {
		t.Fatalf("pages = %d", len(c.Pages))
	}
}

func TestParseJSON_rejectsBadRoute(t *testing.T) {
	raw := []byte(`{
  "schema": 2,
  "extensionId": "org.fleet.rssfeeds",
  "pages": [{"id": "x", "title": "pages.x.title", "route": "/admin"}]
}`)
	if _, err := ParseJSON(raw); err == nil {
		t.Fatal("expected error")
	}
}

func TestParseJSON_rejectsSchema1(t *testing.T) {
	raw := []byte(`{
  "schema": 1,
  "extensionId": "org.fleet.rssfeeds"
}`)
	if _, err := ParseJSON(raw); err == nil {
		t.Fatal("expected schema error")
	}
}
