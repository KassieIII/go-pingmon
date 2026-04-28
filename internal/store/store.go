package store

import (
	"sort"
	"sync"

	"github.com/KassieIII/go-pingmon/internal/check"
)

// Store keeps a bounded history of results per target URL.
type Store struct {
	mu      sync.RWMutex
	results map[string][]check.Result
	max     int
}

// New creates a Store that keeps at most maxPerTarget results per target URL.
func New(maxPerTarget int) *Store {
	if maxPerTarget <= 0 {
		maxPerTarget = 100
	}
	return &Store{
		results: make(map[string][]check.Result),
		max:     maxPerTarget,
	}
}

// Append stores a result, dropping the oldest entry if the per-target cap is hit.
func (s *Store) Append(r check.Result) {
	s.mu.Lock()
	defer s.mu.Unlock()
	list := append(s.results[r.Target.URL], r)
	if len(list) > s.max {
		list = list[len(list)-s.max:]
	}
	s.results[r.Target.URL] = list
}

// AppendMany is a convenience wrapper around Append for batches.
func (s *Store) AppendMany(rs []check.Result) {
	for _, r := range rs {
		s.Append(r)
	}
}

// Latest returns the most recent result per target, sorted by target name.
func (s *Store) Latest() []check.Result {
	s.mu.RLock()
	defer s.mu.RUnlock()

	out := make([]check.Result, 0, len(s.results))
	for _, list := range s.results {
		if len(list) > 0 {
			out = append(out, list[len(list)-1])
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Target.Name < out[j].Target.Name
	})
	return out
}

// History returns a copy of the stored results for url (oldest first).
func (s *Store) History(url string) []check.Result {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := s.results[url]
	cp := make([]check.Result, len(list))
	copy(cp, list)
	return cp
}
