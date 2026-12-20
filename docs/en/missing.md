# Moved to Wayfinderr

[Documentation](README.md) · [Italiano](../it/missing.md)

Since bookrr 1.0 the **missing seasons and films**, the **best version of each film** (the *Max* column and the *Upgradable* counter) and the **release plan** are in [Wayfinderr](https://github.com/TehMaat/wayfinderr), on its **Missing films** and **Plan** pages ([how they work](https://github.com/TehMaat/wayfinderr/blob/main/docs/en/usage.md#missing-films)). bookrr keeps the archive: torrents, disks, cloud archives and adopters.

Wayfinderr reads your uploads from bookrr, with [`GET /api/releases`](api.md#get-apireleases-for-wayfinderr): keep the UNIT3D tracker set in bookrr.

## Bringing your data

1. **Before updating**, in bookrr 0.46: Settings → Plan → **Export plan and missing films** downloads a JSON file.
2. In Wayfinderr: the settings button of **Missing films** → **Import from bookrr** → **Choose the file** ([details](https://github.com/TehMaat/wayfinderr/blob/main/docs/en/usage.md#moving-from-bookrr)).
3. Update bookrr to 1.0.

Already updated without exporting? Go back to the `0.46` image for a moment: the data is still in the database, bookrr 1.0 does not touch it.

## What changes in bookrr

- The **Missing** and **Plan** pages, the Plan tab of Settings, the *Max* column, the *Upgradable* counter and the Wayfinderr fields of the clients are gone; the old addresses open the torrents.
- `BOOKRR_TMDB_API_KEY`, `BOOKRR_MDBLIST_API_KEY`, `BOOKRR_MISSING_CHECK_AT`, `BOOKRR_PROWLARR_URL`, `BOOKRR_PROWLARR_API_KEY` and `BOOKRR_PROWLARR_RECHECK` are ignored, with a warning in the logs at start: remove them ([Configuration](configuration.md)).
- The endpoints `/api/missing/…`, `/api/plan/…`, `GET /api/export/plan` and `PUT /api/settings/plan-moved` are gone, and so is the `best` field of `GET /api/releases`.
- The tables of the missing films and of the plan stay in the database, untouched, until a later version removes them.
