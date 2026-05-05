package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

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
	mux.HandleFunc("/healthz", s.health)
	mux.HandleFunc("/metrics", s.metrics)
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

func (s *Server) metrics(w http.ResponseWriter, _ *http.Request) {
	latest := s.Store.Latest()
	w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
	fmt.Fprintln(w, "# HELP pingmon_targets_total Number of monitored targets with at least one probe result.")
	fmt.Fprintln(w, "# TYPE pingmon_targets_total gauge")
	fmt.Fprintf(w, "pingmon_targets_total %d\n", len(latest))
	fmt.Fprintln(w, "# HELP pingmon_target_up Whether the target was up on the latest probe (1 up, 0 down).")
	fmt.Fprintln(w, "# TYPE pingmon_target_up gauge")
	fmt.Fprintln(w, "# HELP pingmon_probe_latency_seconds Latest probe latency by target.")
	fmt.Fprintln(w, "# TYPE pingmon_probe_latency_seconds gauge")
	fmt.Fprintln(w, "# HELP pingmon_probe_status_code Latest HTTP status code by target.")
	fmt.Fprintln(w, "# TYPE pingmon_probe_status_code gauge")
	for _, result := range latest {
		labels := fmt.Sprintf(`target="%s",url="%s"`, escapeLabel(result.Target.Name), escapeLabel(result.Target.URL))
		up := 0
		if result.Up {
			up = 1
		}
		fmt.Fprintf(w, "pingmon_target_up{%s} %d\n", labels, up)
		fmt.Fprintf(w, "pingmon_probe_latency_seconds{%s} %.6f\n", labels, result.Latency.Seconds())
		fmt.Fprintf(w, "pingmon_probe_status_code{%s} %d\n", labels, result.StatusCode)
	}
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

func escapeLabel(value string) string {
	value = strings.ReplaceAll(value, `\`, `\\`)
	value = strings.ReplaceAll(value, "\n", `\n`)
	return strings.ReplaceAll(value, `"`, `\"`)
}
