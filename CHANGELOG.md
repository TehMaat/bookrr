# Changelog

Every version of bookrr, newest first. Versions follow [semver](https://semver.org); while on 0.x, a minor version can also bring changes that need something from you, explained under *Upgrade notes*. Versions before 0.43.0 are described in the [merged pull requests](https://github.com/TehMaat/bookrr/pulls?q=is%3Apr+is%3Amerged).

## [Unreleased]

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
