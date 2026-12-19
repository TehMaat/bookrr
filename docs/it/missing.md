# Spostati in Wayfinderr

[Documentazione](README.md) · [English](../en/missing.md)

Da bookrr 1.0 le **stagioni e i film mancanti**, la **versione migliore di ogni film** (la colonna *Max* e il contatore *Migliorabili*) e il **piano release** stanno in [Wayfinderr](https://github.com/TehMaat/wayfinderr), nelle sue pagine **Mancanti** e **Piano** ([come funzionano](https://github.com/TehMaat/wayfinderr/blob/main/docs/it/usage.md#mancanti)). bookrr tiene l'archivio: torrent, dischi, archivi cloud e adottanti.

Wayfinderr legge i tuoi caricamenti da bookrr, con [`GET /api/releases`](api.md#get-apireleases-per-wayfinderr): lascia impostato in bookrr il tracker UNIT3D.

## Portare i tuoi dati

1. **Prima di aggiornare**, in bookrr 0.46: Impostazioni → Piano → **Esporta piano e mancanti** scarica un file JSON.
2. In Wayfinderr: il pulsante delle impostazioni di **Mancanti** → **Import da bookrr** → **Scegli il file** ([dettagli](https://github.com/TehMaat/wayfinderr/blob/main/docs/it/usage.md#spostamento-da-bookrr)).
3. Aggiorna bookrr alla 1.0.

Hai già aggiornato senza esportare? Torna per un momento all'immagine `0.46`: i dati sono ancora nel database, bookrr 1.0 non li tocca.

## Cosa cambia in bookrr

- Le pagine **Mancanti** e **Piano**, la scheda Piano delle Impostazioni, la colonna *Max*, il contatore *Migliorabili* e i campi Wayfinderr dei client non ci sono più; i vecchi indirizzi aprono i torrent.
- `BOOKRR_TMDB_API_KEY`, `BOOKRR_MDBLIST_API_KEY`, `BOOKRR_MISSING_CHECK_AT`, `BOOKRR_PROWLARR_URL`, `BOOKRR_PROWLARR_API_KEY` e `BOOKRR_PROWLARR_RECHECK` vengono ignorate, con un avviso nei log all'avvio: toglile ([Configurazione](configuration.md)).
- Gli endpoint `/api/missing/…`, `/api/plan/…`, `GET /api/export/plan` e `PUT /api/settings/plan-moved` non ci sono più, e nemmeno il campo `best` di `GET /api/releases`.
- Le tabelle dei mancanti e del piano restano nel database, intatte, finché una versione successiva non le toglie.
