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
| `BOOKRR_TMDB_API_KEY` | — | [TMDB](https://www.themoviedb.org/settings/api) API key (v3) or read access token (v4): with the tracker, missing seasons and saga films; alone, enough to add films to the plan. |
| `BOOKRR_MDBLIST_API_KEY` | — | [MDBList](https://mdblist.com) API key (free, in your account preferences): with the tracker and TMDB, the collections. |
| `BOOKRR_MISSING_CHECK_AT` | `04:00` | Time of the nightly missing check (local time, see `TZ`). |
| `BOOKRR_PROWLARR_URL` / `BOOKRR_PROWLARR_API_KEY` | — | Address of [Prowlarr](https://prowlarr.com) (e.g. `http://prowlarr:9696`) and its API key (Settings → General): with the tracker, max resolution and plan searches. |
| `BOOKRR_PROWLARR_RECHECK` | `7d` | How often to search each film again (minimum `1d`; hours work too, e.g. `36h`). |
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
| `TZ` | — | Time zone of the logs, of the day change and of the nightly check (e.g. `Europe/Rome`). |

> [!WARNING]
> The passwords of the qBittorrent clients and the keys of the S3 buckets and of the services are stored in plain text in the database in `./data`: protect that folder. If bookrr is reachable from outside your network, set a login and a webhook token.
