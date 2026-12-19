# API

[Documentazione](README.md) · [English](../en/api.md)

Tutto ciò che fa l'interfaccia è disponibile come API REST in JSON sotto `/api`, protetta dallo stesso login dell'interfaccia (`BOOKRR_AUTH_USER` / `BOOKRR_AUTH_PASSWORD`, HTTP Basic). Gli errori rispondono `{"error": "…"}` con uno stato 4xx o 5xx. Le rotte sono in [`internal/api/server.go`](../../internal/api/server.go).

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
| Client | `GET`/`POST /api/clients`, `PUT`/`DELETE /api/clients/{id}` (con `wayfinderrUrl` e `wayfinderrApiKey`), `POST /api/clients/test` (prova anche il suo Wayfinderr) |
| Mancanti | vedi [Stagioni e film mancanti](missing.md#quando-gira) |
| Piano | vedi [Piano release](prowlarr-and-plan.md#piano-release) |
| Log | vedi [Log](logs.md) |
| Impostazioni | `GET`/`PUT /api/settings` (soglie delle archiviabili, `archiveMinSeeders`, `archiveMinCompleted`, `archiveDays`, e l'indirizzo usato dai QR code, `publicUrl`; `planMoved` qui si legge soltanto) |
| Spostamento su Wayfinderr | `GET /api/export/plan` (piano e film mancanti in un file JSON), `PUT /api/settings/plan-moved` con `{"moved": true}` o `{"moved": false}`, vedi [sotto](#spostamento-su-wayfinderr) |
| Configurazione | `GET /api/config` (le opzioni, senza le chiavi), `PUT /api/config` con `{"values": {"BOOKRR_UNIT3D_URL": "https://…", "BOOKRR_UNIT3D_API_KEY": null}}` (`null` lascia il valore com'è, `""` torna al default), `POST /api/config/test` con `{"service": "unit3d" \| "tmdb" \| "mdblist" \| "prowlarr" \| "radarr" \| "sonarr", "values": {…}}` |
| Webhook | `POST /api/webhook/qbit`, vedi [Client e segnalazioni](clients-and-alerts.md#webhook-di-rimozione) |

Ogni torrent e ogni release hanno il campo `archivable` (`null` se non è su un client), con `neverArchive` per quelli da non archiviare.

## Spostamento su Wayfinderr

Il piano release e i film mancanti stanno passando a [Wayfinderr](https://github.com/TehMaat/wayfinderr). Fino ad allora bookrr aiuta il passaggio:

- **`GET /api/export/plan`** li scarica in JSON: `format` (oggi `1`, cresce quando un campo sparisce o cambia nome), `exportedAt`, `bookrrVersion`, `tables` (ogni riga di `release_plan`, `plan_torrents`, `plan_merges`, `gap_groups`, `gap_marks`, `gap_lists` e `best_resolutions`, per nome di colonna; i file `.torrent` in base64), `settings` (le opzioni dei mancanti e il client predefinito del piano) e `clients` (solo `id` e `name`). Nessun indirizzo, password o chiave API.
- **`PUT /api/settings/plan-moved`** (*Piano spostato* in Impostazioni → Piano): acceso, piano e mancanti si fermano (niente controllo notturno, niente ricerche su Prowlarr, niente film fatti scaricati o completati, niente invii a Wayfinderr) e ogni modifica di `/api/plan…` e `/api/missing/…` risponde `409`. Leggere funziona ancora. Spento, ripartono.

### `GET /api/releases` per Wayfinderr

Qui Wayfinderr legge i tuoi caricamenti sul tracker, per sapere quali film del suo piano sono fatti. Questi campi restano: uno sparisce o cambia nome solo con una nota sotto *Upgrade notes* nel [changelog](../../CHANGELOG.md).

| Campo | Significato |
|---|---|
| `enabled` | se il tracker è configurato (`BOOKRR_UNIT3D_URL`) |
| `syncedAt` | quando sono stati letti i caricamenti l'ultima volta, `null` mai |
| `releases[]` | i tuoi caricamenti: `id`, `name`, `category`, `type`, `resolution`, `tmdbId`, `imdbId`, `tvdbId` (`0` nessuno), `personalRelease`, `createdAt`, `detailsLink`, `removedAt` (`null` finché è sul tracker) |

Gli altri campi della risposta (`state`, `notOnTracker`, `best`, lo stato e `archivable` di ogni release) servono all'interfaccia e possono cambiare. Con `BOOKRR_AUTH_USER` impostato, Wayfinderr manda lo stesso utente e la stessa password (HTTP Basic).
