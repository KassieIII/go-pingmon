package api

import (
	"encoding/json"
	"net/http"

	"github.com/KassieIII/go-pingmon/internal/store"
)

// Server exposes the in-memory result store via JSON HTTP endpoints.
type Server struct {
	Store *store.Store
}

// New constructs a Server backed by s.
func New(s *store.Store) *Server {
	return &Server{Store: s}
}

// Routes returns an http.Handler with all endpoints registered.
func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", s.health)
	mux.HandleFunc("/api/results", s.results)
	mux.HandleFunc("/api/history", s.history)
	return mux
}

func (s *Server) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) results(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.Store.Latest())
}

func (s *Server) history(w http.ResponseWriter, r *http.Request) {
	url := r.URL.Query().Get("url")
	if url == "" {
		http.Error(w, "missing url query parameter", http.StatusBadRequest)
		return
	}
	writeJSON(w, http.StatusOK, s.Store.History(url))
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
