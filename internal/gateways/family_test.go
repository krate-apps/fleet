package gateways

import "testing"

func TestFamilyOf(t *testing.T) {
	if FamilyOf(KindQBittorrent) != FamilyTorrent {
		t.Fatal("qbittorrent family")
	}
	if FamilyOf(KindNZBGet) != FamilyNZB || FamilyOf(KindSABnzbd) != FamilyNZB {
		t.Fatal("nzb family")
	}
	if FamilyOf(KindJDownloader) != FamilyHoster || FamilyOf(KindPyLoad) != FamilyHoster {
		t.Fatal("hoster family")
	}
}

func TestValidKindAndTorrent(t *testing.T) {
	for _, k := range KnownKinds() {
		if !ValidKind(k) {
			t.Fatalf("valid %s", k)
		}
	}
	if ValidKind("unknown") {
		t.Fatal("unknown kind")
	}
	if !IsTorrentKind(KindTransmission) || IsTorrentKind(KindNZBGet) {
		t.Fatal("torrent kind guard")
	}
}

func TestFamilyFromQuery(t *testing.T) {
	f, ok := FamilyFromQuery("nzb")
	if !ok || f != FamilyNZB {
		t.Fatalf("nzb query: %v %s", ok, f)
	}
	if _, ok := FamilyFromQuery(""); ok {
		t.Fatal("empty family query")
	}
}