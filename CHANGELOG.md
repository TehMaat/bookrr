# Changelog

Every version of bookrr, newest first. Versions follow [semver](https://semver.org); while on 0.x, a minor version can also bring changes that need something from you, explained under *Upgrade notes*. Versions before 0.43.0 are described in the [merged pull requests](https://github.com/TehMaat/bookrr/pulls?q=is%3Apr+is%3Amerged).

## [Unreleased]

## [1.6.0] - 2027-01-01

### New
- **Archived seasons in Scrob and Yamtrack** (#124): next to the films, the lists now take the single seasons of TV series that have at least one archived copy. The number of the season is read from the name of the torrent (`S02`, or `S01-S03` for a pack, which counts for each season); single episodes stay out, and the preview says why. The TMDB id typed in the torrent details now works for a series too. The settings tab is now called **Archived lists**.

### Upgrade notes
- A list you already started goes on with the films alone: to send the seasons too, open its preview in **Settings → Archived lists** and press **Add the seasons too** (#124).
- With *Add what is missing to Yamtrack* turned on, a season Yamtrack does not know is added to yours as *Planning*, together with its series if you don't have it (#124).

## [1.5.0] - 2027-01-01

### New
- **Archived films in Yamtrack** (#122): next to Scrob, in **Settings → Film lists** connect [Yamtrack](https://github.com/FuzzyGrim/Yamtrack) (started with `API_ENABLED=True`) and bookrr keeps there the same list, with its own preview, start and stop. Yamtrack's lists take only the films it already has: the others are skipped and shown, or, with *Add the missing films to Yamtrack* turned on, first added to your films as *Planning*. The state of the films you already have there never changes.

## [1.4.0] - 2027-01-01

### New
- **Archived films in Scrob** (#122): in **Settings → Film lists** connect [Scrob](https://github.com/ellite/scrob) and bookrr keeps there a list, *Archiviati* unless you rename it, with the films that have at least one archived copy, those already archived included. The preview shows what would be added, what is already there, what would be removed and what is left out and why; nothing is sent until you confirm. bookrr removes only the films it added, and never touches what you have watched. TV series are not sent.
- **TMDB id of a film** in the torrent details (#122): for an archived film that is not linked to one of your uploads, or whose upload has no id or a wrong one.

## [1.3.0] - 2026-12-22

### New
- **Login from the interface** (#119): turn it on in **Settings → Access** with a username and a password, change them or turn it off there; bookrr shows a login page and **Log out** is at the bottom of the side bar. The password is saved as a hash, never in clear; a session lasts 30 days from its last use; after 5 wrong passwords an address waits longer and longer before trying again.
- **`bookrr user` from the command line** (#119): `docker exec -it bookrr bookrr user set admin` sets user and password, `bookrr user reset` removes the login if you lose the password, `bookrr user hash` makes the hash for the new `BOOKRR_AUTH_PASSWORD_HASH`.

### Upgrade notes
- With `BOOKRR_AUTH_USER` and `BOOKRR_AUTH_PASSWORD` set nothing changes for scripts, which keep sending them in HTTP Basic; the browser now shows bookrr's login page instead of its own window. The API no longer answers `401` with `WWW-Authenticate`: a client that waits to be asked before sending the password must send it straight away, as `curl -u` does (#119).
- To keep the password out of `docker-compose.yml`, replace `BOOKRR_AUTH_PASSWORD` with `BOOKRR_AUTH_PASSWORD_HASH` (from `bookrr user hash`, each `$` written as `$$`), or remove both and set the login from Settings → Access (#119).

## [1.2.1] - 2026-12-22

### Fixed
- **Security**: a saved password or key is sent only to the address it was saved for. Changing the address of a client, of a cloud archive, of the tracker, of Radarr or of Sonarr now needs the password or key typed again, both to test and to save; before, whoever could reach bookrr could have the saved ones sent to another server (#120).
- **Security**: bookrr refuses the changes (POST, PUT, PATCH, DELETE) that a browser sends from another site, so a web page cannot act in bookrr in your place, and it can no longer be shown inside a frame of another site (#120).

### Upgrade notes
- bookrr can no longer be embedded in an `<iframe>` of another site (Organizr, Homarr…): open it in its own tab. Scripts, `curl` and the webhook work as before (#120).

## [1.2.0] - 2026-12-20

### New
- **Disk listing**: your uploads on the tracker are found on the disk by the name inside their .torrent file (the folder, not the title on the tracker) or by their files, also those not in bookrr yet, which are added when you confirm (#117).
- **Disk listing**: one row per torrent. A torrent of bookrr on no client found at the same place as an upload (added by hand or imported under the name of its folder) is merged into the upload when you confirm; reading a listing again merges the duplicates made before (#117).

## [1.1.1] - 2026-12-20

### Fixed
- **Disk listing**: a torrent added by hand or imported with a rounded size (*58.3 GB*) is no longer *Incomplete* when its copy on the disk is within that last digit (#115).
- **Disk listing**: a torrent on no client, known under its tracker title, is found by its size when a file on the disk has exactly that size (#115).

## [1.1.0] - 2026-12-20

### Upgrade notes
- **The data of the missing films and of the plan is deleted**: at start bookrr drops their tables (`gap_groups`, `gap_marks`, `gap_lists`, `best_resolutions`, `release_plan`, `plan_torrents`, `plan_merges`), the Wayfinderr fields of the clients and the saved settings of the missing films, the plan, TMDB, MDBList and Prowlarr. Going back to 0.46 no longer brings them back: if you have not imported bookrr's export file in Wayfinderr yet, do it with 0.46 before this update, or copy `bookrr.db` first (#111, see [Moved to Wayfinderr](docs/en/missing.md)).

## [1.0.0] - 2026-12-19

### New
- **bookrr 1.0, the archive**: bookrr keeps torrents, disks, cloud archives and adopters. The missing seasons and films, the best version of each film (*Max*) and the release plan moved to [Wayfinderr](https://github.com/TehMaat/wayfinderr), which reads your uploads from bookrr with `GET /api/releases` (#110, see [Moved to Wayfinderr](docs/en/missing.md)).

### Upgrade notes
- **Export first**: before updating, export the plan and the missing films from bookrr 0.46 (Settings → Plan → **Export plan and missing films**) and import the file in Wayfinderr (**Missing films** → settings → **Import from bookrr**). Already updated? Go back to the `0.46` image for a moment: bookrr 1.0 leaves the data in the database (#110).
- The **Missing** and **Plan** pages, the Plan tab of Settings, the *Max* column, the *Upgradable* counter and the Wayfinderr fields of the clients are gone; their old addresses open the torrents (#110).
- `BOOKRR_TMDB_API_KEY`, `BOOKRR_MDBLIST_API_KEY`, `BOOKRR_MISSING_CHECK_AT`, `BOOKRR_PROWLARR_URL`, `BOOKRR_PROWLARR_API_KEY` and `BOOKRR_PROWLARR_RECHECK` are no longer used: if set, they are ignored with a warning in the logs at start. Remove them from your compose file (#110).
- **API**: `/api/missing/…`, `/api/plan/…`, `GET /api/export/plan` and `PUT /api/settings/plan-moved` are removed, as are the `best` field of `GET /api/releases`, `planMoved` of `/api/settings`, `wayfinderrUrl` and `wayfinderrApiKey` of the clients and the `tmdb`, `mdblist` and `prowlarr` services of `POST /api/config/test`. The fields of `GET /api/releases` that Wayfinderr reads are unchanged (#110).
- The tables of the missing films and of the plan stay in the database, untouched; a later version removes them (#110).

## [0.46.0] - 2026-12-19

### New
- **Move to Wayfinderr**: the release plan and the missing films are moving to Wayfinderr (#109). Settings → Plan has **Export plan and missing films**, a JSON file with everything they hold (films, notes, versions, .torrent files, merges, marks, minimum qualities, lists, banned groups; no address or key) for Wayfinderr to import, and **Plan moved**: switched on, they stop here (no nightly check, no Prowlarr search, nothing sent to Wayfinderr) and their pages are read only, with a notice. Switched off, everything starts again.
- **API**: the fields of `GET /api/releases` that Wayfinderr reads are documented and kept (see [API](docs/en/api.md#get-apireleases-for-wayfinderr)).

## [0.45.0] - 2026-12-02

### New
- **Italian**: bookrr is in English and Italian (#95). It opens in the browser's language; another one can be chosen at the bottom of the sidebar (the language icon), and is kept in the browser. The messages of the server (errors, sync and check summaries) are translated too.

## [0.44.1] - 2026-12-01

### New
- The interface is getting ready for Italian (#95): every text now goes through the translations, dates and numbers included. Nothing changes yet: bookrr stays in English until the language can be chosen in the Settings.

## [0.44.0] - 2026-12-01

### New
- **License**: bookrr is released under the [AGPL-3.0](LICENSE) (#94).
- **Documentation**: installation and configuration have their own pages, a new page explains how bookrr is made, and the Italian pages have the same names as the English ones (#94).
- **Add with .torrent**: from the details of a missing film, add it to the release plan with the .torrent file of its source already loaded, or the two of a merge (#102).

## [0.43.0] - 2026-11-27

### New
- **Disk QR label**: the QR code of a disk as an 80×50 mm PNG label, ready for label printers (#92).
