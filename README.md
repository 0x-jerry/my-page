# My Page

A self-hosted bookmark homepage in one Go binary with an embedded Vue frontend.
Bookmarks are stored in a JSON file. Reading is public; editing requires an edit token.

## Docker

```yaml
services:
  my-page:
    image: ghcr.io/0x-jerry/my-page:latest
    restart: unless-stopped
    ports:
      - "8080:8080"
    environment:
      MY_PAGE_TOKEN: change-me
    volumes:
      - my-page-data:/data

volumes:
  my-page-data:
```

Run `docker compose up -d`, then open http://127.0.0.1:8080. Generate a real token with `openssl rand -hex 32`. If `MY_PAGE_TOKEN` is empty, the page is read-only and editing is disabled. Bookmarks live at `/data/bookmarks.json` in the `my-page-data` volume.
