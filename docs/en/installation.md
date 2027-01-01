# Installation

[Documentation](README.md) · [Italiano](../it/installation.md)

## Docker Compose (recommended)

```bash
mkdir bookrr && cd bookrr
curl -O https://raw.githubusercontent.com/TehMaat/bookrr/main/docker-compose.yml
docker compose up -d
```

Open `http://SERVER-IP:8080`, go to **Clients** and add your qBittorrent clients (Web UI address, username and password). The tracker, Radarr, Sonarr, Scrob and Yamtrack are connected from **Settings** (⚙️ at the bottom left). Everything is saved in `./data`.

## Docker run

```bash
docker run -d --name bookrr --restart unless-stopped \
  -p 8080:8080 -v "$PWD/data:/data" -e TZ=Europe/Rome \
  ghcr.io/tehmaat/bookrr:latest
```

## Image tags and updates

The image `ghcr.io/tehmaat/bookrr` is multi-architecture: Docker pulls the right one for your machine. The running version is shown at the bottom of the sidebar.

| Tag | Follows |
|---|---|
| `latest` | every release from `main` |
| `0.24` | the bug fixes of 0.24 only |
| `0.24.0` | exactly that version |

To update: `docker compose pull && docker compose up -d`. The database is migrated by itself at start; make a copy of `./data` first.

## Build the image yourself

```bash
git clone https://github.com/TehMaat/bookrr.git && cd bookrr
docker compose up -d --build
```

> Building locally needs a `node` image for your platform: on 32-bit x86 machines use the published image, or build from another machine with `docker buildx build --platform linux/386`.

## Without Docker

With Go 1.24+ and Node 22+ you get a single binary with the interface inside:

```bash
git clone https://github.com/TehMaat/bookrr.git && cd bookrr
cd web && npm ci && npm run build && cd ..
go build -o bookrr ./cmd/bookrr
BOOKRR_DATA_DIR=./data ./bookrr
```
