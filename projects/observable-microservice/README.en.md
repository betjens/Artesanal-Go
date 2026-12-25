# Observable Microservice

> 🌐 **Language / Idioma:** [Español](README.md) | **English**

## Scope and Requirements

HTTP inventory reservation microservice structured around **Hexagonal Architecture (Ports and Adapters)** integrating the three pillars of observability (structured JSON logging, Prometheus/`expvar` metrics, and local W3C `traceparent` distributed tracing), strict `/livez` vs `/readyz` probe separation, and *Load Shedding*.

- **Requirements:** Go 1.27 (`module artesanal-go`). 100% standard library (`net/http`, `log/slog`, `expvar`, `sync/atomic`, `crypto/rand`), zero external dependencies, and zero mutable global variables.

## Architecture

```text
Inbound HTTP Adapter (http_adapter.go)
   ├─► W3C traceparent middleware + JSON slog + atomic/expvar metrics
   ├─► Health Probes: GET /livez (process liveness) vs GET /readyz (dependency readiness)
   ├─► Telemetry: GET /metrics, GET /debug/vars-custom, GET /traces
   └─► Load Shedding (bounded maxInFlight semaphore -> 503 + Retry-After)
          │
          ▼
Pure Domain Core (domain.go)
   ├─► Reservation entity + business errors
   ├─► ReservationService use case
   └─► Outbound Port: InventoryRepository interface
          │
          ▼
Outbound Adapters (observability.go + domain.go)
   ├─► TracedInventoryRepository decorator (emits child spans repo.reserve / repo.get_reservation)
   └─► Concurrent fake MemoryInventoryRepository (with setHealthy(bool) toggle)
```

## Design Decisions

1. **Telemetry-free domain core:** `ReservationService` and `Reservation` never import `net/http`, `log/slog`, or `expvar`. Child span recording (`repo.reserve`) happens inside the `TracedInventoryRepository` decorator wrapping `InventoryRepository`, keeping hexagonal boundaries pure.
2. **Strict `/livez` vs `/readyz` separation:** when `MemoryInventoryRepository` flips to `setHealthy(false)`, `GET /readyz` returns `503 Service Unavailable` to drain load-balancer traffic, while `GET /livez` continues returning `200 OK` so orchestrators do not trigger cascading container restart storms during transient database outages.
3. **Zero global `expvar` state:** `ServiceTelemetry` instantiates `*expvar.Int` and `*expvar.Map` directly via `new(...)` rather than global `expvar.Publish`, avoiding test collisions under parallel execution.
4. **Probe-safe Load Shedding:** the concurrency semaphore protects business routes (`POST /reservations`, `GET /reservations/{id}`) by shedding excess load with immediate `503` responses while keeping `/livez`, `/readyz`, and `/metrics` responsive for operators.

## Combined Concepts

- [Hexagonal Architecture (Ports and Adapters)](../../13-resilience-scalability/hexagonal-service/README.en.md)
- [Load Shedding and Liveness vs Readiness Separation](../../13-resilience-scalability/throttle-debounce-shedding/README.en.md)
- [Structured JSON Logging and Prometheus Metrics](../../14-observability/observable-api/README.en.md)
- [W3C Traceparent Parent-Child Spans and expvar](../../14-observability/tracing-expvar/README.en.md)

## Real-World Use Cases

- **Mission-critical inventory, order, and booking microservices (Hexagonal + 3 Pillars):** keeping domain rules 100% pure and unit-testable in microseconds while adapters inject correlated JSON logs, Prometheus/`expvar` counters, and parent-child spans.
- **Kubernetes deployments immune to restart storms (`/livez` vs `/readyz`):** removing pods from Service load balancing during database outages (`/readyz -> 503`) without causing kubelet to kill and restart healthy processes (`/livez -> 200`).
- **Traffic-surge survival (`503` Load Shedding + `Retry-After`):** capping concurrent in-flight business requests to preserve tail latency while keeping operational endpoints (`/metrics`, `/traces`) responsive.

## Running Locally

From the repository root:

```powershell
go run ./projects/observable-microservice
```

Listens on `:8092` by default (configurable via `MICROSERVICE_ADDR`) with `ReadHeaderTimeout: 5s`, `ReadTimeout: 10s`, `WriteTimeout: 10s`, `IdleTimeout: 60s`, and graceful shutdown via `signal.NotifyContext`.

Manual verification from another terminal:

```powershell
$res = Invoke-RestMethod -Method Post -Uri http://localhost:8092/reservations `
  -ContentType 'application/json' `
  -Headers @{ traceparent = '00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01' } `
  -Body '{"sku":"SKU-GO-BOOK","customer_id":"ana","quantity":2}'

Invoke-RestMethod -Uri "http://localhost:8092/reservations/$($res.id)"
Invoke-RestMethod -Uri http://localhost:8092/livez
Invoke-RestMethod -Uri http://localhost:8092/readyz
Invoke-RestMethod -Uri http://localhost:8092/metrics
Invoke-RestMethod -Uri http://localhost:8092/debug/vars-custom
Invoke-RestMethod -Uri http://localhost:8092/traces
```

## Tests

```powershell
go test -v -race -cover ./projects/observable-microservice
```

`service_test.go` deterministically verifies (using channel synchronization with zero wall-clock sleeps):
- Reservation creation and retrieval (`201`, `200`), domain errors (`404`, `409`), Prometheus output (`/metrics`), `expvar` JSON (`/debug/vars-custom`), and structured JSON logs carrying `trace_id`.
- Exact parent-child span hierarchy (`HTTP POST /reservations` -> `repo.reserve`) preserving incoming W3C `trace_id` and linking `ParentSpanID`.
- `200 OK` on `/livez` paired with `503 Service Unavailable` on `/readyz` when degrading repository health via `setHealthy(false)`.
- Deterministic *Load Shedding* (`503` + `Retry-After: 1`) when `MaxInFlight` is saturated.

## Observability and Security

- **Integrated three pillars:** every request emits a JSON `slog` entry with `trace_id` and `span_id`, increments atomic and `expvar` HTTP status counters, and records inspectable spans at `GET /traces`.
- **Defensive input decoding:** `http.MaxBytesReader` caps JSON payloads at 4 KiB and `DisallowUnknownFields()` rejects unexpected fields with `400 Bad Request`.
- **Full `http.Server` timeouts:** configured explicitly to protect network descriptors.

## Explicit Local/Fake Boundaries

- `MemoryInventoryRepository` and `TraceCollector` live in process memory: stock, reservations, and the ring buffer of spans reset on restart.
- `TraceCollector` serves as a self-contained pure-Go substitute for an external OTLP or Jaeger collector; in production, spans would be exported asynchronously out of process.

## Bibliography

See the [Bibliographic catalog](../../references/books.en.md):
- **Book 07 — *Cloud Native Go* (Matthew A. Titmus):** Ch. 8 (*Hexagonal Architecture*), Ch. 9 (*Resilience, Load Shedding & Health Checks*), and Ch. 11 (*Observability & Telemetry*).
- **Book 09 — *Let's Go Further* (Alex Edwards):** Ch. 3 (*JSON Decoding*), Ch. 12 (*Graceful Shutdown*), and Ch. 15 (*Metrics with expvar*).
- **Book 03 — *Distributed Services with Go* (Travis Jeffery):** Ch. 5 (*Observability: Metrics, Structured Logs & Traces*).
