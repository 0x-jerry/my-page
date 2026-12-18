package server

import (
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"log"
	"net/http"

	"github.com/0x-jerry/my-page/internal/bookmarks"
	"github.com/0x-jerry/my-page/internal/server/middlewares"
)

const (
	maxBodyBytes   = 64 << 10
	maxImportBytes = 8 << 20
)

type Server struct {
	store *bookmarks.Store
	token []byte
	spa   fs.FS
}

func New(store *bookmarks.Store, token string, spa fs.FS) *Server {
	s := &Server{store: store, spa: spa}
	if token != "" {
		s.token = []byte(token)
	}
	return s
}

func (s *Server) Handler() http.Handler {
	api := http.NewServeMux()
	s.routes(api)

	apiChain := middlewares.Recovery(middlewares.Logging(api))
	staticChain := middlewares.Recovery(middlewares.Logging(spaHandler(s.spa)))

	mux := http.NewServeMux()
	mux.Handle("/api/", apiChain)
	mux.Handle("/", staticChain)
	return mux
}

func (s *Server) routes(mux *http.ServeMux) {
	requireEdit := middlewares.RequireEdit(s.token)

	mux.HandleFunc("GET /api/health", s.handleHealth)
	mux.HandleFunc("GET /api/config", s.handleConfig)
	mux.HandleFunc("GET /api/bookmarks", s.handleListBookmarks)
	mux.Handle("GET /api/auth/check", requireEdit(http.HandlerFunc(s.handleAuthCheck)))
	mux.Handle("POST /api/bookmarks", requireEdit(http.HandlerFunc(s.handleCreateBookmark)))
	mux.Handle("PUT /api/bookmarks/{id}", requireEdit(http.HandlerFunc(s.handleUpdateBookmark)))
	mux.Handle("PUT /api/bookmarks/order", requireEdit(http.HandlerFunc(s.handleReorderBookmarks)))
	mux.Handle("POST /api/bookmarks/import", requireEdit(http.HandlerFunc(s.handleImportBookmarks)))
	mux.Handle("DELETE /api/bookmarks/{id}", requireEdit(http.HandlerFunc(s.handleDeleteBookmark)))
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleConfig(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]bool{"auth_required": len(s.token) > 0})
}

func (s *Server) handleAuthCheck(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleListBookmarks(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"bookmarks": s.store.List()})
}

func (s *Server) handleCreateBookmark(w http.ResponseWriter, r *http.Request) {
	var input bookmarks.BookmarkInput
	if !decodeJSON(w, r, &input) {
		return
	}
	created, err := s.store.Create(input)
	if err != nil {
		s.bookmarkError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

func (s *Server) handleUpdateBookmark(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		writeAPIError(w, http.StatusBadRequest, codeValidationFailed, "id is required")
		return
	}
	var input bookmarks.BookmarkInput
	if !decodeJSON(w, r, &input) {
		return
	}
	updated, err := s.store.Update(id, input)
	if err != nil {
		s.bookmarkError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (s *Server) handleReorderBookmarks(w http.ResponseWriter, r *http.Request) {
	var input struct {
		SourceID string `json:"source_id"`
		TargetID string `json:"target_id"`
	}
	if !decodeJSON(w, r, &input) {
		return
	}
	if input.SourceID == "" || input.TargetID == "" {
		writeAPIError(w, http.StatusBadRequest, codeValidationFailed, "source_id and target_id are required")
		return
	}
	if err := s.store.SwapOrder(input.SourceID, input.TargetID); err != nil {
		s.bookmarkError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleImportBookmarks(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Version   int                  `json:"version"`
		Bookmarks []bookmarks.Bookmark `json:"bookmarks"`
	}
	if !decodeJSONLimit(w, r, &input, maxImportBytes) {
		return
	}
	if input.Version != bookmarks.FileVersion {
		writeAPIError(w, http.StatusBadRequest, codeValidationFailed, "unsupported file version")
		return
	}
	if err := s.store.Replace(input.Bookmarks); err != nil {
		s.bookmarkError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"bookmarks": s.store.List()})
}

func (s *Server) handleDeleteBookmark(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		writeAPIError(w, http.StatusBadRequest, codeValidationFailed, "id is required")
		return
	}
	if err := s.store.Delete(id); err != nil {
		s.bookmarkError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) bookmarkError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, bookmarks.ErrInvalid):
		writeAPIError(w, http.StatusBadRequest, codeValidationFailed, err.Error())
	case errors.Is(err, bookmarks.ErrNotFound):
		writeAPIError(w, http.StatusNotFound, codeNotFound, err.Error())
	default:
		log.Printf("bookmark store error: %v", err)
		writeAPIError(w, http.StatusInternalServerError, codeInternal, "internal server error")
	}
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	return decodeJSONLimit(w, r, dst, maxBodyBytes)
}

func decodeJSONLimit(w http.ResponseWriter, r *http.Request, dst any, limit int64) bool {
	r.Body = http.MaxBytesReader(w, r.Body, limit)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			writeAPIError(w, http.StatusRequestEntityTooLarge, codeRequestTooLarge, "request body is too large")
			return false
		}
		writeAPIError(w, http.StatusBadRequest, codeInvalidJSON, "invalid JSON body: "+err.Error())
		return false
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		writeAPIError(w, http.StatusBadRequest, codeInvalidJSON, "body must contain a single JSON object")
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("encode response: %v", err)
	}
}
