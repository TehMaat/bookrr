# API

[Documentation](README.md) · [Italiano](../it/api.md)

Everything the interface does is available as a JSON REST API under `/api`, behind the same [login](configuration.md#login) as the interface: the interface uses its session cookie, scripts send the same user and password in HTTP Basic (`curl -u admin:password …`). Without a login it answers `401` (`{"error": "login required"}`), without asking for the password with `WWW-Authenticate`: send it with every request. `GET /api/health` and the webhook need no login. Errors answer `{"error": "…"}` with a 4xx or 5xx status. The routes are in [`internal/api/server.go`](../../internal/api/server.go).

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
| Clients | `GET`/`POST /api/clients`, `PUT`/`DELETE /api/clients/{id}`, `POST /api/clients/test` |
| Logs | see [Logs](logs.md) |
| Settings | `GET`/`PUT /api/settings` (archivable thresholds, `archiveMinSeeders`, `archiveMinCompleted`, `archiveDays`, and the address used by the QR codes, `publicUrl`) |
| Configuration | `GET /api/config` (the options, without the keys), `PUT /api/config` with `{"values": {"BOOKRR_UNIT3D_URL": "https://…", "BOOKRR_UNIT3D_API_KEY": null}}` (`null` keeps the value, `""` goes back to the default), `POST /api/config/test` with `{"service": "unit3d" \| "radarr" \| "sonarr" \| "scrob" \| "yamtrack", "values": {…}}` |
| Archived lists | `GET /api/film-lists` (state), with `scrob` or `yamtrack`: `GET /api/film-lists/scrob/preview` (what would change, nothing is written), `POST /api/film-lists/scrob/sync` (confirms the list, the first time, and updates it now; `{"seasons": true}` adds the seasons to a list started with the films alone), `DELETE /api/film-lists/scrob` (stops: the list in the program stays), see [Archived films and seasons in Scrob and Yamtrack](archives.md#archived-films-and-seasons-in-scrob-and-yamtrack). The TMDB id of a film or of a series: `PATCH /api/torrents/{hash}` with `{"tmdbId": 123}` (`0` = the one of the upload) |
| Webhook | `POST /api/webhook/qbit`, see [Clients and alerts](clients-and-alerts.md#removal-webhook) |

Every torrent and every release has the `archivable` field (`null` when not on a client), with `neverArchive` for those never to archive.

## `GET /api/releases` for Wayfinderr

Wayfinderr up to 0.70 read your uploads on the tracker here, to know which films of its plan are done (since 0.71 it reads them from the tracker). These fields are kept, for it and for scripts: one is dropped or renamed only with a note under *Upgrade notes* in the [changelog](../../CHANGELOG.md).

| Field | Meaning |
|---|---|
| `enabled` | whether the tracker is configured (`BOOKRR_UNIT3D_URL`) |
| `syncedAt` | when the uploads were last read, `null` never |
| `releases[]` | your uploads: `id`, `name`, `category`, `type`, `resolution`, `tmdbId`, `imdbId`, `tvdbId` (`0` none), `personalRelease`, `createdAt`, `detailsLink`, `removedAt` (`null` while it is on the tracker) |

The other fields of the answer (`state`, `notOnTracker`, the status and `archivable` of each release) are for the interface and may change. With a login set, Wayfinderr sends the same user and password (HTTP Basic).
