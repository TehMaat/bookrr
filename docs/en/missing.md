# Moved to Wayfinderr

[Documentation](README.md) · [Italiano](../it/missing.md)

Since bookrr 1.0 the **missing seasons and films**, the **best version of each film** (the *Max* column and the *Upgradable* counter) and the **release plan** are in [Wayfinderr](https://github.com/TehMaat/wayfinderr), on its **Missing films** and **Plan** pages ([how they work](https://github.com/TehMaat/wayfinderr/blob/main/docs/en/usage.md#missing-films)). bookrr keeps the archive: torrents, disks, cloud archives and adopters.

Since Wayfinderr 0.71 it reads your uploads straight from the tracker: bookrr is no longer needed for it. Up to 0.70 it read them from bookrr, with [`GET /api/releases`](api.md#get-apireleases-for-wayfinderr).

## Bringing your data

1. **Before updating**, in bookrr 0.46: Settings → Plan → **Export plan and missing films** downloads a JSON file.
2. In Wayfinderr: the settings button of **Missing films** → **Import from bookrr** → **Choose the file** ([details](https://github.com/TehMaat/wayfinderr/blob/main/docs/en/usage.md#moving-from-bookrr)).
3. Update bookrr.

Already on 1.0 without exporting? Go back to the `0.46` image for a moment: 1.0 leaves the data in the database. **Since 1.1 the data is deleted**: the update from 1.0 drops its tables, and going back to 0.46 no longer brings it back. Copy `bookrr.db` before updating if you are not sure.

## What changes in bookrr

- The **Missing** and **Plan** pages, the Plan tab of Settings, the *Max* column, the *Upgradable* counter and the Wayfinderr fields of the clients are gone; the old addresses open the torrents.
- `BOOKRR_TMDB_API_KEY`, `BOOKRR_MDBLIST_API_KEY`, `BOOKRR_MISSING_CHECK_AT`, `BOOKRR_PROWLARR_URL`, `BOOKRR_PROWLARR_API_KEY` and `BOOKRR_PROWLARR_RECHECK` are ignored, with a warning in the logs at start: remove them ([Configuration](configuration.md)).
- The endpoints `/api/missing/…`, `/api/plan/…`, `GET /api/export/plan` and `PUT /api/settings/plan-moved` are gone, and so is the `best` field of `GET /api/releases`.
- In 1.0 the tables of the missing films and of the plan stay in the database, untouched. 1.1 drops them, together with the Wayfinderr fields of the clients and the saved settings of the missing films, the plan, TMDB, MDBList and Prowlarr.
