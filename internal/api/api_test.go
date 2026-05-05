package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/KassieIII/go-pingmon/internal/check"
	"github.com/KassieIII/go-pingmon/internal/store"
)

func TestHealth(t *testing.T) {
	s := New(store.New(10))
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	s.Routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", rec.Code)
	}
	var body map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["status"] != "ok" {
		t.Fatalf("want status=ok, got %q", body["status"])
	}
}

func TestHealthzAlias(t *testing.T) {
	s := New(store.New(10))
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	s.Routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", rec.Code)
	}
}

func TestMetrics(t *testing.T) {
	st := store.New(10)
	st.Append(check.Result{Target: check.Target{Name: "api", URL: "http://api"}, StatusCode: 200, Up: true})
	s := New(st)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	s.Routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", rec.Code)
	}
	if got := rec.Header().Get("Content-Type"); !strings.Contains(got, "text/plain") {
		t.Fatalf("want text/plain content type, got %q", got)
	}
	body := rec.Body.String()
	for _, want := range []string{
		"pingmon_targets_total 1",
		`pingmon_target_up{target="api",url="http://api"} 1`,
		`pingmon_probe_status_code{target="api",url="http://api"} 200`,
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("metrics body missing %q:\n%s", want, body)
		}
	}
}

func TestResults(t *testing.T) {
	st := store.New(10)
	st.Append(check.Result{Target: check.Target{Name: "x", URL: "http://x"}, Up: true})
	s := New(st)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/results", nil)
	s.Routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", rec.Code)
	}
	var got []check.Result
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || !got[0].Up {
		t.Fatalf("unexpected results: %+v", got)
	}
}

func TestHistoryMissingURL(t *testing.T) {
	s := New(store.New(10))
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/history", nil)
	s.Routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", rec.Code)
	}
}

func TestHistoryReturns(t *testing.T) {
	st := store.New(10)
	st.Append(check.Result{Target: check.Target{Name: "y", URL: "http://y"}, Up: true})
	st.Append(check.Result{Target: check.Target{Name: "y", URL: "http://y"}, Up: false})
	s := New(st)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/history?url=http://y", nil)
	s.Routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", rec.Code)
	}
	var got []check.Result
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("want 2, got %d", len(got))
	}
}
