package store

import (
	"testing"
	"time"

	"github.com/KassieIII/go-pingmon/internal/check"
)

func mk(url string, up bool) check.Result {
	return check.Result{
		Target:    check.Target{Name: url, URL: url},
		Up:        up,
		CheckedAt: time.Now(),
	}
}

func TestAppendCapped(t *testing.T) {
	s := New(3)
	for i := 0; i < 5; i++ {
		s.Append(mk("u", i%2 == 0))
	}
	h := s.History("u")
	if len(h) != 3 {
		t.Fatalf("want 3, got %d", len(h))
	}
}

func TestLatestSorted(t *testing.T) {
	s := New(10)
	s.Append(mk("https://b.example", true))
	s.Append(mk("https://a.example", false))

	latest := s.Latest()
	if len(latest) != 2 {
		t.Fatalf("want 2, got %d", len(latest))
	}
	if latest[0].Target.Name != "https://a.example" {
		t.Fatalf("expected a first, got %s", latest[0].Target.Name)
	}
}

func TestAppendMany(t *testing.T) {
	s := New(10)
	s.AppendMany([]check.Result{mk("x", true), mk("x", false), mk("y", true)})
	if got := len(s.History("x")); got != 2 {
		t.Fatalf("history(x): want 2, got %d", got)
	}
	if got := len(s.History("y")); got != 1 {
		t.Fatalf("history(y): want 1, got %d", got)
	}
}

func TestHistoryReturnsCopy(t *testing.T) {
	s := New(5)
	s.Append(mk("z", true))
	h := s.History("z")
	h[0].Up = false
	again := s.History("z")
	if !again[0].Up {
		t.Fatalf("History should return a defensive copy")
	}
}
