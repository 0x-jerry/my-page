package server

import (
	"bytes"
	"io"
	"io/fs"
	"net/http"
	"path"
	"strings"
	"time"
)

func spaHandler(spa fs.FS) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		name := shellPath(spa, strings.TrimPrefix(r.URL.Path, "/"))
		f, err := spa.Open(name)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		defer f.Close()

		var modTime time.Time
		if st, err := f.Stat(); err == nil {
			modTime = st.ModTime()
		}
		setStaticHeaders(w, name)
		if rs, ok := f.(io.ReadSeeker); ok {
			http.ServeContent(w, r, name, modTime, rs)
			return
		}
		data, err := io.ReadAll(f)
		if err != nil {
			http.Error(w, "read asset", http.StatusInternalServerError)
			return
		}
		http.ServeContent(w, r, name, modTime, bytes.NewReader(data))
	})
}

func shellPath(spa fs.FS, name string) string {
	if name == "" {
		return "index.html"
	}
	if st, err := fs.Stat(spa, name); err == nil && !st.IsDir() {
		return name
	}
	return "index.html"
}

func setStaticHeaders(w http.ResponseWriter, name string) {
	if path.Ext(name) == ".webmanifest" {
		w.Header().Set("Content-Type", "application/manifest+json")
	}
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", cacheControlFor(name))
}

func cacheControlFor(name string) string {
	switch {
	case name == "index.html" || name == "sw.js" || name == "manifest.webmanifest":
		return "no-cache"
	case strings.HasPrefix(name, "assets/"):
		return "public, max-age=31536000, immutable"
	default:
		return "public, max-age=3600"
	}
}
