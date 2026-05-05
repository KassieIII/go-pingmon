# pingmon

[![CI](https://github.com/KassieIII/go-pingmon/actions/workflows/ci.yml/badge.svg)](https://github.com/KassieIII/go-pingmon/actions/workflows/ci.yml)
[![Go Report Card](https://goreportcard.com/badge/github.com/KassieIII/go-pingmon)](https://goreportcard.com/report/github.com/KassieIII/go-pingmon)
[![GHCR](https://img.shields.io/badge/GHCR-go--pingmon-0f172a?logo=github)](https://github.com/KassieIII/go-pingmon/pkgs/container/go-pingmon)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

Concurrent uptime monitor with a CLI one-shot mode and a JSON HTTP API. Single
static binary, zero runtime dependencies, ~3 MB Docker image (distroless).

## Features

- Worker-pool HTTP checker with context cancellation
- One-shot CLI mode (CI-friendly: non-zero exit when any target is down)
- HTTP API mode with periodic re-checks and in-memory ring-buffer history
- Prometheus-compatible `/metrics` and `/healthz` endpoints for container probes
- Pure stdlib, no external dependencies
- `-race` clean test suite, `gofmt`/`go vet` enforced in CI, GHCR image publish

## Quick start

```bash
# one-shot probe (exits 1 if any target is down)
go run ./cmd/pingmon -targets="https://example.com,https://google.com"

# HTTP API on :8080, re-checks every 30s
go run ./cmd/pingmon -serve -addr=:8080 -interval=30s \
  -targets=urls.txt
```

`urls.txt` is one URL per line, `#` for comments.

## API

| Method | Path                       | Description                          |
| ------ | -------------------------- | ------------------------------------ |
| GET    | `/health`                  | Liveness probe                       |
| GET    | `/healthz`                 | Kubernetes/Docker-friendly alias     |
| GET    | `/metrics`                 | Prometheus text exposition           |
| GET    | `/api/results`             | Latest result for every target       |
| GET    | `/api/history?url=<url>`   | Historical results (capped at N=200) |

Example:

```bash
curl http://localhost:8080/api/results
```

```json
[
  {
    "target": { "name": "https://example.com", "url": "https://example.com" },
    "status_code": 200,
    "latency": 142318394,
    "up": true,
    "checked_at": "2026-04-28T09:14:02Z"
  }
]
```

Prometheus scrape example:

```bash
curl http://localhost:8080/metrics
```

```text
pingmon_targets_total 2
pingmon_target_up{target="https://example.com",url="https://example.com"} 1
pingmon_probe_latency_seconds{target="https://example.com",url="https://example.com"} 0.142318
pingmon_probe_status_code{target="https://example.com",url="https://example.com"} 200
```

## Flags

| Flag         | Default | Description                                       |
| ------------ | ------- | ------------------------------------------------- |
| `-serve`     | `false` | Run HTTP server instead of one-shot               |
| `-addr`      | `:8080` | HTTP listen address                               |
| `-interval`  | `30s`   | Re-check interval (server mode only)              |
| `-workers`   | `8`     | Concurrent worker count                           |
| `-timeout`   | `5s`    | Per-request timeout                               |
| `-targets`   | —       | Comma-separated URLs **or** path to a file of URLs |

## Docker

```bash
docker build -t pingmon .
docker run --rm -p 8080:8080 pingmon -serve -targets="https://example.com"
```

Every push to `main` publishes a container image to GHCR:

```bash
docker pull ghcr.io/kassieiii/go-pingmon:latest
```

## Development

```bash
make test   # go test -race ./...
make vet    # go vet ./...
make lint   # gofmt -l .
make build  # produces ./bin/pingmon
```

## License

MIT — see [LICENSE](LICENSE).
