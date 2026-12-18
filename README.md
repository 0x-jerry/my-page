# My Page

A self-hosted bookmark homepage in one Go binary with an embedded Vite + Vue frontend. Bookmarks live in a single JSON file, so backup and migration are just copying that file.

## Features

- Public read-only homepage at `/` with search and optional groups
- Separate admin page at `/admin` for adding, editing, and deleting bookmarks
- Admin access requires an edit token
- Bookmarks stored in `bookmarks.json` on the server with atomic writes
- Go backend, Vue 3 + TypeScript frontend with Vue Router file-based routes, Bun for frontend tooling
- Frontend embedded in the Go binary
- Multi-stage Docker image, Compose example, and GitHub Actions workflows

## Quick start

Requirements: Go 1.27+ and Bun 1.4+.

```sh
make build
./my-page -addr 127.0.0.1:8080 -datadir data
```

Open http://127.0.0.1:8080 for the read-only public page. Open http://127.0.0.1:8080/admin and enter `mypage` to manage bookmarks.

The default token is `mypage`. Set `MY_PAGE_TOKEN` to a stronger value before exposing the service, for example `MY_PAGE_TOKEN=$(openssl rand -hex 32) ./my-page`. Set `MY_PAGE_TOKEN` to an empty value to disable editing: edit endpoints return `403` and `/admin` reports that editing is disabled.

## Configuration

| Flag | Env | Default | Notes |
| --- | --- | --- | --- |
| `-addr` | — | `127.0.0.1:8080` | Listen address. |
| `-datadir` | — | `data` | Directory containing `bookmarks.json`. |
| `-token` | `MY_PAGE_TOKEN` | `mypage` | Edit token. Env wins over the flag, including an empty value to disable editing. |

Prefer the environment variable for the token because command-line flags can appear in process listings.

## Development

```sh
make dev
```

This starts the Go backend on `127.0.0.1:8080` with the fixed dev token `mypage`, then Vite on `127.0.0.1:5173` with `/api` proxied to Go. The public page is at the Vite URL; the admin page is at `/admin` and unlocks with `mypage`.

Other targets:

- `make web` — install locked frontend dependencies and build `web/dist`
- `make build` — build the frontend, then the single `my-page` binary
- `make run` — run the backend with the default token `mypage`
- `make test` — run Go tests, frontend tests, and the TypeScript check
- `make clean` — remove runtime data and build output while keeping `web/dist/.gitkeep`

## Docker

Save this as `docker-compose.yml` and run `docker compose up -d`:

```yaml
services:
  my-page:
    image: ghcr.io/0x-jerry/my-page:latest
    restart: unless-stopped
    ports:
      - "8080:8080"
    environment:
      MY_PAGE_TOKEN: mypage
    volumes:
      - my-page-data:/data

volumes:
  my-page-data:
```

The default token is `mypage`. Change it with a generated value such as `openssl rand -hex 32`, then open http://127.0.0.1:8080/admin and unlock with that token.

To build the image from this checkout instead of pulling it, add `--build`. The image runs as non-root UID `10001`, listens on `0.0.0.0:8080`, and stores bookmarks at `/data/bookmarks.json` in the `my-page-data` volume. If you use a bind mount instead of a named volume, make sure the host directory is writable by UID `10001`.

Set `MY_PAGE_TOKEN` to an empty value for a read-only public page.

## Data

Bookmarks are stored in one JSON file:

```json
{
  "version": 1,
  "bookmarks": [
    {
      "id": "a1b2c3d4e5f60718",
      "title": "Example",
      "url": "https://example.com/",
      "description": "",
      "group": "",
      "order": 1,
      "created_at": "2025-01-01T00:00:00Z",
      "updated_at": "2025-01-01T00:00:00Z"
    }
  ]
}
```

- `order` controls display order (1-based, contiguous). Editing a bookmark keeps its position; dragging a card onto another swaps their `order` values.
- An empty `group` means ungrouped; groups are displayed alphabetically and ungrouped links come last.
- Writes go to a temporary file in the same directory and are renamed into place, so a crash should not leave a half-written data file.
- The file is loaded at startup. Malformed JSON, unsupported versions, duplicate IDs, or invalid bookmark records stop startup with an error and leave the file untouched.
- Run one server process per data file. There is no cross-process file locking.
- To back up, copy `bookmarks.json` while the service is stopped or after a write completes.

## API

| Method | Path | Access | Result |
| --- | --- | --- | --- |
| `GET` | `/api/health` | Public | `200 {"status":"ok"}` |
| `GET` | `/api/config` | Public | `200 {"editable":true}` or `false` |
| `GET` | `/api/bookmarks` | Public | `200 {"bookmarks":[...]}` |
| `GET` | `/api/auth/check` | Token | `204` |
| `POST` | `/api/bookmarks` | Token | `201` created bookmark |
| `PUT` | `/api/bookmarks/{id}` | Token | `200` updated bookmark |
| `PUT` | `/api/bookmarks/order` | Token | `204` swap two bookmarks' order (`{"source_id":"...","target_id":"..."}`) |
| `POST` | `/api/bookmarks/import` | Token | `200 {"bookmarks":[...]}` replace all from a backup file |
| `DELETE` | `/api/bookmarks/{id}` | Token | `204` |

Protected requests send `Authorization: Bearer <token>`. Errors look like `{"error":"...","code":"..."}`.

Validation limits: title 1–200 characters, URL 2048 characters or fewer and `http`/`https` only, description up to 1000 characters, group up to 100 characters. Duplicate URLs are allowed.

## Security

- Anyone who can reach the server can read bookmarks. Only token holders can change them through `/admin`.
- The public page never exposes edit controls.
- The default token is `mypage`. Change it before exposing the service.
- If no token is configured, edits are disabled rather than left open.
- Tokens are compared in constant time and are never placed in URLs.
- The admin page keeps the token in `sessionStorage`, so closing the tab locks editing again.
- Bookmark text is rendered as text, never HTML. Links are restricted to `http` and `https` and open with `noopener noreferrer`.
- Put the service behind HTTPS when it is exposed beyond a trusted network.

## Testing

```sh
go test ./...
cd web && bun run test && bun run check
```

The Docker image workflow builds and publishes `ghcr.io/0x-jerry/my-page` on pushes to `main` and tags. The release workflow runs on tags.
