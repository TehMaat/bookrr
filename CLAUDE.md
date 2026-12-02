# bookrr

<!-- standard:inizio · TehMaat/unified-docs v1.1.0 · non modificare qui: si cambia in TehMaat/unified-docs -->
## Standard comune

Queste regole valgono in tutti i repo di TehMaat e arrivano da `TehMaat/unified-docs`. Non si cambiano qui: per cambiarne una si apre una issue su `TehMaat/unified-docs`. Se in questo repo una regola non va bene, l'eccezione si scrive, con il motivo, nella parte locale di questo file (sezione «Eccezioni allo standard»). I file comuni sono elencati in `.github/standard/file.txt` e non si modificano qui; la CI lo controlla. I dettagli stanno in `.github/standard/`: aprili solo quando servono.

- **Lingua**: con il maintainer, nelle issue, nelle PR e nei commit si scrive in italiano. README e docs in due lingue: `README.md` e `docs/en/` in inglese, `README.it.md` e `docs/it/` in italiano. L'interfaccia è in italiano e in inglese, con i testi nei file di traduzione e mai scritti nel codice. Il CHANGELOG è solo in inglese. Dettagli in `lingue.md`.
- **Proposte → issue**: ogni proposta del maintainer (funzione, modifica, problema, idea) diventa una issue con le sezioni dei moduli in `.github/ISSUE_TEMPLATE/` e l'etichetta `da-approvare`. Prima si cerca una issue aperta sullo stesso tema. Dai il link e **fermati**: si scrive codice solo dopo l'okay (etichetta `approvata` o un commento), oppure subito se la proposta dice esplicitamente «vai». Le idee nate durante il lavoro diventano issue nuove. Dettagli in `processo.md`.
- **PR**: un branch per issue. La PR segue `.github/pull_request_template.md`, scrive `Closes #N` e la versione. Codice, test, docs nelle due lingue, screenshot e CHANGELOG cambiano nella stessa PR.
- **Versione**: sta in `VERSION`. Ogni PR che cambia l'app la alza con `python3 .github/standard/bump.py patch|minor` (patch per sole correzioni, minor per novità o cambi di comportamento, major solo se lo chiede il maintainer). Le PR di sole docs, test, CI o Dependabot non la cambiano. Al merge la CI crea tag e release. Dettagli in `versioni.md`.
- **CHANGELOG**: `CHANGELOG.md` nella radice, in inglese, per chi usa l'app. Le voci vanno in `## [Unreleased]`, sotto `### New`, `### Fixed` e `### Upgrade notes`, con il numero della issue o della PR.
- **Commit**: una riga breve in italiano; il corpo solo se serve spiegare un perché.
- **Dati inventati**: negli esempi, nei test, nelle docs e negli screenshot mai nomi, indirizzi, email, host, chiavi o titoli veri. Domini `example.org`, IP `192.0.2.x`, `198.51.100.x`, `203.0.113.x`. Dettagli in `dati.md`.
- **README e docs**: in cima al README ci sono il banner, i badge (con Full Vibe Coded) e l'avviso Full Vibe Coded, seguiti da sezioni fisse; le pagine sono uguali in `docs/en/` e `docs/it/`; le immagini stanno in `docs/img/`. Dettagli in `readme.md`.
- **Branch**: si cancellano da soli dopo il merge e, se abbandonati, dopo 30 giorni. Mai quelli con una PR aperta o un commit negli ultimi 7 giorni; mai quelli `keep/…`.
- **Altri repo**: le loro issue si citano come `TehMaat/<repo>#N`.
<!-- standard:fine -->

## Questo progetto

bookrr è l'inventario dei torrent: backend Go (`cmd/`, `internal/`) e interfaccia React in `web/`, compilata e inclusa nel binario. Un solo container multi-architettura (amd64, 386, arm64, armv7, armv6).

- **Comandi** (dettagli in `docs/en/development.md`):
  - test: `go test ./...` e `cd web && npm run lint`;
  - build: `cd web && npm ci && npm run build && cd .. && go build -o bookrr ./cmd/bookrr`;
  - demo con dati inventati: `go run ./scripts/demo -listen 127.0.0.1:8080`.
- **Screenshot**: con la demo appena avviata, `node scripts/demo/screenshots.mjs http://127.0.0.1:8080`. Finiscono in `docs/img/screenshot/en/` e `it/`; una schermata nuova si aggiunge nello script.
- **Traduzioni** (#95): il testo inglese è la chiave (`t()`, `tn()`, `tk()` di `web/src/lib/i18n.ts`), la traduzione italiana va in `web/src/lib/i18n/it.ts`. I messaggi del server restano in inglese nel codice Go e li traduce `tr()` nel browser; `npm run lint` fallisce se manca una traduzione, anche di un messaggio del server.
- **Diagrammi**: sorgenti in `docs/diagrams/*.mmd`, immagini in `docs/img/diagrams/` (`readme.md` dello standard).
- **Banner e anteprima**: dati in `.github/progetto.json`, `node .github/standard/immagini.mjs`.
- **Variabili d'ambiente**: ogni variabile letta dal backend sta nella tabella di `docs/<lingua>/configuration.md`.
- **Rilascio**: il workflow CI pubblica le immagini `X.Y.Z`, `X.Y` e `latest`, crea il tag e la release con le note del CHANGELOG.

## Eccezioni allo standard

Nessuna.
