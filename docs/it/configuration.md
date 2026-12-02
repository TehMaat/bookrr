# Configurazione

[Documentazione](README.md) · [English](../en/configuration.md)

Quasi tutte le opzioni si impostano da **Impostazioni** nell'interfaccia e si applicano subito, senza riavviare; ogni scheda ha un pulsante **Test** per verificare indirizzo e chiave prima di salvare. Un'opzione impostata come variabile d'ambiente (vedi [`docker-compose.yml`](../../docker-compose.yml)) **ha la precedenza**: in Settings compare bloccata. Indirizzo, cartella dati, login e token del webhook sono solo variabili d'ambiente.

| Variabile | Default | Descrizione |
|---|---|---|
| `BOOKRR_SYNC_INTERVAL` | `5m` | Ogni quanto leggere i client (minimo `30s`). |
| `BOOKRR_RELEASE_TAG` | `Personal Release` | Il tag qBittorrent che identifica le tue release (maiuscole/minuscole indifferenti). |
| `BOOKRR_S3_SCAN_INTERVAL` | `1h` | Ogni quanto leggere i bucket S3 degli archivi cloud (minimo `1m`). |
| `BOOKRR_UNIT3D_URL` / `BOOKRR_UNIT3D_API_KEY` | — | Indirizzo del tracker UNIT3D (es. `https://tracker.example`) e la tua API key: ricerca degli hash e storico release. |
| `BOOKRR_UNIT3D_RELEASES_INTERVAL` | `6h` | Ogni quanto rileggere i tuoi upload (minimo `15m`). |
| `BOOKRR_TMDB_API_KEY` | — | Chiave API (v3) o token di lettura (v4) di [TMDB](https://www.themoviedb.org/settings/api): con il tracker, stagioni mancanti e film delle saghe; da sola basta per aggiungere film al piano. |
| `BOOKRR_MDBLIST_API_KEY` | — | Chiave API di [MDBList](https://mdblist.com) (gratuita, nelle preferenze del tuo account): con il tracker e TMDB, le collezioni. |
| `BOOKRR_MISSING_CHECK_AT` | `04:00` | Ora del controllo notturno dei mancanti (ora locale, vedi `TZ`). |
| `BOOKRR_PROWLARR_URL` / `BOOKRR_PROWLARR_API_KEY` | — | Indirizzo di [Prowlarr](https://prowlarr.com) (es. `http://prowlarr:9696`) e la sua API key (Settings → General): con il tracker, risoluzione massima e ricerche del piano. |
| `BOOKRR_PROWLARR_RECHECK` | `7d` | Ogni quanto cercare di nuovo ogni film (minimo `1d`; anche in ore, es. `36h`). |
| `BOOKRR_RADARR_URL` / `BOOKRR_RADARR_API_KEY` | — | Indirizzo di [Radarr](https://radarr.video) (es. `http://radarr:7878`) e la sua API key: i film archiviati dal listing di un disco vengono eliminati lì. |
| `BOOKRR_RADARR_LINK_URL` / `BOOKRR_SONARR_LINK_URL` | — | Il loro indirizzo nel browser, per i link a film e serie, quando quello sopra funziona solo per bookrr (es. `http://192.168.1.10:7878`). |
| `BOOKRR_SONARR_URL` / `BOOKRR_SONARR_API_KEY` | — | Indirizzo di [Sonarr](https://sonarr.tv) (es. `http://sonarr:8989`) e la sua API key: gli episodi archiviati dal listing di un disco vengono eliminati lì. |
| `BOOKRR_LOG_RETENTION` | `30d` | Per quanti giorni tenere i file di log (minimo `1d`, `0` = per sempre). |
| `BOOKRR_LOG_MAX_SIZE` | `50MB` | Dimensione massima di un file di log; oltre, il giorno prosegue in un file nuovo (minimo `1MB`, `0` = senza limite). |
| `BOOKRR_LOG_LEVEL` | `info` | Livello minimo scritto: `debug`, `info`, `warn` o `error`. |
| `BOOKRR_AUTH_USER` / `BOOKRR_AUTH_PASSWORD` | — | *Solo ambiente.* Se impostati, interfaccia e API chiedono il login (HTTP Basic). |
| `BOOKRR_WEBHOOK_TOKEN` | — | *Solo ambiente.* Se impostato, il webhook richiede il token (`?token=…`, header `X-Bookrr-Token` o `Authorization: Bearer …`). |
| `BOOKRR_LISTEN` | `:8080` | *Solo ambiente.* Indirizzo di ascolto. |
| `BOOKRR_DATA_DIR` | `/data` | *Solo ambiente.* Cartella del database e dei log. |
| `TZ` | — | Fuso orario dei log, del cambio di giorno e del controllo notturno (es. `Europe/Rome`). |

> [!WARNING]
> Le password dei client qBittorrent e le chiavi dei bucket S3 e dei servizi sono salvate in chiaro nel database in `./data`: proteggi quella cartella. Se bookrr è raggiungibile da fuori della tua rete, imposta un login e un token per il webhook.
