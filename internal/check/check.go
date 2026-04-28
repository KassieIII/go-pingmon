package check

import (
	"context"
	"net/http"
	"sync"
	"time"
)

// Target is a single endpoint to probe.
type Target struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

// Result is the outcome of a single probe.
type Result struct {
	Target     Target        `json:"target"`
	StatusCode int           `json:"status_code"`
	Latency    time.Duration `json:"latency"`
	Up         bool          `json:"up"`
	Error      string        `json:"error,omitempty"`
	CheckedAt  time.Time     `json:"checked_at"`
}

// Checker runs HTTP probes against targets using a worker pool.
type Checker struct {
	Client  *http.Client
	Workers int
	Timeout time.Duration
}

// New returns a Checker with the given worker count and per-request timeout.
func New(workers int, timeout time.Duration) *Checker {
	if workers <= 0 {
		workers = 8
	}
	if timeout <= 0 {
		timeout = 5 * time.Second
	}
	return &Checker{
		Client:  &http.Client{Timeout: timeout},
		Workers: workers,
		Timeout: timeout,
	}
}

// Run probes every target concurrently and returns the collected results.
// Cancellation of ctx aborts in-flight requests.
func (c *Checker) Run(ctx context.Context, targets []Target) []Result {
	if len(targets) == 0 {
		return nil
	}

	jobs := make(chan Target)
	results := make(chan Result)

	var wg sync.WaitGroup
	for i := 0; i < c.Workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for t := range jobs {
				results <- c.probe(ctx, t)
			}
		}()
	}

	go func() {
		defer close(jobs)
		for _, t := range targets {
			select {
			case <-ctx.Done():
				return
			case jobs <- t:
			}
		}
	}()

	go func() {
		wg.Wait()
		close(results)
	}()

	out := make([]Result, 0, len(targets))
	for r := range results {
		out = append(out, r)
	}
	return out
}

func (c *Checker) probe(ctx context.Context, t Target) Result {
	start := time.Now()
	res := Result{Target: t, CheckedAt: start.UTC()}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, t.URL, nil)
	if err != nil {
		res.Error = err.Error()
		res.Latency = time.Since(start)
		return res
	}
	req.Header.Set("User-Agent", "pingmon/1.0")

	resp, err := c.Client.Do(req)
	res.Latency = time.Since(start)
	if err != nil {
		res.Error = err.Error()
		return res
	}
	defer resp.Body.Close()

	res.StatusCode = resp.StatusCode
	res.Up = resp.StatusCode >= 200 && resp.StatusCode < 400
	return res
}
