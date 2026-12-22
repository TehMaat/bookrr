# Configuration

[Documentation](README.md) · [Italiano](../it/configuration.md)

Most options are set from **Settings** in the interface, and apply right away without a restart; each tab has a **Test** button to check address and key before saving. An option set as an environment variable (see [`docker-compose.yml`](../../docker-compose.yml)) **takes precedence**: Settings shows it locked. Address, data folder, login and webhook token are environment variables only.

| Variable | Default | Description |
|---|---|---|
| `BOOKRR_SYNC_INTERVAL` | `5m` | How often to read the clients (minimum `30s`). |
| `BOOKRR_RELEASE_TAG` | `Personal Release` | The qBittorrent tag that marks your releases (case insensitive). |
| `BOOKRR_S3_SCAN_INTERVAL` | `1h` | How often to read the S3 buckets of the cloud archives (minimum `1m`). |
| `BOOKRR_UNIT3D_URL` / `BOOKRR_UNIT3D_API_KEY` | — | Address of the UNIT3D tracker (e.g. `https://tracker.example`) and your API key: hash lookup and release history. |
| `BOOKRR_UNIT3D_RELEASES_INTERVAL` | `6h` | How often to read your uploads again (minimum `15m`). |
| `BOOKRR_RADARR_URL` / `BOOKRR_RADARR_API_KEY` | — | Address of [Radarr](https://radarr.video) (e.g. `http://radarr:7878`) and its API key: the films archived from a disk listing are deleted there. |
| `BOOKRR_RADARR_LINK_URL` / `BOOKRR_SONARR_LINK_URL` | — | Their address in the browser, for the links to films and series, when the one above works only for bookrr (e.g. `http://192.168.1.10:7878`). |
| `BOOKRR_SONARR_URL` / `BOOKRR_SONARR_API_KEY` | — | Address of [Sonarr](https://sonarr.tv) (e.g. `http://sonarr:8989`) and its API key: the episodes archived from a disk listing are deleted there. |
| `BOOKRR_LOG_RETENTION` | `30d` | How many days to keep the log files (minimum `1d`, `0` = forever). |
| `BOOKRR_LOG_MAX_SIZE` | `50MB` | Maximum size of a log file; past it the day goes on in a new file (minimum `1MB`, `0` = no limit). |
| `BOOKRR_LOG_LEVEL` | `info` | Minimum level written: `debug`, `info`, `warn` or `error`. |
| `BOOKRR_AUTH_USER` / `BOOKRR_AUTH_PASSWORD` | — | *Environment only.* When set, the interface and the API ask for a login (HTTP Basic). |
| `BOOKRR_WEBHOOK_TOKEN` | — | *Environment only.* When set, the webhook wants the token (`?token=…`, `X-Bookrr-Token` header or `Authorization: Bearer …`). |
| `BOOKRR_LISTEN` | `:8080` | *Environment only.* Listening address. |
| `BOOKRR_DATA_DIR` | `/data` | *Environment only.* Folder of the database and of the logs. |
| `TZ` | — | Time zone of the logs and of the day change (e.g. `Europe/Rome`). |

Since bookrr 1.0 these variables are **no longer used**, because the missing films and the release plan moved to [Wayfinderr](missing.md): `BOOKRR_TMDB_API_KEY`, `BOOKRR_MDBLIST_API_KEY`, `BOOKRR_MISSING_CHECK_AT`, `BOOKRR_PROWLARR_URL`, `BOOKRR_PROWLARR_API_KEY`, `BOOKRR_PROWLARR_RECHECK`. If one is still set, bookrr ignores it and writes a warning in the logs at start: remove it.

> [!WARNING]
> The passwords of the qBittorrent clients and the keys of the S3 buckets and of the services are stored in plain text in the database in `./data`: protect that folder. If bookrr is reachable from outside your network, set a login and a webhook token.

## Protections

- **A saved password or key goes only to its address.** When you change the address of a client, of a cloud archive or of a service (tracker, Radarr, Sonarr), type its password or key again: the form says so, and both **Test** and **Save** refuse a new address without it. A key set as an environment variable goes only to the address in the environment: set both there.
- **Requests from other sites are refused.** A page opened in your browser cannot add, change or delete anything in bookrr in your place: the browser tells bookrr which site a request comes from, and bookrr accepts changes only from its own pages. Scripts, `curl` and the webhook are not affected.
- **bookrr is not shown inside a frame of another site**, so another page cannot cover it and make you click on it. Dashboards that embed it in an `<iframe>` (Organizr, Homarr…) can no longer show it: open it in its own tab.
