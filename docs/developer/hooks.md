# Public webhook hooks

Fleet may expose auth-exempt ingest routes for active extensions:

```text
POST /api/v1/hooks/{extensionId}
```

Authenticate with the extension’s stored `webhookToken` using **one** of:

- `Authorization: Bearer <webhookToken>`
- `X-Api-Key: <webhookToken>`

Core verifies the secret, then calls `ext.<short>.ingest` on the worker. The token must **not** appear in the URL (access logs / `Referer`).

Examples:

| Extension ID | Worker method |
| --- | --- |
| `org.fleet.servarrbridge` | `ext.servarrbridge.ingest` |
| `org.fleet.nzb2torrent` | `ext.nzb2torrent.ingest` |
| `org.fleet.ddl2torrent` | `ext.ddl2torrent.ingest` |

`POST /api/v1/hooks/org.fleet.nzbbridge` still resolves to `org.fleet.nzb2torrent` for one release cycle.

Workers enqueue via `fleet.intake.add` when they need the default client. NZB and DDL conversion bridges also use host `fleet.tools.mktorrent` (capability `tools.mktorrent`) before intake.
