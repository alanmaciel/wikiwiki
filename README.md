# wikiwiki

A small Go wiki backed by SQLite, with Docker packaging and `[[links]]` support.

## Features

- SQLite persistence, stored at `/storage/wiki.db` by default
- Health endpoint at `/up` returning `200 OK`
- `[[Page Name]]` links rendered into wiki page links
- Dockerfile and `docker-compose.yml` for local or container use

## Run locally

```bash
mkdir -p /storage
go run .
```

The app listens on `:8080` by default.

## Run with Docker

```bash
docker compose up --build
```

This mounts `./storage` to `/storage` in the container.

## Routes

- `/up` - health check
- `/page/Home` - default landing page
- `/edit/Home` - edit a page

## Environment

- `ADDR` - server address, default `:8080`
- `DB_PATH` - SQLite database path, default `/storage/wiki.db`
