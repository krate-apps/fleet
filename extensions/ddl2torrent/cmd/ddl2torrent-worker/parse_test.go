package main

import "testing"

func TestParseNZBPayload_sab(t *testing.T) {
	info, err := parseDDLPayload(`{"source":"sabnzbd","path":"/data/complete/Show.S01E01","name":"Show.S01E01","category":"tv"}`)
	if err != nil {
		t.Fatal(err)
	}
	if info.Source != "sabnzbd" || info.Path != "/data/complete/Show.S01E01" || info.Category != "tv" {
		t.Fatalf("%+v", info)
	}
}

func TestParseNZBPayload_requiresPath(t *testing.T) {
	_, err := parseDDLPayload(`{"source":"nzbget","name":"x"}`)
	if err == nil {
		t.Fatal("expected path required")
	}
}

func TestParseNZBPayload_nameFromPath(t *testing.T) {
	info, err := parseDDLPayload(`{"path":"/downloads/Complete/My.Release"}`)
	if err != nil {
		t.Fatal(err)
	}
	if info.Name != "My.Release" {
		t.Fatalf("name=%q", info.Name)
	}
	if info.Source != "ddl" {
		t.Fatalf("source=%q", info.Source)
	}
}

func TestMapLabel(t *testing.T) {
	maps := map[string]string{"tv": "series"}
	if got := mapLabel(maps, "TV", "fallback"); got != "series" {
		t.Fatalf("got %q", got)
	}
	if got := mapLabel(maps, "movies", "films"); got != "films" {
		t.Fatalf("got %q", got)
	}
}

func TestPathUnderRoots(t *testing.T) {
	roots := []string{"/data/downloads"}
	if !pathUnderRoots("/data/downloads/complete/x", roots) {
		t.Fatal("expected under root")
	}
	if pathUnderRoots("/tmp/x", roots) {
		t.Fatal("expected outside")
	}
	if pathUnderRoots("relative/path", roots) {
		t.Fatal("expected reject relative")
	}
}

func TestParseAnnounceAndCategoryMaps(t *testing.T) {
	ann := parseAnnounceList("https://a.example/announce\n# comment\nhttps://b.example/announce\n")
	if len(ann) != 2 {
		t.Fatalf("%v", ann)
	}
	m := parseCategoryMaps("tv=series\n#x\nmovies=films")
	if m["tv"] != "series" || m["movies"] != "films" {
		t.Fatalf("%v", m)
	}
}
