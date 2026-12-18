.PHONY: build web run dev test clean

build: web
	go build -trimpath -ldflags="-s -w" -o my-page .

web:
	rm -rf web/dist
	cd web && bun install --frozen-lockfile && bun run build

run:
	go run . -addr 127.0.0.1:8080 -file data/bookmarks.json

dev:
	mkdir -p data
	@MY_PAGE_TOKEN=dev-token go run . -addr 127.0.0.1:8080 -file data/bookmarks.json & \
	BACKEND=$$!; \
	trap 'kill $$BACKEND 2>/dev/null' EXIT INT TERM; \
	cd web && bun run dev

test:
	go test ./...
	cd web && bun run test && bun run check

clean:
	rm -rf data my-page my-page.exe web/dist
	mkdir -p web/dist
	touch web/dist/.gitkeep
