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

L'inventario dei tuoi torrent: **dove sono** (su quale client qBittorrent, su quale disco d'archivio, chi li ha adottati) e **cosa è sparito** dai client. Per chi carica su un tracker UNIT3D tiene anche lo **storico delle tue release**, trova le **stagioni e i film che ti mancano** e la **versione migliore** di ogni film, e ti dice quali release puoi **archiviare**.

> L'interfaccia è in inglese: in questa documentazione i nomi di pagine, pulsanti e filtri sono scritti come li vedi (es. **Mancanti**, **Impostazioni**).

- 📋 **Un solo elenco** di tutti i torrent di uno o più client qBittorrent, con ricerca e **filtri su ogni colonna**.
- 🧬 **Duplicati**: lo stesso torrent su più client, dove è ancora in download, e la rimozione da un client (con o senza i file) da bookrr.
- 🔔 **Release rimosse**: quando un torrent con il tag `Personal Release` sparisce da tutti i client, bookrr ti chiede **dove l'hai spostato** (disco, adottatore, eliminato, altro). Anche via webhook.
- 💽 **Archivi offline**: dischi con numero di serie, modello, capacità e posizione, **dati SMART** incollati da `smartctl` o CrystalDiskInfo e un **Codice QR** da attaccare a ogni disco che apre l'elenco dei suoi torrent. Incolla il **listing di un disco** (`ls`, `find`, `dir`, `Get-ChildItem`): bookrr trova i torrent che ci sono, controlla le dimensioni e li toglie dal client giusto e da **Radarr** e **Sonarr**.
- ☁️ **Archivi su cloud S3** (Scaleway e servizi compatibili), in **sola lettura**: bookrr riconosce da solo cosa hai spostato nel bucket.
- 🤝 **Adottatori**: le persone che hanno adottato le tue release e continuano a condividerle.
- 📥 **Import da CSV/Excel** dei torrent già archiviati.
- 🚀 **Storico release** dal tracker UNIT3D (anche gli upload anonimi) con seeder e completati, collegato ai torrent di bookrr; l'**hash** dei torrent aggiunti senza viene cercato sul tracker.
- 🧩 **Stagioni e film mancanti**: per le tue serie, per le **saghe** dei tuoi film (TMDB) e per le **collezioni** che segui (MDBList), cosa manca nella tua qualità, con qualità minima, gruppi bannati e le tue scelte.
- 📺 **Risoluzione massima**: con Prowlarr, i film che esistono in una versione migliore della tua.
- 📝 **Piano release**: i film che vuoi rilasciare, con la versione migliore che esiste; carichi il loro .torrent (due per un merge), lo scarichi su un client e ne segui l'avanzamento; segnati come fatti quando li carichi. Con [Wayfinderr](https://github.com/TehMaat/wayfinderr) dietro un client, il .torrent scaricato va lì come .torrent sorgente del film, i due di un merge vengono pianificati lì come coppia (ogni file trattenuto appena arriva), e bookrr cancella la sua copia quando il film è rilasciato; la versione del film (Extended, Director's Cut…) va con loro per il nome della release.
- 📦 **Release archiviabili**: le tue release ancora su un client che altri stanno già seminando.
- 📜 Pagina dei **log**, con un file al giorno conservato nella cartella dati.
- 🌗 Tema chiaro e scuro e sei **colori di spada laser** per il logo e i pulsanti.
- 🌍 In **italiano e inglese**: la lingua del browser, o quella scelta in fondo alla barra laterale.
- 🐳 Un solo container di circa 9 MB, per **amd64, 386, arm64, armv7 e armv6** (Raspberry Pi compreso).

### Come si collega

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/img/diagrams/architecture.it-dark.svg">
  <img src="docs/img/diagrams/architecture.it-light.svg" alt="Come bookrr si collega a qBittorrent, S3, tracker, TMDB, MDBList, Prowlarr, Radarr e Sonarr">
</picture>

Servono solo i client qBittorrent: ogni altro servizio è facoltativo e attiva le sue pagine.

## Screenshot

| | |
|---|---|
| ![Upload](docs/img/screenshot/it/releases-light.png) **Uploads**: i tuoi upload sul tracker tra i torrent, con la versione migliore che esiste (Max) | ![Stagioni mancanti](docs/img/screenshot/it/missing-series-light.png) **Mancanti**: la versione migliore di ogni stagione rispetto alla tua qualità minima |
| ![Piano release](docs/img/screenshot/it/plan-light.png) **Piano**: i film da rilasciare e cosa ha trovato Prowlarr | ![Disco](docs/img/screenshot/it/disk-archives-light.png) **Pagina del disco**: i torrent su un disco, aperta dal suo QR code |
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
3. Collega tracker, TMDB, MDBList e Prowlarr da **Impostazioni** (⚙️ in basso a sinistra), se li usi.

Tutto viene salvato in `./data`. Gli altri modi di installarlo, i tag dell'immagine e gli aggiornamenti: [Installazione](docs/it/installation.md). Tutte le opzioni: [Configurazione](docs/it/configuration.md).

## Documentazione

| Guida | |
|---|---|
| [Installazione](docs/it/installation.md) | Docker Compose, docker run, tag dell'immagine e aggiornamenti, compilazione, senza Docker |
| [Configurazione](docs/it/configuration.md) | Settings e variabili d'ambiente |
| [Client, duplicati e segnalazioni](docs/it/clients-and-alerts.md) | sincronizzazione, release rimosse, spostamenti e adozioni, webhook di rimozione |
| [Archivi](docs/it/archives.md) | dischi e QR code, dati SMART, bucket S3, listing di un disco con Radarr e Sonarr, import CSV |
| [Tracker](docs/it/tracker.md) | ricerca degli hash, storico release, release archiviabili |
| [Risoluzione massima e piano release](docs/it/prowlarr-and-plan.md) | ricerche con Prowlarr |
| [Stagioni e film mancanti](docs/it/missing.md) | serie, saghe, collezioni, qualità minima, gruppi bannati |
| [Log](docs/it/logs.md) | file di log e pagina Logs |
| [API](docs/it/api.md) | l'API REST |
| [Sviluppo](docs/it/development.md) | compilazione, test, struttura del progetto, demo e screenshot |
| [Come è fatto](docs/it/how-its-made.md) | Full Vibe Coded, come è organizzato il lavoro |
| [Changelog](CHANGELOG.md) | cosa cambia in ogni versione (in inglese) |

## Come è fatto

bookrr è **Full Vibe Coded**: codice, test e documentazione li scrive un assistente di programmazione basato sull'AI, guidato e rivisto dal proprietario, una issue e una pull request alla volta. I dettagli in [Come è fatto](docs/it/how-its-made.md).

## Licenza

[AGPL-3.0](LICENSE): puoi usare, studiare, modificare e condividere bookrr; se distribuisci una versione modificata, o la offri come servizio in rete, ne condividi il codice con la stessa licenza.
