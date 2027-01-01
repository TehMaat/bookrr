# Configuration

[Documentation](README.md) · [Italiano](../it/configuration.md)

Most options are set from **Settings** in the interface, and apply right away without a restart; each tab has a **Test** button to check address and key before saving. An option set as an environment variable (see [`docker-compose.yml`](../../docker-compose.yml)) **takes precedence**: Settings shows it locked. Address, data folder and webhook token are environment variables only; the login is set in **Settings → Access**, from the command line or with the environment (see [Login](#login)).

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
| `BOOKRR_SCROB_URL` / `BOOKRR_SCROB_API_KEY` | — | Address of [Scrob](https://github.com/ellite/scrob) (e.g. `http://scrob:7330`) and its API key: the [archived films and seasons](archives.md#archived-films-and-seasons-in-scrob-and-yamtrack) are kept in a list there, once you confirm it in Settings. |
| `BOOKRR_YAMTRACK_URL` / `BOOKRR_YAMTRACK_API_KEY` | — | Address of [Yamtrack](https://github.com/FuzzyGrim/Yamtrack) (e.g. `http://yamtrack:8000`) and your token: the same list there. Yamtrack needs `API_ENABLED=True`. |
| `BOOKRR_YAMTRACK_PLANNING` | `false` | With `true`, the archived films and seasons Yamtrack does not know are first added to yours as *Planning*; otherwise they are skipped. |
| `BOOKRR_ARCHIVED_LIST` | `Archiviati` | Name of the list, in Scrob and in Yamtrack. |
| `BOOKRR_LOG_RETENTION` | `30d` | How many days to keep the log files (minimum `1d`, `0` = forever). |
| `BOOKRR_LOG_MAX_SIZE` | `50MB` | Maximum size of a log file; past it the day goes on in a new file (minimum `1MB`, `0` = no limit). |
| `BOOKRR_LOG_LEVEL` | `info` | Minimum level written: `debug`, `info`, `warn` or `error`. |
| `BOOKRR_AUTH_USER` / `BOOKRR_AUTH_PASSWORD` | — | The login, set here instead of in the interface (see [Login](#login)): it takes precedence over the one saved. |
| `BOOKRR_AUTH_PASSWORD_HASH` | — | In place of `BOOKRR_AUTH_PASSWORD`: the hash of the password, made with `bookrr user hash`, so the compose does not hold the password itself. In `docker-compose.yml` write each `$` of the hash as `$$`. |
| `BOOKRR_WEBHOOK_TOKEN` | — | *Environment only.* When set, the webhook wants the token (`?token=…`, `X-Bookrr-Token` header or `Authorization: Bearer …`). |
| `BOOKRR_LISTEN` | `:8080` | *Environment only.* Listening address. |
| `BOOKRR_DATA_DIR` | `/data` | *Environment only.* Folder of the database and of the logs. |
| `TZ` | — | Time zone of the logs and of the day change (e.g. `Europe/Rome`). |

Since bookrr 1.0 these variables are **no longer used**, because the missing films and the release plan moved to [Wayfinderr](missing.md): `BOOKRR_TMDB_API_KEY`, `BOOKRR_MDBLIST_API_KEY`, `BOOKRR_MISSING_CHECK_AT`, `BOOKRR_PROWLARR_URL`, `BOOKRR_PROWLARR_API_KEY`, `BOOKRR_PROWLARR_RECHECK`. If one is still set, bookrr ignores it and writes a warning in the logs at start: remove it.

> [!WARNING]
> The passwords of the qBittorrent clients and the keys of the S3 buckets and of the services are stored in plain text in the database in `./data`: protect that folder. If bookrr is reachable from outside your network, set a [login](#login) and a webhook token.

## Login

Without a login, whoever reaches bookrr can use it. To turn one on, open **Settings → Access**, choose a username and a password (at least 8 characters) and press **Turn on the login**: this browser stays logged in, the others see the login page. From the same tab you change user or password (with the current one: the other sessions are closed) or turn the login off. **Log out** is also at the bottom of the side bar.

| | |
|---|---|
| ![The login page](../img/screenshot/en/login-light.png) | ![Settings → Access](../img/screenshot/en/access-light.png) |

From the command line, also while bookrr runs:

```bash
docker exec -it bookrr bookrr user set admin
```

asks for the password twice; `bookrr user set admin --password-stdin` reads it from the standard input, for scripts. `bookrr user` shows whether the login is active, and `bookrr user reset` removes it: that is the way back in **if you lose the password**.

The password is saved as a hash (PBKDF2-SHA256), never in clear. A session lasts 30 days from the last time it is used. After 5 wrong passwords from the same address, that address waits before trying again, longer at each new mistake; the failures are in the [logs](logs.md).

Set in the environment (`BOOKRR_AUTH_USER` with `BOOKRR_AUTH_PASSWORD`, or with `BOOKRR_AUTH_PASSWORD_HASH` made by `bookrr user hash`), the login takes precedence over the one saved and the Access tab shows it locked. Scripts and programs reach the [API](api.md) with the same user and password, in HTTP Basic.

## Protections

- **A saved password or key goes only to its address.** When you change the address of a client, of a cloud archive or of a service (tracker, Radarr, Sonarr, Scrob, Yamtrack), type its password or key again: the form says so, and both **Test** and **Save** refuse a new address without it. A key set as an environment variable goes only to the address in the environment: set both there.
- **Requests from other sites are refused.** A page opened in your browser cannot add, change or delete anything in bookrr in your place: the browser tells bookrr which site a request comes from, and bookrr accepts changes only from its own pages. Scripts, `curl` and the webhook are not affected.
- **bookrr is not shown inside a frame of another site**, so another page cannot cover it and make you click on it. Dashboards that embed it in an `<iframe>` (Organizr, Homarr…) can no longer show it: open it in its own tab.
