package gateways

import "strings"

const (
	KindNZBGet       Kind = "nzbget"
	KindSABnzbd      Kind = "sabnzbd"
	KindJDownloader  Kind = "jdownloader"
	KindPyLoad       Kind = "pyload"
)

// Family groups client kinds for defaults and queue APIs.
type Family string

const (
	FamilyTorrent Family = "torrent"
	FamilyNZB     Family = "nzb"
	FamilyHoster  Family = "hoster"
)

// FamilyOf returns the family for a client kind.
func FamilyOf(kind Kind) Family {
	kind = Kind(normalizeKind(string(kind)))
	if IsTorrentKind(kind) {
		return FamilyTorrent
	}
	switch kind {
	case KindNZBGet, KindSABnzbd:
		return FamilyNZB
	case KindJDownloader, KindPyLoad:
		return FamilyHoster
	default:
		return ""
	}
}

// FamilyFromQuery maps API query values to a family.
func FamilyFromQuery(s string) (Family, bool) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "torrent":
		return FamilyTorrent, true
	case "nzb":
		return FamilyNZB, true
	case "hoster":
		return FamilyHoster, true
	default:
		return "", false
	}
}

// IsTorrentKind reports whether kind is a BitTorrent client.
func IsTorrentKind(kind Kind) bool {
	kind = Kind(normalizeKind(string(kind)))
	switch kind {
	case KindRTorrent, KindDeluge, KindTransmission, KindQBittorrent:
		return true
	default:
		return false
	}
}

// ValidKind reports whether kind is a known client kind.
func ValidKind(kind Kind) bool {
	kind = Kind(normalizeKind(string(kind)))
	for _, k := range KnownKinds() {
		if k == kind {
			return true
		}
	}
	return false
}

// KnownKinds returns all supported client kinds.
func KnownKinds() []Kind {
	return []Kind{
		KindRTorrent, KindDeluge, KindTransmission, KindQBittorrent,
		KindNZBGet, KindSABnzbd, KindJDownloader, KindPyLoad,
	}
}

// NormalizeKind maps aliases to canonical kind strings.
func NormalizeKind(s string) Kind {
	return Kind(normalizeKind(strings.ToLower(strings.TrimSpace(s))))
}

// KindsInFamily returns kind strings belonging to a family.
func KindsInFamily(family Family) []string {
	out := make([]string, 0, 4)
	for _, k := range KnownKinds() {
		if FamilyOf(k) == family {
			out = append(out, string(k))
		}
	}
	return out
}