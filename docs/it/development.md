# Sviluppo

[Documentazione](README.md) · [English](../en/development.md)

Requisiti: Go 1.24+, Node 22+.

```bash
# backend (crea ./data/bookrr.db)
BOOKRR_DATA_DIR=./data BOOKRR_LISTEN=:8080 go run ./cmd/bookrr

# frontend con hot reload su http://localhost:5173 (proxy verso :8080)
cd web && npm install && npm run dev

# build completa: il frontend viene incorporato nel binario
cd web && npm run build && cd .. && go build -o bookrr ./cmd/bookrr

# test e controllo dei tipi
go test ./...
cd web && npm run lint
```

## Demo e screenshot

`scripts/demo` avvia bookrr con dati inventati: due client qBittorrent, un tracker UNIT3D, TMDB, MDBList, Prowlarr e un bucket S3 sono simulati nello stesso processo, e i dati vengono inseriti attraverso l'API di bookrr. Ogni titolo, release group e utente è inventato. È così che sono fatti gli screenshot di questa documentazione:

```bash
cd web && npm run build && cd ..
go run ./scripts/demo -listen 127.0.0.1:8080       # aspetta le ricerche finte, poi scrive "demo ready"
node scripts/demo/screenshots.mjs http://127.0.0.1:8080   # scrive docs/img/screenshot/en/ e it/*.png
```

Lo script degli screenshot richiede [Playwright](https://playwright.dev) con Chromium (`npm i -g playwright && npx playwright install chromium`). Il demo usa ogni volta una nuova cartella dati temporanea (`-data` per sceglierla).

## Struttura del progetto

| Cartella | Cosa fa |
|---|---|
| `cmd/bookrr` | punto di ingresso: configurazione, database, servizi, server web |
| `internal/api` | API REST, webhook, file statici |
| `internal/app` | avvia e riavvia i servizi in background quando cambia la configurazione |
| `internal/config` | variabili d'ambiente e opzioni delle Settings |
| `internal/store` | database SQLite (modernc.org/sqlite, puro Go, niente CGO) e sue migrazioni |
| `internal/syncer` | lettura periodica dei client qBittorrent |
| `internal/qbit` | client minimale della Web API di qBittorrent |
| `internal/bucket`, `internal/s3` | client S3 in sola lettura (ListObjectsV2, SigV4) e letture degli archivi cloud |
| `internal/smart` | rapporti SMART (smartctl, CrystalDiskInfo) |
| `internal/unit3d` | tracker UNIT3D: ricerca degli hash, storico release, nomi e qualità delle release |
| `internal/gaps` | stagioni mancanti, film delle saghe e delle collezioni |
| `internal/tmdb`, `internal/mdblist` | client minimali di The Movie Database e MDBList |
| `internal/prowlarr` | ricerche con Prowlarr: risoluzione massima e piano release |
| `internal/logs` | file di log, uno al giorno |
| `web/` | frontend React + Vite + Tailwind + shadcn/ui |
| `scripts/demo` | il demo e gli screenshot |

```mermaid
flowchart LR
  UI[web/ React] -- /api --> API[internal/api]
  API --> ST[(internal/store SQLite)]
  APP[internal/app] --> SY[syncer] & BU[bucket] & U3[unit3d] & GA[gaps] & PW[prowlarr]
  SY --> QB[qbit] --> ST
  BU --> S3[s3]
  GA --> TM[tmdb] & MD[mdblist]
  SY & BU & U3 & GA & PW --> ST
```

Il logo e i suoi colori sono definiti in `web/src/lib/accent.ts`; dopo averli cambiati, `cd web && npm run logos` rigenera `docs/img/logo/` e `web/public/favicon.svg`.

## Traduzioni

L'interfaccia è in inglese e in italiano (#95). Ogni testo visibile passa da una funzione di [`web/src/lib/i18n.ts`](../../web/src/lib/i18n.ts): `t("testo inglese")`, con i segnaposto `{nome}` (`t("Moved to {where}", { where })`), e `tn(n, "{n} torrent", "{n} torrents")` per singolare e plurale. Date e numeri usano `locale()`. Il testo inglese fa da chiave: la traduzione italiana sta in [`web/src/lib/i18n/it.ts`](../../web/src/lib/i18n/it.ts). `npm run lint` lancia anche `web/scripts/i18n-check.mjs`, che fallisce se un testo non ha la traduzione o se i segnaposto non coincidono. La lingua è quella scelta in fondo alla barra laterale (tenuta nel browser, `bookrr-lang`), altrimenti quella del browser; si legge una volta all'avvio (`web/src/lib/i18n-boot.ts`, importato per primo da `main.tsx`), e sceglierne un'altra ricarica la pagina.

I messaggi del server restano in inglese nel codice Go e si traducono nel browser con `tr()`: `request()` in `web/src/lib/api.ts` traduce i campi `error`, `errors`, `message`, `reason`, `result`, `lastResult` e `lastError` di ogni risposta. `web/scripts/server-messages.mjs` li trova nel codice Go (`writeError`, `errors.New`, `fmt.Errorf`, le parti dei riepiloghi) con i loro valori come `{a}`, `{b}`…, e il controllo fallisce se uno non ha la traduzione italiana. Un messaggio nuovo vuole solo la sua traduzione in `it.ts`.

Gli screenshot si fanno nelle due lingue: lo script preme i pulsanti con il loro nome nella lingua dello scatto.

## Versioni e rilasci

La versione sta in `VERSION` ed è mostrata in fondo al menu. Ogni pull request che cambia ciò che gli utenti eseguono la alza con `python3 .github/standard/bump.py patch|minor` (patch per le correzioni, minor per le funzioni nuove e, finché si è sulla 0.x, per i cambiamenti incompatibili) e aggiunge le sue voci in `CHANGELOG.md`. Le modifiche solo a documentazione, CI, test o di Dependabot non cambiano versione. Quando la pull request viene unita in `main`, la CI pubblica le immagini `X.Y.Z`, `X.Y` e `latest`, crea il tag `vX.Y.Z` e la release su GitHub con le note del changelog.

Le regole sono lo standard comune di [TehMaat/unified-docs](https://github.com/TehMaat/unified-docs), copiato in `.github/standard/`. Il suo workflow *Standard* controlla i file comuni, tiene allineate le etichette, apre una pull request quando esce una versione nuova dello standard e cancella i branch che non servono più (quelli delle pull request unite subito, quelli abbandonati dopo 30 giorni; mai `keep/…`, quelli con una pull request aperta o con commit negli ultimi 7 giorni). Lanciato a mano dalla scheda Actions, la pulizia dei branch elenca solo cosa cancellerebbe.
