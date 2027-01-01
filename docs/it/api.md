# API

[Documentazione](README.md) · [English](../en/api.md)

Tutto ciò che fa l'interfaccia è disponibile come API REST in JSON sotto `/api`, protetta dallo stesso [login](configuration.md#login) dell'interfaccia: l'interfaccia usa il suo cookie di sessione, gli script mandano lo stesso utente e la stessa password in HTTP Basic (`curl -u admin:password …`). Senza login risponde `401` (`{"error": "login required"}`), senza chiedere la password con `WWW-Authenticate`: va mandata a ogni richiesta. `GET /api/health` e il webhook non chiedono il login. Gli errori rispondono `{"error": "…"}` con uno stato 4xx o 5xx. Le rotte sono in [`internal/api/server.go`](../../internal/api/server.go).

| Area | Rotte |
|---|---|
| Info e sincronizzazione | `GET /api/info`, `GET /api/sync`, `POST /api/sync` (legge subito i client) |
| Torrent | `GET`/`POST /api/torrents`, `POST /api/torrents/import` (`{"items": […], "dryRun": true}`), `PATCH`/`DELETE /api/torrents/{hash}`, `POST /api/torrents/{hash}/archives`, `POST /api/torrents/{hash}/adoptions`, `DELETE /api/torrents/{hash}/locations/{clientId}?deleteFiles=1`, `POST /api/torrents/never-archive` |
| Tracker | `POST /api/torrents/{hash}/lookup-hash`, `GET /api/torrents/{hash}/tracker-candidates?q=…`, `POST /api/torrents/{hash}/tracker-match`, `GET /api/torrents/{hash}/torrent-file` |
| Release | `GET /api/releases`, `POST /api/releases/sync`, `POST /api/releases/add` (`{"ids": [123]}` o `{"all": true}`), `POST /api/releases/unflag` (`{"hashes": ["…"]}` o `{"all": true}`) |
| Segnalazioni | `GET /api/alerts?open=1`, `POST /api/alerts/{id}/resolve`, `POST /api/alerts/resolve` (più di una insieme) |
| Dischi | `GET`/`POST /api/disks`, `PUT`/`DELETE /api/disks/{id}`, `POST /api/disks/smart`, `POST /api/disks/test-s3`, `POST /api/disks/{id}/scan`, `GET /api/disks/{id}/bucket-entries`, `POST /api/disks/{id}/listing` (`{"listing": "…", "prefix": "Films"}`: cosa c'è sul disco, senza cambiare nulla), `POST /api/disks/{id}/listing/apply` (lo stesso più `"items": [{"hash": "…", "clients": true, "radarr": true, "sonarr": true, "radarrId": 0}]` e `"deleteFiles": false`), `GET /api/radarr/movies?q=…` (film di Radarr per titolo) |
| Archivi e adozioni | `PUT`/`DELETE /api/archives/{id}`, `DELETE /api/adoptions/{id}` |
| Adottatori | `GET`/`POST /api/adopters`, `PUT`/`DELETE /api/adopters/{id}` |
| Client | `GET`/`POST /api/clients`, `PUT`/`DELETE /api/clients/{id}`, `POST /api/clients/test` |
| Log | vedi [Log](logs.md) |
| Impostazioni | `GET`/`PUT /api/settings` (soglie delle archiviabili, `archiveMinSeeders`, `archiveMinCompleted`, `archiveDays`, e l'indirizzo usato dai QR code, `publicUrl`) |
| Configurazione | `GET /api/config` (le opzioni, senza le chiavi), `PUT /api/config` con `{"values": {"BOOKRR_UNIT3D_URL": "https://…", "BOOKRR_UNIT3D_API_KEY": null}}` (`null` lascia il valore com'è, `""` torna al default), `POST /api/config/test` con `{"service": "unit3d" \| "radarr" \| "sonarr" \| "scrob" \| "yamtrack", "values": {…}}` |
| Liste degli archiviati | `GET /api/film-lists` (stato), con `scrob` o `yamtrack`: `GET /api/film-lists/scrob/preview` (cosa cambierebbe, senza scrivere nulla), `POST /api/film-lists/scrob/sync` (conferma la lista, la prima volta, e la aggiorna subito; `{"seasons": true}` aggiunge le stagioni a una lista avviata con i soli film), `DELETE /api/film-lists/scrob` (ferma: la lista nel programma resta), vedi [Film e stagioni archiviati in Scrob e Yamtrack](archives.md#film-e-stagioni-archiviati-in-scrob-e-yamtrack). L'id TMDB di un film o di una serie: `PATCH /api/torrents/{hash}` con `{"tmdbId": 123}` (`0` = quello dell'upload) |
| Webhook | `POST /api/webhook/qbit`, vedi [Client e segnalazioni](clients-and-alerts.md#webhook-di-rimozione) |

Ogni torrent e ogni release hanno il campo `archivable` (`null` se non è su un client), con `neverArchive` per quelli da non archiviare.

## `GET /api/releases` per Wayfinderr

Qui Wayfinderr fino alla 0.70 leggeva i tuoi caricamenti sul tracker, per sapere quali film del suo piano sono fatti (dalla 0.71 li legge dal tracker). Questi campi restano, per lui e per gli script: uno sparisce o cambia nome solo con una nota sotto *Upgrade notes* nel [changelog](../../CHANGELOG.md).

| Campo | Significato |
|---|---|
| `enabled` | se il tracker è configurato (`BOOKRR_UNIT3D_URL`) |
| `syncedAt` | quando sono stati letti i caricamenti l'ultima volta, `null` mai |
| `releases[]` | i tuoi caricamenti: `id`, `name`, `category`, `type`, `resolution`, `tmdbId`, `imdbId`, `tvdbId` (`0` nessuno), `personalRelease`, `createdAt`, `detailsLink`, `removedAt` (`null` finché è sul tracker) |

Gli altri campi della risposta (`state`, `notOnTracker`, lo stato e `archivable` di ogni release) servono all'interfaccia e possono cambiare. Con un login impostato, Wayfinderr manda lo stesso utente e la stessa password (HTTP Basic).
