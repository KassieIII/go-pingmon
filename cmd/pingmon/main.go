package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/KassieIII/go-pingmon/internal/api"
	"github.com/KassieIII/go-pingmon/internal/check"
	"github.com/KassieIII/go-pingmon/internal/store"
)

func main() {
	serve := flag.Bool("serve", false, "run HTTP API server")
	addr := flag.String("addr", ":8080", "HTTP listen address")
	interval := flag.Duration("interval", 30*time.Second, "check interval (server mode)")
	workers := flag.Int("workers", 8, "concurrent workers")
	timeout := flag.Duration("timeout", 5*time.Second, "request timeout")
	targetsFlag := flag.String("targets", "", "comma-separated URLs or path to a file with one URL per line")
	flag.Parse()

	targets, err := loadTargets(*targetsFlag)
	if err != nil {
		log.Fatalf("load targets: %v", err)
	}
	if len(targets) == 0 {
		log.Fatal("no targets provided; use -targets")
	}

	chk := check.New(*workers, *timeout)

	if *serve {
		runServer(*addr, *interval, chk, targets)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	results := chk.Run(ctx, targets)

	if err := json.NewEncoder(os.Stdout).Encode(results); err != nil {
		log.Fatal(err)
	}
	for _, r := range results {
		if !r.Up {
			os.Exit(1)
		}
	}
}

func loadTargets(spec string) ([]check.Target, error) {
	if spec == "" {
		return nil, nil
	}
	if info, err := os.Stat(spec); err == nil && !info.IsDir() {
		data, err := os.ReadFile(spec)
		if err != nil {
			return nil, err
		}
		return parseLines(string(data)), nil
	}
	return parseLines(strings.ReplaceAll(spec, ",", "\n")), nil
}

func parseLines(s string) []check.Target {
	var out []check.Target
	for _, line := range strings.Split(s, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		out = append(out, check.Target{Name: line, URL: line})
	}
	return out
}

func runServer(addr string, interval time.Duration, chk *check.Checker, targets []check.Target) {
	st := store.New(200)
	srv := api.New(st)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		st.AppendMany(chk.Run(ctx, targets))
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				st.AppendMany(chk.Run(ctx, targets))
			}
		}
	}()

	httpSrv := &http.Server{
		Addr:              addr,
		Handler:           srv.Routes(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigCh
		log.Println("shutting down")
		cancel()
		shutdownCtx, sc := context.WithTimeout(context.Background(), 5*time.Second)
		defer sc()
		_ = httpSrv.Shutdown(shutdownCtx)
	}()

	log.Printf("pingmon listening on %s, monitoring %d targets every %s", addr, len(targets), interval)
	if err := httpSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}
