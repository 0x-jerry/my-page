package main

import (
	"context"
	"embed"
	"errors"
	"flag"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/0x-jerry/my-page/internal/bookmarks"
	"github.com/0x-jerry/my-page/internal/config"
	"github.com/0x-jerry/my-page/internal/server"
)

//go:embed all:web/dist
var distFS embed.FS

func main() {
	cfg, err := config.Parse(os.Args[1:])
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return
		}
		log.Fatalf("config: %v", err)
	}

	store, err := bookmarks.Open(filepath.Join(cfg.DataDir, "bookmarks.json"))
	if err != nil {
		log.Fatalf("open bookmarks: %v", err)
	}

	dist, err := fs.Sub(distFS, "web/dist")
	if err != nil {
		log.Fatalf("embedded web/dist: %v", err)
	}
	if _, err := fs.Stat(dist, "index.html"); err != nil {
		log.Print("warning: embedded frontend index.html is missing; run make web")
	}

	srv := server.New(store, cfg.Token, dist)
	httpSrv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() { errCh <- httpSrv.ListenAndServe() }()
	log.Printf("my-page listening on http://%s", cfg.Addr)

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)

	select {
	case err := <-errCh:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("http server: %v", err)
		}
	case <-sig:
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := httpSrv.Shutdown(ctx); err != nil {
		log.Printf("shutdown: %v", err)
	}
	log.Print("shutdown complete")
}
