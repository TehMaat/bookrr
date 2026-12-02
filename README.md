<p align="right"><b>English</b> · <a href="README.it.md">Italiano</a></p>

<p align="center"><img src="docs/img/banner.en.jpg" alt="bookrr: the inventory of your torrents, where they are and what disappeared from the clients"></p>

<p align="center">
  <a href="https://github.com/TehMaat/bookrr/tags"><img src="https://img.shields.io/github/v/tag/TehMaat/bookrr?sort=semver&label=version" alt="Version"></a>
  <a href="https://github.com/TehMaat/bookrr/actions/workflows/docker.yml"><img src="https://github.com/TehMaat/bookrr/actions/workflows/docker.yml/badge.svg" alt="CI"></a>
  <a href="https://github.com/TehMaat/bookrr/pkgs/container/bookrr"><img src="https://img.shields.io/badge/ghcr.io-bookrr-2563eb?logo=docker&logoColor=white" alt="Docker"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-AGPL--3.0-blue" alt="License AGPL-3.0"></a>
  <a href="docs/en/how-its-made.md"><img src="https://img.shields.io/badge/Full-Vibe%20Coded-8a2be2" alt="Full Vibe Coded"></a>
</p>

> [!NOTE]
> **Full Vibe Coded.** bookrr is written entirely with an AI coding assistant, directed and reviewed by its owner. It is used every day and covered by tests, but read the code before trusting it with your data, and keep a backup of `./data`. [How it's made](docs/en/how-its-made.md).

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/img/screenshot/en/torrents-dark.png">
  <img src="docs/img/screenshot/en/torrents-light.png" alt="The torrents page">
</picture>

<sub>Screenshots with made-up data: every title, release group and user is invented.</sub>

## What it does

The inventory of your torrents: **where they are** (on which qBittorrent client, on which archive disk, who adopted them) and **what disappeared** from the clients. For uploaders on a UNIT3D tracker it also keeps the **history of your releases**, finds the **seasons and films you are missing** and the **best version** of each film, and tells you which releases you can **archive**.

- 📋 **One list** of all the torrents of one or more qBittorrent clients, with search and a **filter on every column**.
- 🧬 **Duplicates**: the same torrent on several clients, where it is still downloading, and removal from one client (with or without the files) from bookrr.
- 🔔 **Removed releases**: when a torrent tagged `Personal Release` disappears from every client, bookrr asks **where you moved it** (disk, adopter, deleted, other). Also through a webhook.
- 💽 **Offline archives**: disks with serial number, model, capacity and location, **SMART data** pasted from `smartctl` or CrystalDiskInfo, and a **QR code** to stick on each disk that opens its list of torrents. Paste the **listing of a disk** (`ls`, `find`, `dir`, `Get-ChildItem`): bookrr finds the torrents on it, checks the sizes, and removes them from the right client and from **Radarr** and **Sonarr**.
- ☁️ **Cloud archives on S3** (Scaleway and compatible services), **read-only**: bookrr recognizes by itself what you moved to the bucket.
- 🤝 **Adopters**: the people who adopted your releases and keep seeding them.
- 📥 **CSV/Excel import** of the torrents already archived.
- 🚀 **Release history** from the UNIT3D tracker (anonymous uploads included) with seeders and completions, linked to the torrents in bookrr; the **hash** of the torrents added without one is found on the tracker.
- 🧩 **Missing seasons and films**: for your series, for the **sagas** of your films (TMDB) and for the **collections** you follow (MDBList), what is missing in your quality, with minimum quality, banned groups and your choices.
- 📺 **Max resolution**: with Prowlarr, the films that exist in a better version than yours.
- 📝 **Release plan**: the films you want to release, with their best existing version; load their .torrent (two for a merge), download it on a client and follow its progress; marked done when you upload them. With [Wayfinderr](https://github.com/TehMaat/wayfinderr) behind a client, the downloaded .torrent goes there as the film's source .torrent, the two of a merge are planned there as a pair (each file held as it arrives), and bookrr drops its copy once the film is released; the film's version (Extended, Director's Cut…) goes with them for the release name.
- 📦 **Archivable releases**: your releases still on a client that others are already seeding.
- 📜 **Logs** page, with one file per day kept in the data folder.
- 🌗 Light and dark theme and six **lightsaber colors** for the logo and the buttons.
- 🌍 In **English and Italian**: the browser's language, or the one chosen at the bottom of the sidebar.
- 🐳 One container of about 9 MB, for **amd64, 386, arm64, armv7 and armv6** (Raspberry Pi included).

### How it fits together

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/img/diagrams/architecture.en-dark.svg">
  <img src="docs/img/diagrams/architecture.en-light.svg" alt="How bookrr connects to qBittorrent, S3, the tracker, TMDB, MDBList, Prowlarr, Radarr and Sonarr">
</picture>

Only the qBittorrent clients are needed: every other service is optional and enables its own pages.

## Screenshots

| | |
|---|---|
| ![Uploads](docs/img/screenshot/en/releases-light.png) **Uploads**: your uploads on the tracker among the torrents, with the best existing version (Max) | ![Missing seasons](docs/img/screenshot/en/missing-series-light.png) **Missing**: the best version of each season against your minimum quality |
| ![Release plan](docs/img/screenshot/en/plan-light.png) **Plan**: the films to release and what Prowlarr found | ![Disk](docs/img/screenshot/en/disk-archives-light.png) **Disk page**: the torrents on a disk, opened by its QR code |
| ![Where did it go](docs/img/screenshot/en/resolve-light.png) **Alerts**: where did the removed release go? | ![Dark theme](docs/img/screenshot/en/torrents-dark.png) **Dark theme** |

More in the [documentation](docs/en/README.md).

## Quick start

1. Download the Compose file and start bookrr:
   ```bash
   mkdir bookrr && cd bookrr
   curl -O https://raw.githubusercontent.com/TehMaat/bookrr/main/docker-compose.yml
   docker compose up -d
   ```
2. Open `http://SERVER-IP:8080`, go to **Clients** and add your qBittorrent clients.
3. Connect the tracker, TMDB, MDBList and Prowlarr from **Settings** (⚙️ at the bottom left), if you use them.

Everything is saved in `./data`. Other ways to install, image tags and updates: [Installation](docs/en/installation.md). Every option: [Configuration](docs/en/configuration.md).

## Documentation

| Guide | |
|---|---|
| [Installation](docs/en/installation.md) | Docker Compose, docker run, image tags and updates, build, without Docker |
| [Configuration](docs/en/configuration.md) | Settings and environment variables |
| [Clients, duplicates and alerts](docs/en/clients-and-alerts.md) | sync, removed releases, moves and adoptions, removal webhook |
| [Archives](docs/en/archives.md) | disks and QR codes, SMART data, S3 buckets, disk listing with Radarr and Sonarr, CSV import |
| [Tracker](docs/en/tracker.md) | hash lookup, release history, archivable releases |
| [Max resolution and release plan](docs/en/prowlarr-and-plan.md) | Prowlarr searches |
| [Missing seasons and films](docs/en/missing.md) | series, sagas, collections, minimum quality, banned groups |
| [Logs](docs/en/logs.md) | log files and the Logs page |
| [API](docs/en/api.md) | the REST API |
| [Development](docs/en/development.md) | build, tests, project structure, demo and screenshots |
| [How it's made](docs/en/how-its-made.md) | Full Vibe Coded, how the work is organized |
| [Changelog](CHANGELOG.md) | what changed in each version |

## How it's made

bookrr is **Full Vibe Coded**: code, tests and documentation are written by an AI coding assistant, directed and reviewed by its owner, one issue and one pull request at a time. Details in [How it's made](docs/en/how-its-made.md).

## License

[AGPL-3.0](LICENSE): you can use, study, change and share bookrr; if you distribute a changed version, or offer it as a service over a network, you share its source code under the same license.
