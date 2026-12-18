# syntax=docker/dockerfile:1

FROM oven/bun:1.4.2 AS web
WORKDIR /src
COPY web/package.json web/bun.lock ./
RUN bun install --frozen-lockfile
COPY web/ .
RUN bun run build

FROM golang:1.27-alpine AS build
WORKDIR /src
RUN apk add --no-cache ca-certificates git
COPY go.mod ./
RUN go mod download
COPY --from=web /src/dist web/dist
COPY . .
ENV CGO_ENABLED=0 GOOS=linux
RUN go build -trimpath -ldflags="-s -w" -buildvcs=false -o /out/my-page .

FROM alpine:3.21
RUN apk add --no-cache ca-certificates && adduser -D -u 10001 mypage
WORKDIR /app
COPY --from=build /out/my-page ./my-page
RUN mkdir -p /data && chown mypage:mypage /data
USER mypage
VOLUME ["/data"]
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD wget -q -O - http://127.0.0.1:8080/api/health >/dev/null || exit 1
ENV MY_PAGE_TOKEN=mypage
CMD ["/app/my-page", "-addr", ":8080", "-file", "/data/bookmarks.json"]
