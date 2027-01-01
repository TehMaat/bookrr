# Archivi

[Documentazione](README.md) · [English](../en/archives.md)

![La pagina dei dischi](../img/screenshot/it/disks-light.png)

La pagina **Dischi** contiene i dischi e gli altri archivi dove conservi i torrent tolti dai client: nome, tipo (HDD, SSD, NVMe, USB, NAS, Tape, Cloud, Other), **numero di serie**, modello, capacità, posizione e note, con quanto di ogni disco occupano i torrent archiviati. Uno spostamento si registra sul torrent con il suo disco e la cartella, dalla scheda del torrent o quando bookrr chiede dove è finita una release rimossa.

## QR code sui dischi

Ogni disco fisico ha la sua pagina con i torrent archiviati sopra, cercabili per nome, cartella e note. Dall'icona del QR stampi un'etichetta con il QR code di quella pagina: inquadrandola con il telefono vedi cosa c'è sul disco che hai in mano.

| | |
|---|---|
| ![Pagina del disco](../img/screenshot/it/disk-archives-light.png) | ![Sul telefono](../img/screenshot/it/mobile-light.png) |

Nella finestra del QR code imposti l'**indirizzo di bookrr nella tua rete** (es. `http://192.168.1.10:8080`): quello con cui lo raggiungono gli altri dispositivi, utile se il container è in una rete Docker. Vale per tutti i dischi. **Etichetta PNG** scarica l'etichetta da 80×50 mm per le etichettatrici: bianco e nero, con nome, tipo, capacità e modello, numero di serie e QR code, a 300 dpi (945×591 px, risoluzione scritta nel file, così le app che la leggono la stampano già della misura giusta). La finestra ne mostra l'anteprima. *QR SVG* e *QR PNG* scaricano solo il QR code.

## Dati SMART

*Importa da SMART* legge il rapporto SMART di un disco e crea il disco, oppure aggiorna quello con lo stesso numero di serie (il pulsante sulla scheda di un disco aggiorna proprio quello). Formati accettati:

- `smartctl -a /dev/sdX` o `smartctl -x /dev/sdX` (SATA, NVMe, SAS);
- `smartctl -a -j /dev/sdX` (JSON);
- il testo copiato da CrystalDiskInfo (*Modifica → Copia*).

Vengono copiati modello, numero di serie, capacità, tipo (HDD/SSD/NVMe), firmware, stato SMART e ore di accensione, con la data della lettura; nome, posizione e note restano come li hai impostati, e un tipo come `USB` o `NAS` non viene sovrascritto.

Da uno script invia il rapporto così com'è:

```bash
sudo smartctl -a -j /dev/sdb | curl -X POST --data-binary @- -H "Content-Type: text/plain" \
  "http://bookrr:8080/api/disks/smart?label=Archivio%2003"
```

| Parametro | Note |
|---|---|
| `id` | aggiorna il disco con questo id invece di cercarlo per numero di serie |
| `new=1` | crea sempre un disco nuovo |
| `label` | nome del disco se viene creato (default: il modello) |
| `dryRun=1` | mostra il risultato senza salvare |

Senza `id` né `new=1` un rapporto privo di numero di serie viene rifiutato.

## Archivi su cloud S3

Un archivio di tipo **Cloud** può essere collegato a un bucket S3: in **Disks → New disk** scegli *Cloud*, attiva *Link an S3 bucket* e compila:

| Campo | Note |
|---|---|
| Service | *Scaleway Object Storage* (scegli la regione: `fr-par`, `nl-ams`, `pl-waw`) o *Altro servizio S3* con endpoint e regione (AWS, MinIO, Backblaze B2, Cloudflare R2, Wasabi…) |
| Bucket | solo il nome, es. `mie-release` |
| Folder | facoltativa: legge solo questa cartella del bucket (es. `releases/`) |
| Access key / Secret key | la chiave API; la secret key non viene più mostrata |

Il collegamento è in **sola lettura**: bookrr usa solo l'elenco dei file (`ListObjectsV2`), non scarica, non scrive e non cancella nulla. Usa comunque una chiave che possa solo leggere: su Scaleway crea un'applicazione IAM con il permesso **ObjectStorageReadOnly** sul progetto del bucket e genera la chiave API con quel progetto come *progetto preferito*. *Prova il collegamento* verifica la chiave leggendo la prima pagina del bucket.

```mermaid
flowchart TD
  A[Lettura del bucket: ogni ora o Read the bucket] --> B{Cartella o file con il nome di un torrent?}
  B -- sì --> C[Registrato come spostato sull'archivio, s3://bucket/…]
  C --> D[Segnalazione aperta di quel torrent chiusa]
  B -- no --> E[Elencato in Unrecognized in the bucket]
  E --> F[Add: diventa un torrent archiviato lì]
  G[Una release sparisce dal bucket] --> H{Su un client, un altro disco o adottata?}
  H -- no --> I[Segnalazione: Removed from l'archivio]
  H -- sì --> J[Niente da fare]
```

Dopo il salvataggio, ogni ora (`BOOKRR_S3_SCAN_INTERVAL`) o con *Leggi il bucket*:

- ogni **cartella o file con lo stesso nome di un torrent** (il nome che gli dà qBittorrent), a qualunque profondità (`Film/Una.Release/` come `Una.Release/`), viene registrato come **spostato sull'archivio**, con il percorso `s3://bucket/…`; se il torrent aveva una segnalazione aperta, viene chiusa;
- se ci sposti una release prima di toglierla dal client, la rimozione non apre segnalazioni (come per gli spostamenti registrati a mano);
- se una release sparisce dal bucket e non è su nessun client, su nessun altro disco e non è adottata, si apre una segnalazione ("Removed from *nome archivio*");
- ciò che non corrisponde a nessun torrent compare nella pagina dell'archivio, in *Unrecognized in the bucket*: *Aggiungi* lo trasforma in un torrent (con il nome del bucket) archiviato lì, e con UNIT3D configurato bookrr ne cerca l'hash sul tracker.

Gli spostamenti trovati nel bucket si aggiornano da soli e non si cancellano a mano; se registri a mano lo stesso torrent sullo stesso archivio vale la tua registrazione. Cambiando bucket, endpoint o cartella, ciò che era stato trovato nel vecchio bucket viene dimenticato senza segnalazioni. Un bucket non raggiungibile non cambia nulla: l'errore compare sulla scheda dell'archivio.

## Leggere il listing di un disco

Quando sposti a mano dei torrent su un disco, bookrr li può trovare lì e toglierli dai client, da Radarr e da Sonarr senza errori. Nella pagina del disco (o con l'icona 🔍 sulla sua scheda) scegli **Leggi un elenco** e incolla l'elenco dei file del disco stampato sul computer a cui è collegato:

| Sistema | Comando |
|---|---|
| Linux | `find /mnt/disco -type f -printf '%s %P\n'` (il migliore), `ls -lR /mnt/disco` |
| macOS | `ls -lR /Volumes/Disco` |
| Windows | `dir /s D:\` oppure, in PowerShell, `Get-ChildItem -Recurse D:\` |

Vanno bene anche gli elenchi senza dimensioni (`find`, `dir /s /b`, `ls -R`), ma allora bookrr non può dire se una copia è completa. Le dimensioni di `ls -lh` sono confrontate con l'arrotondamento che hanno. La *Folder on the disk* facoltativa viene messa davanti ai percorsi trovati, quando hai elencato una cartella del disco e non tutto il disco.

![Lettura di un listing](../img/screenshot/it/disk-listing-light.png)

Non cambia nulla finché non confermi. Un torrent viene riconosciuto:

- dal **nome**: una cartella o un file con lo stesso nome del torrent (come per i bucket S3), o con il nome del contenuto scritto nel suo file .torrent: il titolo di un'uscita sul tracker non è il nome della sua cartella. L'estensione del video non conta, quindi il torrent di un solo file `Film.2017.mkv` si trova nella cartella `Film.2017`;
- dai suoi **file**, quando sono stati rinominati, per esempio copiati dalla libreria di Radarr o Sonarr dopo un import con hardlink: un file sul disco con la dimensione esatta in byte di uno dei file del torrent è quel file. bookrr legge i file dei torrent ancora su un client (una volta sola: non cambiano mai); i file sotto i 50 MB (nfo, sample, sottotitoli) non contano. Un torrent che non è su nessun client (noto dal tracker, con il suo titolo, o aggiunto a mano) si trova dai file del suo .torrent, oppure dalla sua dimensione: un file di esattamente quella dimensione è il suo file, a meno che la dimensione non sia stata scritta a mano. Serve un listing con le dimensioni;
- **tramite Radarr**, per i film non più su un client: il file del film in Radarr con la stessa dimensione, e il suo torrent dalla cronologia di Radarr.

Si cercano anche le tue **uscite sul tracker**, comprese quelle non ancora in bookrr (*Non in bookrr* nell'elenco dei torrent): quando confermi vengono aggiunte a bookrr. Un torrent è **una riga sola**: quando la stessa copia sul disco è l'uscita e un altro torrent di bookrr che non è su nessun client (aggiunto a mano o importato, con il nome della sua cartella), la riga è l'uscita e l'altro viene **fuso** in essa quando confermi, con archivi, adozioni e note. Rileggendo il listing si fondono anche i doppioni fatti prima. Un torrent che è su un client con un altro hash non viene mai fuso: sono due torrent.

Per ognuno vedi:

- il **controllo della dimensione**: *Completo* (stessa dimensione del torrent; se riconosciuto dai file, ci sono tutti i file grandi del torrent; per una dimensione scritta a mano, come *58.3 GB*, a meno dell'ultima cifra), *Incompleto* (più piccola: mancano dati, non si può spuntare), *Più grande* (altri file accanto?) o *Dimensione sconosciuta*. All'inizio sono spuntati solo i completi; lo shift-click spunta un intervallo;
- i **client** su cui si trova, se è già archiviato su questo disco;
- con Radarr, il **film** che ha portato; con Sonarr, gli **episodi**.

Ciò che non contiene nessun torrent è elencato in *Not recognized*. Premendo **Archivia**, per ogni torrent spuntato, in quest'ordine:

1. viene registrato come **archiviato sul disco**, con il suo percorso (una segnalazione aperta si chiude);
2. viene **tolto da tutti i client** su cui si trova, tenendo o cancellando i file: scegli ogni volta, non c'è un default;
3. **Radarr**: il film viene eliminato con i suoi file, senza aggiungerlo alle esclusioni di import. Se ora Radarr ha un altro file del film (aggiornato nel frattempo), il film resta com'è;
4. **Sonarr**: i file degli episodi arrivati dal torrent vengono cancellati e quegli episodi non sono più monitorati, così Sonarr non li riscarica; quando della serie non resta nessun file, la serie viene eliminata. Gli episodi aggiornati nel frattempo restano come sono.

Se la rimozione da un client fallisce, per quel torrent Radarr e Sonarr non vengono toccati. Alla fine un riepilogo mostra cosa è stato fatto per ogni torrent. Il listing viene riletto quando confermi, quindi un torrent con la copia incompleta non viene mai toccato.

Il film o gli episodi si trovano con la **cronologia di Radarr e Sonarr**, dove il download di un torrent di qBittorrent ha il suo hash; Radarr guarda anche il nome del file del film (`sceneName`, percorso originale) e poi la sua **dimensione**: un film importato a mano, da un file con un altro nome (un tuo remux, per esempio), viene trovato quando il suo file ha la dimensione esatta di un file grande del torrent sul disco. Quando bookrr non trova nulla, o trova il film sbagliato, *Collega a un film di Radarr…* (o *change*) sul torrent cerca nella libreria di Radarr per titolo: il film che scegli è quello che viene eliminato. Il film e la serie si aprono in Radarr e Sonarr con un clic; se bookrr li raggiunge a un indirizzo che il browser non apre (es. `http://radarr:7878` in Docker), imposta il loro *indirizzo nel browser* (`BOOKRR_RADARR_LINK_URL`, `BOOKRR_SONARR_LINK_URL`). Radarr e Sonarr si impostano in **Settings → Radarr / Sonarr** (indirizzo e API key, da *Settings → General* di ognuno) o con `BOOKRR_RADARR_URL`, `BOOKRR_RADARR_API_KEY`, `BOOKRR_SONARR_URL` e `BOOKRR_SONARR_API_KEY`.

## Film e stagioni archiviati in Scrob e Yamtrack

bookrr può tenere in una lista di [Scrob](https://github.com/ellite/scrob), di [Yamtrack](https://github.com/FuzzyGrim/Yamtrack) o di tutti e due i film e le singole stagioni delle serie TV con almeno una copia archiviata, così lì vedi cosa hai sui dischi. Imposta l'indirizzo (quello che apri nel browser) e la chiave in **Impostazioni → Liste degli archiviati** e premi **Prova**:

| Programma | Chiave | Variabili |
|---|---|---|
| Scrob | la chiave API, in *Connections → API Key* | `BOOKRR_SCROB_URL`, `BOOKRR_SCROB_API_KEY` |
| Yamtrack | il token, in *Settings → Integrations*; la sua API è spenta finché non avvii Yamtrack con `API_ENABLED=True` | `BOOKRR_YAMTRACK_URL`, `BOOKRR_YAMTRACK_API_KEY` |

Ogni programma ha la sua lista, che avvii e fermi per conto suo; se uno non risponde l'altro va avanti.

1. **Anteprima** mostra i film e le stagioni che aggiungerebbe, ciò che è già nella lista, ciò che toglierebbe e i torrent archiviati esclusi, ognuno con il motivo. Non cambia nulla, né in bookrr né nel programma.
2. **Crea la lista e avvia** (o **Avvia**, se la lista c'è già) è la conferma: solo da qui in poi bookrr scrive nel programma. Entra anche ciò che è già archiviato, un titolo alla volta.
3. Da quel momento la lista segue gli archivi: un film o una stagione entra entro un minuto circa dall'archiviazione ed esce quando non ne resta nessuna copia archiviata. Ogni ora la lista viene ricontrollata, e se il programma non risponde bookrr riprova dopo 5 minuti. **Ferma** non invia più nulla e lascia la lista com'è.

![Impostazioni → Liste degli archiviati](../img/screenshot/it/film-lists-light.png)

Da sapere:

- **Quali titoli**: il film o la serie è quello del tuo upload sul [tracker](tracker.md) con lo stesso hash (il suo id TMDB; una categoria come *Movie* o *Film* ne fa un film), anche quando l'upload non c'è più. Per gli altri scrivi l'**Id TMDB** del film o della serie nella scheda del torrent: serve anche a correggerne uno sbagliato. Due copie dello stesso titolo sono una voce sola.
- **Stagioni**: ogni stagione entra da sola, mai la serie intera. Il numero si legge dal nome del torrent, o da quello dell'upload (`S02`, *Stagione 2*); un pacchetto (`S01-S03`) vale per ognuna delle sue stagioni. Gli episodi singoli, e le serie senza stagione nel nome, restano fuori: l'anteprima li elenca con il motivo.
- **Una lista avviata con i soli film**, prima della versione 1.6.0, continua com'era: le stagioni aspettano finché non apri l'anteprima e premi **Aggiungi anche le stagioni**.
- **Ciò che Yamtrack non conosce**: le sue liste accettano solo i film e le stagioni che ha già, aggiunti da te o da un altro dei suoi utenti. Gli altri vengono **saltati**, ed entrano da soli quando li aggiungi a Yamtrack. Con *Aggiungi a Yamtrack quello che manca* (`BOOKRR_YAMTRACK_PLANNING=true`) è bookrr ad aggiungerli ai tuoi come *Planning*, e con una stagione anche la sua serie se non l'hai; restano lì anche dopo che escono dalla lista. Scrob cerca da solo su TMDB ciò che gli manca.
- **La lista** si chiama *Archiviati* (la cambi con *Nome della lista* o `BOOKRR_ARCHIVED_LIST`: vale per tutti e due) e la vedi solo tu. Se hai già una lista con quel nome, bookrr usa quella. Con un nome nuovo, o un indirizzo nuovo, non parte nulla finché non confermi di nuovo; la lista vecchia resta.
- **bookrr toglie solo i film e le stagioni che ha messo lui.** Quelli che hai messo a mano nella lista restano, anche quando non sono più archiviati. Un titolo archiviato che cancelli dalla lista ci ritorna: per tenerlo fuori, ferma la lista. Per lo stesso motivo lascia spenta, su questa lista, la rimozione automatica di Scrob per ciò che hai visto.
- **Ciò che hai visto non viene mai cambiato**: un film o una stagione che hai già in Yamtrack tiene il suo stato, e la watchlist di Scrob non viene toccata.
- **L'API di Yamtrack è ancora in sviluppo** e può cambiare con una versione nuova: bookrr è stato provato con Yamtrack 0.27. Se smette di rispondere come previsto, l'errore compare accanto alla lista e non viene tolto nulla.

## Import da CSV

In **Torrents → Import** carichi (o incolli) un file CSV con molti torrent già spostati su disco. Separatore `;`, `,` o tabulazione, prima riga con le intestazioni (c'è un modello da scaricare):

| Colonna | Note |
|---|---|
| `Name` | obbligatoria |
| `Hash` | facoltativo, 40 o 64 caratteri esadecimali |
| `Size` | `12.5 GB`, `1.5 TB`, byte… |
| `Tags` | separati da virgola |
| `Personal Release` | yes/no; se vuota vale l'interruttore nella finestra |
| `Notes` | |
| `Disk` | nome o numero di serie di un disco già registrato; se vuota vale il disco scelto nella finestra |
| `Path`, `Archive notes` | serve almeno il disco o il percorso |
| `Adopted by` | nome di un adottatore già registrato |

Vanno bene anche le intestazioni italiane dei file fatti prima (`Nome`, `Dimensione`, `Tag`, `Note`, `Disco`, `Percorso`, `Note archivio`, `Adottato da`) e `sì`/`no`.

Prima dell'import ogni riga viene verificata, anche dal server (hash già presente, ripetuto nel file…). L'import è tutto o niente: se una riga non va bene non viene scritto nulla. Il form **Aggiungi** e l'import usano lo stesso codice (`POST /api/torrents` e `POST /api/torrents/import` con gli stessi campi), quindi i dati salvati sono identici. Con un tracker configurato, i torrent importati senza hash vengono cercati sul tracker (vedi [Tracker](tracker.md#ricerca-degli-hash)).
