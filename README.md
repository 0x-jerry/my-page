# My Page

A self-hosted bookmark homepage in one Go binary with an embedded Vite + Vue frontend. Bookmarks are stored in a single JSON file, so backup and migration only require copying that file.

## Features

- Public read-only homepage at `/` with search and optional groups
- Separate admin page at `/admin` for adding, editing, and deleting bookmarks
- Admin access requires no token by default; set an edit token to protect it
- Bookmarks stored in `bookmarks.json` on the server with atomic writes
- Go backend, Vue 3 + TypeScript frontend using Vue Router file-based routes, Bun for frontend tooling
- Frontend embedded in the Go binary
- Multi-stage Docker image, Compose example, and GitHub Actions workflows

## Quick start

Requirements: Go 1.27+ and Bun 1.4+.

```sh
make build
./my-page -addr 127.0.0.1:8080 -datadir data
```

The read-only public page is at http://127.0.0.1:8080. Manage bookmarks at http://127.0.0.1:8080/admin. With the default empty token, anyone who can reach the server can edit.

Set `MY_PAGE_TOKEN` before exposing the service, for example `MY_PAGE_TOKEN=$(openssl rand -hex 32) ./my-page`. With a token set, `/admin` requires it to unlock editing; an empty value allows everyone to edit without unlocking.

## Configuration

| Flag | Env | Default | Notes |
| --- | --- | --- | --- |
| `-addr` | none | `127.0.0.1:8080` | Listen address. |
| `-datadir` | none | `data` | Directory containing `bookmarks.json`. |
| `-token` | `MY_PAGE_TOKEN` | empty | Edit token. Empty allows anyone to edit. Env wins over the flag. |

Prefer the environment variable for the token because command-line flags can appear in process listings.

## Development

```sh
make dev
```

This starts the Go backend on `127.0.0.1:8080` with editing open by default, then Vite on `127.0.0.1:5173` with `/api` proxied to Go. The public page is at the Vite URL; the admin page is at `/admin` and is immediately editable.

Other targets:

- `make web`: install locked frontend dependencies and build `web/dist`
- `make build`: build the frontend, then the single `my-page` binary
- `make run`: run the backend with the default empty token (open editing)
- `make test`: run Go tests, frontend tests, and the TypeScript check
- `make clean`: remove runtime data and build output while keeping `web/dist/.gitkeep`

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
      MY_PAGE_TOKEN: ""
    volumes:
      - my-page-data:/data

volumes:
  my-page-data:
```

Set the token in the YAML to a generated value such as `openssl rand -hex 32` to require unlocking, then open http://127.0.0.1:8080/admin and unlock with it.

To build the image from this checkout instead of pulling it, add `--build`. The image runs as non-root UID `10001`, listens on `0.0.0.0:8080`, and stores bookmarks at `/data/bookmarks.json` in the `my-page-data` volume. If you use a bind mount instead of a named volume, make sure the host directory is writable by UID `10001`.

Leave `MY_PAGE_TOKEN` empty to allow anyone who can reach the server to edit.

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
| `GET` | `/api/config` | Public | `200 {"auth_required":true}` or `false` |
| `GET` | `/api/bookmarks` | Public | `200 {"bookmarks":[...]}` |
| `GET` | `/api/auth/check` | Token when configured | `204` |
| `POST` | `/api/bookmarks` | Token when configured | `201` created bookmark |
| `PUT` | `/api/bookmarks/{id}` | Token when configured | `200` updated bookmark |
| `PUT` | `/api/bookmarks/order` | Token when configured | `204` swap two bookmarks' order (`{"source_id":"...","target_id":"..."}`) |
| `POST` | `/api/bookmarks/import` | Token when configured | `200 {"bookmarks":[...]}` replace all from a backup file |
| `DELETE` | `/api/bookmarks/{id}` | Token when configured | `204` |

When a token is configured, protected requests send `Authorization: Bearer <token>`. Errors look like `{"error":"...","code":"..."}`.

Validation limits: title 1 to 200 characters, URL 2048 characters or fewer and `http`/`https` only, description up to 1000 characters, group up to 100 characters. Duplicate URLs are allowed.

## Security

- Anyone who can reach the server can read bookmarks. With the default empty token, anyone can also change them; set `MY_PAGE_TOKEN` to restrict editing to token holders.
- The public page never exposes edit controls.
- Tokens are compared in constant time and are never placed in URLs.
- When a token is configured, the admin page keeps it in `sessionStorage`, so closing the tab locks editing again.
- Bookmark text is rendered as text, never HTML. Links are restricted to `http` and `https` and open with `noopener noreferrer`.
- Put the service behind HTTPS when it is exposed beyond a trusted network.

## Testing

```sh
go test ./...
cd web && bun run test && bun run check
```

## CI

The Docker image workflow builds and publishes `ghcr.io/0x-jerry/my-page` on pushes to `main` and tags. The release workflow runs when a tag is pushed.
