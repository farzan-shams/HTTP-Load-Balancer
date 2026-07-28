# HTTP Load Balancer

![CI](https://github.com/farzan-shams/loadbalancer/actions/workflows/ci.yml/badge.svg)
![Go Version](https://img.shields.io/badge/go-1.22%2B-00ADD8?logo=go)
![License](https://img.shields.io/badge/license-MIT-blue)

An HTTP reverse proxy and load balancer written in Go, using only the
standard library. Built as a portfolio project to demonstrate
networking, concurrency, and backend system design.

## Contents

- [Features](#features)
- [Project layout](#project-layout)
- [Running it locally](#running-it-locally)
- [Config reference](#config-reference-configjson)
- [Testing](#testing)
- [Demoing failure handling](#demoing-failure-handling-the-part-interviewers-care-about)
- [Design notes / known limitations](#design-notes--known-limitations)
- [License](#license)


## Features

- **Reverse proxy** — forwards requests to a pool of backend servers
- **Load balancing algorithms** — round robin and least connections
  (switchable via config, no code changes needed)
- **Active health checks** — background goroutine pings each
  backend's `/health` endpoint on an interval and marks it up/down
- **Automatic retry** — if a backend refuses/times out mid-request,
  the proxy transparently retries a different healthy backend before
  the client ever sees an error
- **Per-IP rate limiting** — token bucket algorithm, configurable
  rate and burst
- **Structured request logging** — JSON logs (method, path, client
  IP, status, latency) via `log/slog`
- **Gzip compression** — transparent response compression when the
  client sends `Accept-Encoding: gzip`
- **TLS termination** — optional, point it at a cert/key pair
- **Prometheus-format metrics** — `/metrics` endpoint exposing
  request counts, latency, backend health, and active connections
  per backend

## Project layout

```
loadbalancer/
├── .github/workflows/ci.yml   # CI: build, vet, test on every push/PR
├── .gitignore
├── LICENSE                     # MIT
├── Makefile                    # build/run/test shortcuts
├── main.go                     # wires everything together
├── config.json                 # example config
├── config/
│   ├── config.go                # JSON config loading + validation
│   └── config_test.go
├── balancer/
│   ├── balancer.go              # Backend type + round robin / least conns
│   └── balancer_test.go
├── health/health.go            # background health checker
├── proxy/proxy.go              # reverse proxy + retry logic (the core)
├── metrics/metrics.go          # Prometheus-format /metrics endpoint
├── middleware/
│   ├── ratelimit.go              # per-IP token bucket
│   ├── ratelimit_test.go
│   ├── logging.go                # structured access logs
│   └── gzip.go                   # response compression
└── backends/testbackend.go     # throwaway server for local demos
```

## Running it locally

Requires Go 1.22+.

**Option A — Makefile shortcuts:**
```bash
make demo  
```
Then in another terminal:
```bash
curl http://localhost:8080/
curl http://localhost:8080/metrics
```
When you're done: `make clean` (stops backends, removes binaries).

**Option B — manual steps:**

**1. Build everything:**
```bash
go build -o bin/loadbalancer main.go
go build -o bin/testbackend backends/testbackend.go
```

**2. Start a few fake backends to balance across:**
```bash
./bin/testbackend -port 9001 -name A &
./bin/testbackend -port 9002 -name B &
./bin/testbackend -port 9003 -name C &
```

**3. Start the load balancer:**
```bash
./bin/loadbalancer -config config.json
```

**4. Send traffic:**
```bash
curl http://localhost:8080/
curl http://localhost:8080/metrics
```

## Config reference (`config.json`)

| Field | Meaning | Default |
|---|---|---|
| `listen_addr` | address the LB listens on | `:8080` |
| `backends` | list of backend base URLs | *(required)* |
| `algorithm` | `round_robin` or `least_connections` | `round_robin` |
| `health_check_path` | path pinged for health | `/health` |
| `health_check_interval` | how often to check | `5s` |
| `health_check_timeout` | per-check timeout | `2s` |
| `backend_timeout` | per-request timeout to backend | `5s` |
| `max_retries` | retries against other backends before giving up | `0` |
| `rate_limit_per_second` | token refill rate per client IP | `50` |
| `rate_limit_burst` | max tokens per client IP | `100` |
| `enable_gzip` | compress responses | `false` |
| `tls.enabled` / `cert_file` / `key_file` | TLS termination | disabled |

## Testing

Unit tests cover the pure-logic pieces (balancing algorithms, rate
limiter, config validation) without needing real network calls:

```bash
make test          
make test-race     
                    
```

CI (`.github/workflows/ci.yml`) runs `gofmt -l`, `go vet`, a build,
and the race-enabled test suite on every push and pull request.

## Demoing failure handling (the part interviewers care about)

Kill one of the test backends mid-traffic and watch it recover:

```bash
# in one terminal, hammer the LB continuously
while true; do curl -s -o /dev/null -w "%{http_code}\n" http://localhost:8080/; sleep 0.2; done

# in another terminal, kill a backend
kill $(pgrep -f "testbackend -port 9002")
```

You'll see zero failed requests to the client — in-flight requests
retry against a different backend immediately, and the health checker
marks the dead backend down within one interval so it stops being
selected at all. Bring the backend back up and it's automatically
folded back into rotation once health checks pass again.

## Design notes / known limitations

- Request bodies are buffered in memory to support replay across
  retries. Fine for typical API payloads; very large uploads would
  want streaming (and would need to give up retry-on-failure for
  those requests).
- Retries only trigger on connection-level failures (refused, DNS,
  timeout) — a 5xx *returned by* a backend is treated as a valid
  response, not a proxy failure, and is passed through as-is. That's
  a deliberate choice: the LB shouldn't paper over application bugs.
- The `/metrics` endpoint is intentionally not rate-limited or
  gzipped, since it's meant for internal scraping (e.g. Prometheus)
  rather than end-user traffic.

## License

MIT — see [LICENSE](LICENSE). 
