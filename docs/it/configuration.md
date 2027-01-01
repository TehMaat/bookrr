# Configurazione

[Documentazione](README.md) · [English](../en/configuration.md)

Quasi tutte le opzioni si impostano da **Impostazioni** nell'interfaccia e si applicano subito, senza riavviare; ogni scheda ha un pulsante **Test** per verificare indirizzo e chiave prima di salvare. Un'opzione impostata come variabile d'ambiente (vedi [`docker-compose.yml`](../../docker-compose.yml)) **ha la precedenza**: in Settings compare bloccata. Indirizzo, cartella dati e token del webhook sono solo variabili d'ambiente; il login si imposta in **Impostazioni → Accesso**, da riga di comando o con l'ambiente (vedi [Login](#login)).

| Variabile | Default | Descrizione |
|---|---|---|
| `BOOKRR_SYNC_INTERVAL` | `5m` | Ogni quanto leggere i client (minimo `30s`). |
| `BOOKRR_RELEASE_TAG` | `Personal Release` | Il tag qBittorrent che identifica le tue release (maiuscole/minuscole indifferenti). |
| `BOOKRR_S3_SCAN_INTERVAL` | `1h` | Ogni quanto leggere i bucket S3 degli archivi cloud (minimo `1m`). |
| `BOOKRR_UNIT3D_URL` / `BOOKRR_UNIT3D_API_KEY` | — | Indirizzo del tracker UNIT3D (es. `https://tracker.example`) e la tua API key: ricerca degli hash e storico release. |
| `BOOKRR_UNIT3D_RELEASES_INTERVAL` | `6h` | Ogni quanto rileggere i tuoi upload (minimo `15m`). |
| `BOOKRR_RADARR_URL` / `BOOKRR_RADARR_API_KEY` | — | Indirizzo di [Radarr](https://radarr.video) (es. `http://radarr:7878`) e la sua API key: i film archiviati dal listing di un disco vengono eliminati lì. |
| `BOOKRR_RADARR_LINK_URL` / `BOOKRR_SONARR_LINK_URL` | — | Il loro indirizzo nel browser, per i link a film e serie, quando quello sopra funziona solo per bookrr (es. `http://192.168.1.10:7878`). |
| `BOOKRR_SONARR_URL` / `BOOKRR_SONARR_API_KEY` | — | Indirizzo di [Sonarr](https://sonarr.tv) (es. `http://sonarr:8989`) e la sua API key: gli episodi archiviati dal listing di un disco vengono eliminati lì. |
| `BOOKRR_SCROB_URL` / `BOOKRR_SCROB_API_KEY` | — | Indirizzo di [Scrob](https://github.com/ellite/scrob) (es. `http://scrob:7330`) e la sua API key: i [film e le stagioni archiviati](archives.md#film-e-stagioni-archiviati-in-scrob-e-yamtrack) vengono tenuti in una lista lì, dopo la tua conferma nelle Impostazioni. |
| `BOOKRR_YAMTRACK_URL` / `BOOKRR_YAMTRACK_API_KEY` | — | Indirizzo di [Yamtrack](https://github.com/FuzzyGrim/Yamtrack) (es. `http://yamtrack:8000`) e il tuo token: la stessa lista lì. In Yamtrack serve `API_ENABLED=True`. |
| `BOOKRR_YAMTRACK_PLANNING` | `false` | Con `true`, i film e le stagioni archiviati che Yamtrack non conosce vengono prima aggiunti ai tuoi come *Planning*; altrimenti vengono saltati. |
| `BOOKRR_ARCHIVED_LIST` | `Archiviati` | Nome della lista, in Scrob e in Yamtrack. |
| `BOOKRR_LOG_RETENTION` | `30d` | Per quanti giorni tenere i file di log (minimo `1d`, `0` = per sempre). |
| `BOOKRR_LOG_MAX_SIZE` | `50MB` | Dimensione massima di un file di log; oltre, il giorno prosegue in un file nuovo (minimo `1MB`, `0` = senza limite). |
| `BOOKRR_LOG_LEVEL` | `info` | Livello minimo scritto: `debug`, `info`, `warn` o `error`. |
| `BOOKRR_AUTH_USER` / `BOOKRR_AUTH_PASSWORD` | — | Il login, impostato qui invece che nell'interfaccia (vedi [Login](#login)): ha la precedenza su quello salvato. |
| `BOOKRR_AUTH_PASSWORD_HASH` | — | Al posto di `BOOKRR_AUTH_PASSWORD`: l'hash della password, fatto con `bookrr user hash`, così il compose non contiene la password. In `docker-compose.yml` scrivi ogni `$` dell'hash come `$$`. |
| `BOOKRR_WEBHOOK_TOKEN` | — | *Solo ambiente.* Se impostato, il webhook richiede il token (`?token=…`, header `X-Bookrr-Token` o `Authorization: Bearer …`). |
| `BOOKRR_LISTEN` | `:8080` | *Solo ambiente.* Indirizzo di ascolto. |
| `BOOKRR_DATA_DIR` | `/data` | *Solo ambiente.* Cartella del database e dei log. |
| `TZ` | — | Fuso orario dei log e del cambio di giorno (es. `Europe/Rome`). |

Da bookrr 1.0 queste variabili **non servono più**, perché i film mancanti e il piano release sono passati a [Wayfinderr](missing.md): `BOOKRR_TMDB_API_KEY`, `BOOKRR_MDBLIST_API_KEY`, `BOOKRR_MISSING_CHECK_AT`, `BOOKRR_PROWLARR_URL`, `BOOKRR_PROWLARR_API_KEY`, `BOOKRR_PROWLARR_RECHECK`. Se una è ancora impostata, bookrr la ignora e all'avvio scrive un avviso nei log: toglila.

> [!WARNING]
> Le password dei client qBittorrent e le chiavi dei bucket S3 e dei servizi sono salvate in chiaro nel database in `./data`: proteggi quella cartella. Se bookrr è raggiungibile da fuori della tua rete, imposta un [login](#login) e un token per il webhook.

## Login

Senza login, chi raggiunge bookrr può usarlo. Per attivarlo apri **Impostazioni → Accesso**, scegli un nome utente e una password (almeno 8 caratteri) e premi **Attiva il login**: questo browser resta dentro, gli altri vedono la pagina di login. Dalla stessa scheda cambi utente o password (con quella attuale: le altre sessioni si chiudono) o disattivi il login. **Esci** c'è anche in fondo alla barra laterale.

| | |
|---|---|
| ![La pagina di login](../img/screenshot/it/login-light.png) | ![Impostazioni → Accesso](../img/screenshot/it/access-light.png) |

Da riga di comando, anche mentre bookrr è acceso:

```bash
docker exec -it bookrr bookrr user set admin
```

chiede la password due volte; `bookrr user set admin --password-stdin` la legge dallo standard input, per gli script. `bookrr user` dice se il login è attivo, e `bookrr user reset` lo toglie: è la strada per rientrare **se perdi la password**.

La password è salvata come hash (PBKDF2-SHA256), mai in chiaro. Una sessione dura 30 giorni dall'ultima volta che si usa. Dopo 5 password sbagliate dallo stesso indirizzo, quell'indirizzo aspetta prima di riprovare, sempre di più a ogni nuovo errore; i tentativi falliti sono nei [log](logs.md).

Impostato nell'ambiente (`BOOKRR_AUTH_USER` con `BOOKRR_AUTH_PASSWORD`, o con `BOOKRR_AUTH_PASSWORD_HASH` fatto da `bookrr user hash`), il login ha la precedenza su quello salvato e la scheda Accesso lo mostra bloccato. Script e programmi raggiungono l'[API](api.md) con lo stesso utente e la stessa password, in HTTP Basic.

## Protezioni

- **Una password o una chiave salvata va solo al suo indirizzo.** Quando cambi l'indirizzo di un client, di un archivio cloud o di un servizio (tracker, Radarr, Sonarr, Scrob, Yamtrack), riscrivi la sua password o chiave: il modulo lo dice, e sia **Prova** sia **Salva** rifiutano un indirizzo nuovo senza. Una chiave impostata come variabile d'ambiente va solo all'indirizzo dell'ambiente: imposta lì tutti e due.
- **Le richieste da altri siti vengono rifiutate.** Una pagina aperta nel tuo browser non può aggiungere, cambiare o cancellare niente in bookrr al posto tuo: il browser dice a bookrr da quale sito arriva una richiesta, e bookrr accetta modifiche solo dalle sue pagine. Script, `curl` e webhook non cambiano.
- **bookrr non si mostra dentro un riquadro di un altro sito**, così un'altra pagina non può coprirlo e farti cliccare sopra. Le dashboard che lo incorporano in un `<iframe>` (Organizr, Homarr…) non riescono più a mostrarlo: aprilo in una scheda sua.
