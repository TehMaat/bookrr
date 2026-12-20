# Spostati in Wayfinderr

[Documentazione](README.md) · [English](../en/missing.md)

Da bookrr 1.0 le **stagioni e i film mancanti**, la **versione migliore di ogni film** (la colonna *Max* e il contatore *Migliorabili*) e il **piano release** stanno in [Wayfinderr](https://github.com/TehMaat/wayfinderr), nelle sue pagine **Mancanti** e **Piano** ([come funzionano](https://github.com/TehMaat/wayfinderr/blob/main/docs/it/usage.md#mancanti)). bookrr tiene l'archivio: torrent, dischi, archivi cloud e adottanti.

Da Wayfinderr 0.71 i tuoi caricamenti si leggono direttamente dal tracker: per questo bookrr non serve più. Fino alla 0.70 li leggeva da bookrr, con [`GET /api/releases`](api.md#get-apireleases-per-wayfinderr).

## Portare i tuoi dati

1. **Prima di aggiornare**, in bookrr 0.46: Impostazioni → Piano → **Esporta piano e mancanti** scarica un file JSON.
2. In Wayfinderr: il pulsante delle impostazioni di **Mancanti** → **Import da bookrr** → **Scegli il file** ([dettagli](https://github.com/TehMaat/wayfinderr/blob/main/docs/it/usage.md#spostamento-da-bookrr)).
3. Aggiorna bookrr.

Sei già sulla 1.0 senza aver esportato? Torna per un momento all'immagine `0.46`: la 1.0 lascia i dati nel database. **Dalla 1.1 i dati si cancellano**: l'aggiornamento dalla 1.0 toglie le loro tabelle, e tornare alla 0.46 non li riporta più. Se non sei sicuro, copia `bookrr.db` prima di aggiornare.

## Cosa cambia in bookrr

- Le pagine **Mancanti** e **Piano**, la scheda Piano delle Impostazioni, la colonna *Max*, il contatore *Migliorabili* e i campi Wayfinderr dei client non ci sono più; i vecchi indirizzi aprono i torrent.
- `BOOKRR_TMDB_API_KEY`, `BOOKRR_MDBLIST_API_KEY`, `BOOKRR_MISSING_CHECK_AT`, `BOOKRR_PROWLARR_URL`, `BOOKRR_PROWLARR_API_KEY` e `BOOKRR_PROWLARR_RECHECK` vengono ignorate, con un avviso nei log all'avvio: toglile ([Configurazione](configuration.md)).
- Gli endpoint `/api/missing/…`, `/api/plan/…`, `GET /api/export/plan` e `PUT /api/settings/plan-moved` non ci sono più, e nemmeno il campo `best` di `GET /api/releases`.
- Nella 1.0 le tabelle dei mancanti e del piano restano nel database, intatte. La 1.1 le toglie, insieme ai campi Wayfinderr dei client e alle impostazioni salvate di mancanti, piano, TMDB, MDBList e Prowlarr.
