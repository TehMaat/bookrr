<p align="center"><img src="../img/logo.svg" alt="bookrr logo" width="96"></p>

<h1 align="center">bookrr documentation</h1>

> [!IMPORTANT]
> **Full Vibe Coded.** Every line of bookrr, its code, its tests and this documentation, was written by an AI coding assistant, under the direction of its owner. Read the code before trusting it with your data, and keep a backup of `./data`.

<p align="center"><b>English</b> · <a href="../it/README.md">Italiano</a> · <a href="../../README.md">Back to the README</a></p>

The guides:

| Guide | |
|---|---|
| [Installation](installation.md) | Docker Compose, docker run, image tags and updates, build, without Docker |
| [Configuration](configuration.md) | Settings and environment variables |
| [Clients, duplicates and alerts](clients-and-alerts.md) | sync, duplicates, removed releases, moves and adoptions, adopters, removal webhook |
| [Archives](archives.md) | disks and QR codes, SMART data, cloud archives on S3, reading a disk listing (with Radarr and Sonarr), CSV import |
| [Tracker](tracker.md) | hash lookup on UNIT3D, release history, archivable releases |
| [Max resolution and release plan](prowlarr-and-plan.md) | the best existing version of your films, with Prowlarr, and the films to release |
| [Missing seasons and films](missing.md) | series, sagas, collections, views, minimum quality, choices, banned groups |
| [Logs](logs.md) | log files and the Logs page |
| [API](api.md) | the REST API |
| [Development](development.md) | build, tests, demo and screenshots, project structure, versions |
| [How it's made](how-its-made.md) | Full Vibe Coded, how the work is organized |

## The interface

The menu on the left has a page for each part of bookrr; the counters at the top of a page filter its list. On **Torrents**, besides *Total*, they are the torrents with something to do (*Duplicates*, *To locate*, *Dead*, *Archivable*, *Upgradable*) and show only when there are some; where a torrent is, or its status, you filter from the **Location** column (also *Any client*, *Any disk*, *Any adopter*) and the **Status** column. ⚙️ at the bottom left opens **Settings**, 🎨 picks the color of the logo and the buttons (a lightsaber color, remembered by the browser), ☀️ the light, dark or system theme.

<p align="center">
  <img src="../img/logo/bookrr-viola.svg" alt="Purple" width="48">
  <img src="../img/logo/bookrr-blu.svg" alt="Blue" width="48">
  <img src="../img/logo/bookrr-verde.svg" alt="Green" width="48">
  <img src="../img/logo/bookrr-giallo.svg" alt="Yellow" width="48">
  <img src="../img/logo/bookrr-rosso.svg" alt="Red" width="48">
  <img src="../img/logo/bookrr-darksaber.svg" alt="Black" width="48">
</p>

![Settings](../img/screenshot/en/settings-light.png)
