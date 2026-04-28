package check

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestCheckerUp(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	c := New(2, 2*time.Second)
	results := c.Run(context.Background(), []Target{{Name: "ok", URL: srv.URL}})

	if len(results) != 1 {
		t.Fatalf("want 1 result, got %d", len(results))
	}
	if !results[0].Up {
		t.Fatalf("expected up, got %+v", results[0])
	}
	if results[0].StatusCode != http.StatusOK {
		t.Fatalf("want 200, got %d", results[0].StatusCode)
	}
}

func TestCheckerDown(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	c := New(1, 2*time.Second)
	results := c.Run(context.Background(), []Target{{Name: "boom", URL: srv.URL}})

	if results[0].Up {
		t.Fatalf("expected down, got %+v", results[0])
	}
	if results[0].StatusCode != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d", results[0].StatusCode)
	}
}

func TestCheckerInvalidURL(t *testing.T) {
	c := New(1, 500*time.Millisecond)
	results := c.Run(context.Background(), []Target{{Name: "bad", URL: "http://127.0.0.1:1"}})

	if results[0].Up {
		t.Fatalf("expected down")
	}
	if results[0].Error == "" {
		t.Fatalf("expected error message, got empty")
	}
}

func TestCheckerMany(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	c := New(4, time.Second)
	targets := make([]Target, 12)
	for i := range targets {
		targets[i] = Target{Name: "t", URL: srv.URL}
	}

	results := c.Run(context.Background(), targets)
	if len(results) != 12 {
		t.Fatalf("want 12 results, got %d", len(results))
	}
	for _, r := range results {
		if !r.Up {
			t.Fatalf("expected all up, got %+v", r)
		}
	}
}

func TestCheckerEmpty(t *testing.T) {
	c := New(2, time.Second)
	if got := c.Run(context.Background(), nil); got != nil {
		t.Fatalf("want nil, got %+v", got)
	}
}
