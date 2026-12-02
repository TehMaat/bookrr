<p align="center"><img src="../img/logo.svg" alt="Logo di bookrr" width="96"></p>

<h1 align="center">Documentazione di bookrr</h1>

> [!IMPORTANT]
> **Full Vibe Coded.** Ogni riga di bookrr, il codice, i test e questa documentazione, è stata scritta da un assistente di programmazione basato su IA, sotto la guida del proprietario. Leggi il codice prima di affidargli i tuoi dati e tieni una copia di `./data`.

<p align="center"><a href="../en/README.md">English</a> · <b>Italiano</b> · <a href="../../README.it.md">Torna al README</a></p>

L'interfaccia è in inglese: nelle guide i nomi di pagine, pulsanti e filtri sono scritti come li vedi. Le guide:

| Guida | |
|---|---|
| [Installazione](installation.md) | Docker Compose, docker run, tag dell'immagine e aggiornamenti, compilazione, senza Docker |
| [Configurazione](configuration.md) | Settings e variabili d'ambiente |
| [Client, duplicati e segnalazioni](clients-and-alerts.md) | sincronizzazione, duplicati, release rimosse, spostamenti e adozioni, adottatori, webhook di rimozione |
| [Archivi](archives.md) | dischi e QR code, dati SMART, archivi su cloud S3, lettura del listing di un disco (con Radarr e Sonarr), import da CSV |
| [Tracker](tracker.md) | ricerca degli hash su UNIT3D, storico release, release archiviabili |
| [Risoluzione massima e piano release](prowlarr-and-plan.md) | la versione migliore che esiste dei tuoi film, con Prowlarr, e i film da rilasciare |
| [Stagioni e film mancanti](missing.md) | serie, saghe, collezioni, viste, qualità minima, scelte, gruppi bannati |
| [Log](logs.md) | file di log e pagina Logs |
| [API](api.md) | l'API REST |
| [Sviluppo](development.md) | compilazione, test, demo e screenshot, struttura del progetto, versioni |
| [Come è fatto](how-its-made.md) | Full Vibe Coded, come è organizzato il lavoro |

## L'interfaccia

Il menu a sinistra ha una pagina per ogni parte di bookrr; i contatori in cima a una pagina filtrano il suo elenco. In **Torrent**, oltre a *Totale*, sono i torrent con qualcosa da fare (*Doppioni*, *Da localizzare*, *Morti*, *Archiviabili*, *Migliorabili*) e compaiono solo quando ce ne sono; dove sta un torrent, o il suo stato, lo filtri dalla colonna **Posizione** (anche *Qualsiasi client*, *Qualsiasi disco*, *Qualsiasi adottante*) e dalla colonna **Stato**. ⚙️ in basso a sinistra apre **Impostazioni**, 🎨 sceglie il colore del logo e dei pulsanti (il colore di una spada laser, ricordato dal browser), ☀️ il tema chiaro, scuro o di sistema.

<p align="center">
  <img src="../img/logo/bookrr-viola.svg" alt="Viola" width="48">
  <img src="../img/logo/bookrr-blu.svg" alt="Blu" width="48">
  <img src="../img/logo/bookrr-verde.svg" alt="Verde" width="48">
  <img src="../img/logo/bookrr-giallo.svg" alt="Giallo" width="48">
  <img src="../img/logo/bookrr-rosso.svg" alt="Rosso" width="48">
  <img src="../img/logo/bookrr-darksaber.svg" alt="Nero" width="48">
</p>

![Settings](../img/screenshot/it/settings-light.png)
