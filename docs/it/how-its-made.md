# Come è fatto

[Documentazione](README.md) · [English](../en/how-its-made.md)

bookrr è **Full Vibe Coded**: ogni riga del codice, dei test e di questa documentazione la scrive un assistente di programmazione basato sull'AI, guidato e rivisto dal proprietario. Il proprietario decide cosa fa bookrr e controlla il risultato; l'assistente lo scrive.

## Come si lavora

1. Ogni idea, modifica o problema diventa una **issue** su GitHub, con cosa si chiede, perché e un'analisi di cosa tocca.
2. Il lavoro comincia solo dopo l'okay del proprietario.
3. Ogni issue ha la sua **pull request**: codice, test, documentazione in inglese e in italiano, screenshot e changelog cambiano insieme.
4. Test e controlli girano su ogni pull request; l'unione in `main` pubblica una nuova versione, le sue immagini Docker e le note di rilascio.

Le regole sono le stesse degli altri progetti del proprietario e stanno in [TehMaat/unified-docs](https://github.com/TehMaat/unified-docs).

## Cosa vuol dire per te

- bookrr è usato ogni giorno ed è coperto da test, ma **leggi il codice** prima di affidargli i tuoi dati.
- Tieni un **backup di `./data`**, soprattutto prima di un aggiornamento.
- Screenshot ed esempi usano **dati inventati**: titoli, gruppi di release e utenti non esistono.
