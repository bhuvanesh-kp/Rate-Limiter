# Go Rate Limiter — Production-Grade Middleware

A production-ready **Token Bucket Rate Limiter** built in **Go** with the **Gin** framework.
The project ships as a full-stack, testable product: a Go backend exposing protected endpoints, a lightweight frontend dashboard to visualise traffic **before vs. after** the limiter is enabled, and a suite of load tests that prove the limiter actually does its job.

---

## 1. Introduction

Rate limiting is one of the most common building blocks in any modern backend system. It protects services from being overwhelmed by too many requests — whether from a buggy client, a burst of legitimate traffic, or an abusive actor.

This project implements a **Token Bucket Rate Limiter** as reusable Gin middleware. A token bucket refills at a fixed rate (e.g. `100 requests / minute`) and each incoming request consumes one token. If the bucket is empty, the request is rejected with **HTTP 429 Too Many Requests**.

**What you will learn / demonstrate by building this:**

- Concurrency-safe counters (`sync.Mutex` vs `sync/atomic`)
- Idiomatic Gin middleware patterns
- Time-based token refill algorithms
- Clean architecture with **dependency injection** so new strategies (sliding window, leaky bucket, Redis-backed) can be plugged in without touching handlers
- Observability (metrics, structured logs) suitable for production
- End-to-end load testing and a visual frontend to prove the improvement

---

## 2. Real-World Use Cases

Rate limiters are everywhere in production systems. This project mirrors patterns used by:

| Use case | Why a rate limiter is needed |
|---|---|
| **Public REST / GraphQL APIs** (Stripe, GitHub, Twitter) | Enforce per-API-key quotas and fair usage |
| **API Gateways** (Kong, AWS API Gateway) | Protect upstream microservices from traffic spikes |
| **Authentication / Login endpoints** | Throttle brute-force password and OTP attacks |
| **Payment & checkout flows** | Prevent card-testing fraud and duplicate submissions |
| **SMS / Email / Push notification senders** | Avoid spending money on abusive traffic |
| **LLM & AI inference endpoints** | Protect expensive GPU workloads from runaway clients |
| **SaaS multi-tenant platforms** | Enforce per-tenant subscription tier limits |

The default configuration — **100 requests / minute / client** — matches the typical "free tier" quota seen across these systems.

---

## 3. Project Architecture

The project follows **Clean / Hexagonal Architecture** with strict dependency inversion. Handlers depend on interfaces, not concrete implementations, so the rate-limiting strategy and storage backend are both swappable at startup via a DI container.

```
Go-Rate-Limiter/
├── cmd/
│   └── server/
│       └── main.go                 # Entry point, wires DI container, starts Gin
│
├── internal/
│   ├── config/
│   │   └── config.go               # Env-based config (rate, burst, backend, port)
│   │
│   ├── container/
│   │   └── container.go            # Dependency Injection container (constructor-based)
│   │
│   ├── ratelimiter/
│   │   ├── limiter.go              # Limiter interface  { Allow(key string) bool }
│   │   ├── token_bucket.go         # In-memory token bucket implementation
│   │   ├── sliding_window.go       # (pluggable) alternative strategy
│   │   ├── redis_bucket.go         # (pluggable) distributed backend
│   │   └── limiter_test.go         # Unit + concurrency tests
│   │
│   ├── middleware/
│   │   ├── ratelimit.go            # Gin middleware — depends on Limiter interface
│   │   └── ratelimit_test.go
│   │
│   ├── handler/
│   │   ├── api.go                  # Demo business endpoints (/api/ping, /api/data)
│   │   └── metrics.go              # /metrics endpoint for the frontend dashboard
│   │
│   ├── store/
│   │   ├── store.go                # KV store interface (Get/Set/Incr with TTL)
│   │   ├── memory_store.go         # sync.Map based, goroutine-safe
│   │   └── redis_store.go          # Redis based, for horizontal scaling
│   │
│   └── observability/
│       ├── logger.go               # Structured logging (zap / slog)
│       └── metrics.go              # Prometheus counters: allowed / blocked
│
├── web/                            # Frontend dashboard (static HTML + JS + Chart.js)
│   ├── index.html                  # "Before vs After" live visualization
│   ├── app.js                      # Hits /api/ping in a loop, charts 200s vs 429s
│   └── style.css
│
├── test/
│   ├── load_test.go                # Go-native concurrent load test (goroutines)
│   └── k6/
│       └── script.js               # k6 load script for reproducible benchmarks
│
├── docker-compose.yml              # App + Redis + Prometheus + Grafana (optional)
├── Dockerfile
├── Makefile                        # make run / make test / make load / make demo
├── go.mod
└── README.md
```

### Key design decisions

1. **`Limiter` interface** — the middleware never imports a concrete limiter. Swapping `TokenBucket` for `SlidingWindow` or `RedisBucket` is a one-line change in the DI container.
2. **`Store` interface** — separates *algorithm* from *storage*. The same token-bucket logic runs in-memory for single-node and on Redis for multi-node deployments.
3. **Constructor-based DI** — no global state, no `init()` magic. Every component receives its dependencies explicitly, which makes unit testing trivial (pass a mock).
4. **Middleware is stateless** — all state lives in the `Store`, so the app scales horizontally behind a load balancer.
5. **Observability first-class** — every allow/block decision increments a Prometheus counter, so the frontend and Grafana can both read from the same source of truth.

---

## 4. High-Level Diagram

### Request flow

```
                       ┌────────────────────────────-┐
                       │        Client / Browser     │
                       └──────────────┬──────────────┘
                                      │  HTTP Request
                                      ▼
                       ┌────────────────────────────-┐
                       │      Gin HTTP Router        │
                       └──────────────┬──────────────┘
                                      │
                                      ▼
                    ┌──────────────────────────────────┐
                    │   RateLimit Middleware (Gin)     │
                    │   ── depends on Limiter iface ── │
                    └──────┬─────────────────┬─────────┘
                           │                 │
                  Allow()=true         Allow()=false
                           │                 │
                           ▼                 ▼
                ┌──────────────────┐  ┌───────────────────┐
                │  Business        │  │  429 Too Many     │
                │  Handler         │  │  Requests         │
                │  (/api/ping …)   │  │  + Retry-After    │
                └────────┬─────────┘  └─────────┬─────────┘
                         │                      │
                         └──────────┬───────────┘
                                    ▼
                       ┌────────────────────────────┐
                       │  Metrics (Prometheus)      │
                       │  allowed_total /           │
                       │  blocked_total             │
                       └──────────────┬─────────────┘
                                      │
                                      ▼
                       ┌────────────────────────────┐
                       │  Frontend Dashboard        │
                       │  (Before vs After chart)   │
                       └────────────────────────────┘
```

### Component diagram (DI wiring)

```
           ┌─────────────────┐
           │     main.go     │
           └────────┬────────┘
                    │ builds
                    ▼
           ┌─────────────────┐
           │   Container     │
           └───┬────────┬────┘
               │        │
      provides │        │ provides
               ▼        ▼
    ┌──────────────┐  ┌──────────────┐
    │    Store     │  │   Limiter    │
    │  (interface) │◄─│  (interface) │
    └──────┬───────┘  └──────┬───────┘
           │                 │
   ┌───────┴────────┐   ┌────┴──────────┐
   │ MemoryStore    │   │ TokenBucket   │
   │ RedisStore     │   │ SlidingWindow │
   └────────────────┘   │ RedisBucket   │
                        └───────┬───────┘
                                │ injected into
                                ▼
                    ┌───────────────────────┐
                    │ RateLimit Middleware  │
                    └───────────┬───────────┘
                                │ registered on
                                ▼
                    ┌───────────────────────┐
                    │   Gin Engine / Router │
                    └───────────────────────┘
```

---

## 5. Tech Stack

| Layer | Choice | Why |
|---|---|---|
| Language | **Go 1.22+** | Native concurrency, tiny binaries, great for middleware |
| HTTP framework | **Gin** | Fast, idiomatic middleware model |
| Storage (single-node) | **sync.Map** + atomics | Zero dependencies, lock-free hot path |
| Storage (distributed) | **Redis** (`go-redis/v9`) | Proven horizontal scaling, atomic `INCR`/`EXPIRE` |
| Config | **Viper** or stdlib `flag` + env | 12-factor configuration |
| Logging | **slog** (stdlib) or **zap** | Structured, production-ready |
| Metrics | **Prometheus client** | Industry standard, pairs with Grafana |
| Testing | **stdlib `testing`** + **testify** | Unit, concurrent, and integration tests |
| Load testing | **k6** + native Go goroutine harness | Reproducible before/after benchmarks |
| Frontend | **Vanilla JS + Chart.js** | Zero build step, easy to demo |
| Containerization | **Docker + docker-compose** | One-command demo environment |

---

## 6. Demonstrable Deliverables

At the end of the build you will have:

1. **A running Go/Gin server** with `/api/ping` protected by the middleware.
2. **A toggle** (env var `RATE_LIMIT_ENABLED=true|false`) to turn the limiter on or off at startup — enabling a clean A/B comparison.
3. **A visual frontend dashboard** (`web/index.html`) — this is a first-class deliverable, not an afterthought. It must let any reviewer *see* the rate limiter working without reading a single line of Go. It includes:
   - **Traffic generator controls** — pick requests/second, total requests, concurrency, and target endpoint; fire a burst on demand.
   - **Live request stream** — each request is plotted the instant its response arrives, colour-coded 200 (green) vs 429 (red).
   - **A/B comparison view** — two side-by-side panels: *Before* (limiter off) and *After* (limiter on), so the improvement is visually undeniable.
   - **Real-time stats panel** showing the metrics that *improved* because of the limiter:
     - Total requests sent / succeeded / blocked
     - Success rate % and block rate %
     - Requests per second (actual throughput)
     - p50 / p95 / p99 response latency
     - Peak concurrent in-flight requests
     - Estimated backend CPU saved (blocked requests × avg handler cost)
     - Effective rate vs configured rate (e.g. `98 rpm / 100 rpm`)
   - **Time-series charts** (Chart.js) for: response codes over time, latency over time, and token-bucket fill level over time.
   - **Export button** — download the current session's stats as JSON/CSV for sharing in PRs or demos.
   - **Zero build step** — plain HTML + vanilla JS + Chart.js via CDN, served directly by the Gin server so `go run ./cmd/server` is the only command needed to see the dashboard.
4. **Automated tests**
   - Unit tests for the token bucket algorithm
   - Concurrency tests (1000 goroutines) to prove thread safety
   - Integration tests against the live Gin router
   - A k6 load script for reproducible benchmarks
5. **Prometheus metrics** exposed at `/metrics` and a pre-wired Grafana dashboard (via docker-compose).

---

## 7. Getting Started (what the final project will look like)

```bash
# clone & run
git clone <repo>
cd Go-Rate-Limiter

# run with limiter DISABLED (baseline)
RATE_LIMIT_ENABLED=false make run

# run with limiter ENABLED (100 req/min)
RATE_LIMIT_ENABLED=true RATE_LIMIT_RPM=100 make run

# open the demo dashboard
open http://localhost:8080/

# run the full test suite
make test

# run the k6 load benchmark
make load

# run the full stack (app + redis + prometheus + grafana)
docker-compose up
```

---

## 8. Extensibility Roadmap (why DI matters)

Because every component is behind an interface, the following features can be added **without modifying existing code** (Open/Closed Principle):

- [ ] Sliding-window log algorithm
- [ ] Leaky bucket algorithm
- [ ] Distributed limiter backed by Redis / Memcached
- [ ] Per-user / per-API-key / per-IP keying strategies (pluggable `KeyFunc`)
- [ ] Tiered quotas (free / pro / enterprise) read from a DB
- [ ] Circuit breaker + rate limiter composition
- [ ] gRPC interceptor variant of the same middleware
- [ ] JWT-claim based limits

Each of these is a new file implementing an existing interface — the DI container is the only place that changes.

---

## 9. Concepts Covered

- Concurrency-safe counters — `sync.Mutex` vs `sync/atomic`
- Go middleware patterns in Gin
- Token bucket algorithm and time-based refills
- Clean architecture and dependency injection in Go
- Production observability (structured logs + Prometheus metrics)
- Load testing and empirical validation of backend protection
