<p align="right"><a href="README.md">English</a> · <b>Italiano</b></p>

<p align="center"><img src="docs/img/banner.it.jpg" alt="bookrr: l'inventario dei tuoi torrent, dove sono e cosa è sparito dai client"></p>

<p align="center">
  <a href="https://github.com/TehMaat/bookrr/tags"><img src="https://img.shields.io/github/v/tag/TehMaat/bookrr?sort=semver&label=version" alt="Version"></a>
  <a href="https://github.com/TehMaat/bookrr/actions/workflows/docker.yml"><img src="https://github.com/TehMaat/bookrr/actions/workflows/docker.yml/badge.svg" alt="CI"></a>
  <a href="https://github.com/TehMaat/bookrr/pkgs/container/bookrr"><img src="https://img.shields.io/badge/ghcr.io-bookrr-2563eb?logo=docker&logoColor=white" alt="Docker"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-AGPL--3.0-blue" alt="License AGPL-3.0"></a>
  <a href="docs/it/how-its-made.md"><img src="https://img.shields.io/badge/Full-Vibe%20Coded-8a2be2" alt="Full Vibe Coded"></a>
</p>

> [!NOTE]
> **Full Vibe Coded.** bookrr è scritto interamente con un assistente di programmazione basato sull'AI, guidato e rivisto dal suo proprietario. È usato ogni giorno ed è coperto da test, ma leggi il codice prima di affidargli i tuoi dati e tieni un backup di `./data`. [Come è fatto](docs/it/how-its-made.md).

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/img/screenshot/it/torrents-dark.png">
  <img src="docs/img/screenshot/it/torrents-light.png" alt="La pagina dei torrent">
</picture>

<sub>Screenshot con dati inventati: titoli, gruppi di release e utenti non esistono. L'interfaccia è in inglese.</sub>

## Cosa fa

L'inventario dei tuoi torrent: **dove sono** (su quale client qBittorrent, su quale disco d'archivio, chi li ha adottati) e **cosa è sparito** dai client. Per chi carica su un tracker UNIT3D tiene anche lo **storico delle tue release** e ti dice quali release puoi **archiviare**.

> L'interfaccia è in inglese: in questa documentazione i nomi di pagine, pulsanti e filtri sono scritti come li vedi (es. **Dischi**, **Impostazioni**).

- 📋 **Un solo elenco** di tutti i torrent di uno o più client qBittorrent, con ricerca e **filtri su ogni colonna**.
- 🧬 **Duplicati**: lo stesso torrent su più client, dove è ancora in download, e la rimozione da un client (con o senza i file) da bookrr.
- 🔔 **Release rimosse**: quando un torrent con il tag `Personal Release` sparisce da tutti i client, bookrr ti chiede **dove l'hai spostato** (disco, adottatore, eliminato, altro). Anche via webhook.
- 💽 **Archivi offline**: dischi con numero di serie, modello, capacità e posizione, **dati SMART** incollati da `smartctl` o CrystalDiskInfo e un **Codice QR** da attaccare a ogni disco che apre l'elenco dei suoi torrent. Incolla il **listing di un disco** (`ls`, `find`, `dir`, `Get-ChildItem`): bookrr trova i torrent che ci sono, controlla le dimensioni e li toglie dal client giusto e da **Radarr** e **Sonarr**.
- ☁️ **Archivi su cloud S3** (Scaleway e servizi compatibili), in **sola lettura**: bookrr riconosce da solo cosa hai spostato nel bucket.
- 🎬 **Film e stagioni archiviati in [Scrob](https://github.com/ellite/scrob) e [Yamtrack](https://github.com/FuzzyGrim/Yamtrack)**: una lista con i film e le singole stagioni che hai sui dischi, che si tiene aggiornata da sola. Prima vedi l'anteprima, e non parte nulla finché non confermi.
- 🤝 **Adottatori**: le persone che hanno adottato le tue release e continuano a condividerle.
- 📥 **Import da CSV/Excel** dei torrent già archiviati.
- 🚀 **Storico release** dal tracker UNIT3D (anche gli upload anonimi) con seeder e completati, collegato ai torrent di bookrr; l'**hash** dei torrent aggiunti senza viene cercato sul tracker.
- 📦 **Release archiviabili**: le tue release ancora su un client che altri stanno già seminando.
- 🧭 **Spostati in [Wayfinderr](https://github.com/TehMaat/wayfinderr)**: le stagioni e i film mancanti, la versione migliore di ogni film (Max) e il piano release sono passati lì con bookrr 1.0; da Wayfinderr 0.71 legge i tuoi upload dal tracker ([Spostati in Wayfinderr](docs/it/missing.md)).
- 📜 Pagina dei **log**, con un file al giorno conservato nella cartella dati.
- 🌗 Tema chiaro e scuro e sei **colori di spada laser** per il logo e i pulsanti.
- 🌍 In **italiano e inglese**: la lingua del browser, o quella scelta in fondo alla barra laterale.
- 🐳 Un solo container di circa 9 MB, per **amd64, 386, arm64, armv7 e armv6** (Raspberry Pi compreso).

### Come si collega

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/img/diagrams/architecture.it-dark.svg">
  <img src="docs/img/diagrams/architecture.it-light.svg" alt="Come bookrr si collega a qBittorrent, S3, tracker, Radarr, Sonarr, Scrob e Yamtrack">
</picture>

Servono solo i client qBittorrent: ogni altro servizio è facoltativo e attiva le sue pagine.

## Screenshot

| | |
|---|---|
| ![Upload](docs/img/screenshot/it/releases-light.png) **Uploads**: i tuoi upload sul tracker tra i torrent | ![Listing di un disco](docs/img/screenshot/it/disk-listing-light.png) **Listing di un disco**: i torrent trovati su un disco, da togliere dai client |
| ![Dettagli del torrent](docs/img/screenshot/it/torrent-details-light.png) **Dettagli**: dove sta un torrent e il suo upload sul tracker | ![Disco](docs/img/screenshot/it/disk-archives-light.png) **Pagina del disco**: i torrent su un disco, aperta dal suo QR code |
| ![Dove è finito](docs/img/screenshot/it/resolve-light.png) **Avvisi**: dove è finita la release rimossa? | ![Tema scuro](docs/img/screenshot/it/torrents-dark.png) **Tema scuro** |

Altri nella [documentazione](docs/it/README.md).

## Avvio rapido

1. Scarica il file Compose e avvia bookrr:
   ```bash
   mkdir bookrr && cd bookrr
   curl -O https://raw.githubusercontent.com/TehMaat/bookrr/main/docker-compose.yml
   docker compose up -d
   ```
2. Apri `http://IP-DEL-SERVER:8080`, vai in **Client** e aggiungi i tuoi client qBittorrent.
3. Collega tracker, Radarr, Sonarr, Scrob e Yamtrack da **Impostazioni** (⚙️ in basso a sinistra), se li usi.

Tutto viene salvato in `./data`. Gli altri modi di installarlo, i tag dell'immagine e gli aggiornamenti: [Installazione](docs/it/installation.md). Tutte le opzioni: [Configurazione](docs/it/configuration.md).

## Documentazione

| Guida | |
|---|---|
| [Installazione](docs/it/installation.md) | Docker Compose, docker run, tag dell'immagine e aggiornamenti, compilazione, senza Docker |
| [Configurazione](docs/it/configuration.md) | Settings e variabili d'ambiente |
| [Client, duplicati e segnalazioni](docs/it/clients-and-alerts.md) | sincronizzazione, release rimosse, spostamenti e adozioni, webhook di rimozione |
| [Archivi](docs/it/archives.md) | dischi e QR code, dati SMART, bucket S3, listing di un disco con Radarr e Sonarr, film e stagioni archiviati in Scrob e Yamtrack, import CSV |
| [Tracker](docs/it/tracker.md) | ricerca degli hash, storico release, release archiviabili |
| [Spostati in Wayfinderr](docs/it/missing.md) | stagioni e film mancanti, risoluzione massima, piano release |
| [Log](docs/it/logs.md) | file di log e pagina Logs |
| [API](docs/it/api.md) | l'API REST |
| [Sviluppo](docs/it/development.md) | compilazione, test, struttura del progetto, demo e screenshot |
| [Come è fatto](docs/it/how-its-made.md) | Full Vibe Coded, come è organizzato il lavoro |
| [Changelog](CHANGELOG.md) | cosa cambia in ogni versione (in inglese) |

## Come è fatto

bookrr è **Full Vibe Coded**: codice, test e documentazione li scrive un assistente di programmazione basato sull'AI, guidato e rivisto dal proprietario, una issue e una pull request alla volta. I dettagli in [Come è fatto](docs/it/how-its-made.md).

## Licenza

[AGPL-3.0](LICENSE): puoi usare, studiare, modificare e condividere bookrr; se distribuisci una versione modificata, o la offri come servizio in rete, ne condividi il codice con la stessa licenza.
