<h1 align="center">DDL to Torrent</h1>

<p align="center">
  <strong>Turn direct-download client completions into torrents and enqueue them via Fleet intake.</strong>
</p>

<p align="center">
  <a href="https://github.com/krate-apps/fleet"><img src="https://img.shields.io/badge/Fleet-official%20extension-0B1220?logo=go&logoColor=white" alt="Fleet official extension" /></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-blue" alt="MIT" /></a>
  <img src="https://img.shields.io/badge/version-1.0.0-informational" alt="Version 1.0.0" />
  <img src="https://img.shields.io/badge/engine-rTorrent-brightgreen" alt="rTorrent" />
</p>

<p align="center">
  <a href="#configuration">Configuration</a> ·
  <a href="#install">Install</a> ·
  <a href="https://github.com/krate-apps/fleet">Fleet</a> ·
  <a href="https://github.com/krate-apps/fleet-official-bucket">Official bucket</a> ·
  <a href="https://github.com/krate-apps/fleet-official-bucket/blob/main/extensions.md">All extensions</a> ·
  <a href="https://github.com/krate-apps/fleet/blob/main/docs/developer/create-extension.md">Create an extension</a>

</p>

---

<p align="center"><code>org.fleet.ddl2torrent</code> · official Fleet extension · SDK worker package</p>


<!-- fleet-config:start -->
## Configuration

Turn this extension **on/off** with **Extensions → Activate / Deactivate**. There is no separate Enabled checkbox in settings; Apply only saves options. After a Fleet host upgrade, use **Reload workers** if RPC returns `extension worker not active`.

### Parameters

#### NZB Bridge — webhook and mktorrent

Bridge SABnzbd/NZBGet completions into Fleet intake via path-guarded mktorrent.

| Parameter | Type | Required | Notes |
| --- | --- | --- | --- |
| Webhook token (`webhookToken`) | text | no | Send as Authorization: Bearer or X-Api-Key on POST /api/v1/hooks/org.fleet.ddl2torrent. Placeholder: `secret-token` Advanced (under More options). |
| Hook URL path (read-only after save) (`hookPath`) | text | no | Does not include the secret — authenticate with the token header. Placeholder: `/api/v1/hooks/org.fleet.ddl2torrent` Advanced (under More options). |
| Auth header hint (read-only after save) (`hookAuthHint`) | text | no | Advanced (under More options). |
| Announce URLs (`announceText`) | textarea | no | One tracker announce URL per line (required for mktorrent). |
| Piece length (bytes, 0 = tool default) (`pieceLength`) | number | no | Advanced (under More options). |
| Private torrent (`private`) | boolean | no | Advanced (under More options). |
| Category maps (`categoryMapsText`) | textarea | no | usenetCategory=fleetLabel, one per line. Advanced (under More options). |
| Default Fleet label (when category unmapped) (`label`) | text | no | Advanced (under More options). |
| Gateway ID override (empty = default client) (`gatewayId`) | text | no | Registered client id (local-rtorrent, or a gateway id). Placeholder: `local-rtorrent` Advanced (under More options). |
| Start torrent on add (`startOnAdd`) | boolean | no | Advanced (under More options). |
| Dry run (journal only, no mktorrent/intake) (`dryRun`) | boolean | no | Advanced (under More options). |

### Actions

| Action | Notes |
| --- | --- |
| Rotate webhook token | Target: `global` |
| Show journal | Target: `global` |
| Clear journal | Destructive; Target: `global` |

<!-- fleet-config:end -->

## Install

Requires a running [Fleet](https://github.com/krate-apps/fleet) host (rTorrent via SCGI).

### From the Official bucket

1. Enable the **Fleet Official** bucket (`org.fleet.official`) if it is not already on.
2. Open **Extensions** → find **`org.fleet.ddl2torrent`** → Install.
3. Configure from the extension’s page / Configure UI.

Listings live in [`fleet-official-bucket`](https://github.com/krate-apps/fleet-official-bucket) (`bucket/org.fleet.ddl2torrent.json`).  
`package.url` / `sha256` are filled when a GitHub Release asset is published.

### Local development

```bash
make build
```

Place the built worker under Fleet’s `extensions-src/` (or install from the Official bucket).

## Package layout

```text
fleet-ext-ddl2torrent/
  fleet.ext.yaml          # manifest (id, capabilities, frontend/backend)
  ui/extension.json       # declarative UI
  bin/*-worker            # JSON-RPC worker (stdin/stdout), when present
  cmd/                    # Go worker sources, when present
  LICENSE
```

## Related

| | |
| --- | --- |
| Host | [krate-apps/fleet](https://github.com/krate-apps/fleet) |
| Docs | [Create an extension](https://github.com/krate-apps/fleet/blob/main/docs/developer/create-extension.md) |
| All extensions | [Catalogue](https://github.com/krate-apps/fleet-official-bucket/blob/main/extensions.md) |
| Bucket listing | [fleet-official-bucket/bucket/org.fleet.ddl2torrent.json](https://github.com/krate-apps/fleet-official-bucket/blob/main/bucket/org.fleet.ddl2torrent.json) |
| Manifest API | `>=1.0.0 <2.0.0` |

---

<p align="center">
  Developed by the <a href="https://runkrate.com">Krate</a> team.<br />
  Released under the MIT License.
</p>

## Pack / release

```bash
make pack   # dist/<id>-linux-amd64.tar.gz + dist/SHA256SUMS
```

Tag `v*` to run `.github/workflows/release.yml` (uploads archive + `SHA256SUMS`).
