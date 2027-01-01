# Installazione

[Documentazione](README.md) · [English](../en/installation.md)

## Docker Compose (consigliato)

```bash
mkdir bookrr && cd bookrr
curl -O https://raw.githubusercontent.com/TehMaat/bookrr/main/docker-compose.yml
docker compose up -d
```

Apri `http://IP-DEL-SERVER:8080`, vai su **Client** e aggiungi i tuoi qBittorrent (indirizzo della Web UI, utente e password). Tracker, Radarr, Sonarr, Scrob e Yamtrack si collegano da **Impostazioni** (⚙️ in basso a sinistra). Tutto viene salvato in `./data`.

## Docker run

```bash
docker run -d --name bookrr --restart unless-stopped \
  -p 8080:8080 -v "$PWD/data:/data" -e TZ=Europe/Rome \
  ghcr.io/tehmaat/bookrr:latest
```

## Tag dell'immagine e aggiornamenti

L'immagine `ghcr.io/tehmaat/bookrr` è multi-architettura: Docker scarica quella giusta per la tua macchina. La versione in uso è mostrata in fondo al menu a sinistra.

| Tag | Segue |
|---|---|
| `latest` | ogni versione pubblicata da `main` |
| `0.24` | solo le correzioni della 0.24 |
| `0.24.0` | esattamente quella versione |

Per aggiornare: `docker compose pull && docker compose up -d`. Il database viene migrato da solo all'avvio; fai prima una copia di `./data`.

## Compilare l'immagine

```bash
git clone https://github.com/TehMaat/bookrr.git && cd bookrr
docker compose up -d --build
```

> La compilazione locale richiede un'immagine `node` per la tua piattaforma: su macchine x86 a 32 bit usa l'immagine pubblicata oppure compila da un'altra macchina con `docker buildx build --platform linux/386`.

## Senza Docker

Con Go 1.24+ e Node 22+ ottieni un unico eseguibile con l'interfaccia dentro:

```bash
git clone https://github.com/TehMaat/bookrr.git && cd bookrr
cd web && npm ci && npm run build && cd ..
go build -o bookrr ./cmd/bookrr
BOOKRR_DATA_DIR=./data ./bookrr
```
