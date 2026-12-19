# API

[Documentation](README.md) · [Italiano](../it/api.md)

Everything the interface does is available as a JSON REST API under `/api`, behind the same login as the interface (`BOOKRR_AUTH_USER` / `BOOKRR_AUTH_PASSWORD`, HTTP Basic). Errors answer `{"error": "…"}` with a 4xx or 5xx status. The routes are in [`internal/api/server.go`](../../internal/api/server.go).

| Area | Routes |
|---|---|
| Info and sync | `GET /api/info`, `GET /api/sync`, `POST /api/sync` (read the clients now) |
| Torrents | `GET`/`POST /api/torrents`, `POST /api/torrents/import` (`{"items": […], "dryRun": true}`), `PATCH`/`DELETE /api/torrents/{hash}`, `POST /api/torrents/{hash}/archives`, `POST /api/torrents/{hash}/adoptions`, `DELETE /api/torrents/{hash}/locations/{clientId}?deleteFiles=1`, `POST /api/torrents/never-archive` |
| Tracker | `POST /api/torrents/{hash}/lookup-hash`, `GET /api/torrents/{hash}/tracker-candidates?q=…`, `POST /api/torrents/{hash}/tracker-match`, `GET /api/torrents/{hash}/torrent-file` |
| Releases | `GET /api/releases`, `POST /api/releases/sync`, `POST /api/releases/add` (`{"ids": [123]}` or `{"all": true}`), `POST /api/releases/unflag` (`{"hashes": ["…"]}` or `{"all": true}`) |
| Alerts | `GET /api/alerts?open=1`, `POST /api/alerts/{id}/resolve`, `POST /api/alerts/resolve` (several at once) |
| Disks | `GET`/`POST /api/disks`, `PUT`/`DELETE /api/disks/{id}`, `POST /api/disks/smart`, `POST /api/disks/test-s3`, `POST /api/disks/{id}/scan`, `GET /api/disks/{id}/bucket-entries`, `POST /api/disks/{id}/listing` (`{"listing": "…", "prefix": "Films"}`: what is on the disk, nothing changed), `POST /api/disks/{id}/listing/apply` (the same plus `"items": [{"hash": "…", "clients": true, "radarr": true, "sonarr": true, "radarrId": 0}]` and `"deleteFiles": false`), `GET /api/radarr/movies?q=…` (films of Radarr by title) |
| Archives and adoptions | `PUT`/`DELETE /api/archives/{id}`, `DELETE /api/adoptions/{id}` |
| Adopters | `GET`/`POST /api/adopters`, `PUT`/`DELETE /api/adopters/{id}` |
| Clients | `GET`/`POST /api/clients`, `PUT`/`DELETE /api/clients/{id}` (with `wayfinderrUrl` and `wayfinderrApiKey`), `POST /api/clients/test` (tests its Wayfinderr too) |
| Missing | see [Missing seasons and films](missing.md#when-it-runs) |
| Plan | see [Release plan](prowlarr-and-plan.md#release-plan) |
| Logs | see [Logs](logs.md) |
| Settings | `GET`/`PUT /api/settings` (archivable thresholds, `archiveMinSeeders`, `archiveMinCompleted`, `archiveDays`, and the address used by the QR codes, `publicUrl`; `planMoved` is read only here) |
| Move to Wayfinderr | `GET /api/export/plan` (the plan and the missing films as a JSON file), `PUT /api/settings/plan-moved` with `{"moved": true}` or `{"moved": false}`, see [below](#move-to-wayfinderr) |
| Configuration | `GET /api/config` (the options, without the keys), `PUT /api/config` with `{"values": {"BOOKRR_UNIT3D_URL": "https://…", "BOOKRR_UNIT3D_API_KEY": null}}` (`null` keeps the value, `""` goes back to the default), `POST /api/config/test` with `{"service": "unit3d" \| "tmdb" \| "mdblist" \| "prowlarr" \| "radarr" \| "sonarr", "values": {…}}` |
| Webhook | `POST /api/webhook/qbit`, see [Clients and alerts](clients-and-alerts.md#removal-webhook) |

Every torrent and every release has the `archivable` field (`null` when not on a client), with `neverArchive` for those never to archive.

## Move to Wayfinderr

The release plan and the missing films are moving to [Wayfinderr](https://github.com/TehMaat/wayfinderr). Until then bookrr helps the move:

- **`GET /api/export/plan`** downloads them as JSON: `format` (now `1`, raised when a field is dropped or renamed), `exportedAt`, `bookrrVersion`, `tables` (every row of `release_plan`, `plan_torrents`, `plan_merges`, `gap_groups`, `gap_marks`, `gap_lists` and `best_resolutions`, by column name; the `.torrent` files in base64), `settings` (the options of the missing films and the plan's default client) and `clients` (`id` and `name` only). No address, password or API key.
- **`PUT /api/settings/plan-moved`** (*Plan moved* in Settings → Plan): switched on, the plan and the missing films stop (no nightly check, no Prowlarr search, nothing promoted, completed or sent to Wayfinderr) and every change of `/api/plan…` and `/api/missing/…` answers `409`. Reading still works. Switched off, everything starts again.

### `GET /api/releases` for Wayfinderr

Wayfinderr reads your uploads on the tracker here, to know which films of its plan are done. These fields are kept: one is dropped or renamed only with a note under *Upgrade notes* in the [changelog](../../CHANGELOG.md).

| Field | Meaning |
|---|---|
| `enabled` | whether the tracker is configured (`BOOKRR_UNIT3D_URL`) |
| `syncedAt` | when the uploads were last read, `null` never |
| `releases[]` | your uploads: `id`, `name`, `category`, `type`, `resolution`, `tmdbId`, `imdbId`, `tvdbId` (`0` none), `personalRelease`, `createdAt`, `detailsLink`, `removedAt` (`null` while it is on the tracker) |

The other fields of the answer (`state`, `notOnTracker`, `best`, the status and `archivable` of each release) are for the interface and may change. With `BOOKRR_AUTH_USER` set, Wayfinderr sends the same user and password (HTTP Basic).
