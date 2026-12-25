# 14 — Observability (`14-observability`)

> 🌐 **Language / Idioma:** [Español](README.md) | **English**

## Pedagogical Goal

Instrument the three pillars of observability in standard Go services without requiring external collectors to learn or verify their behavior: **structured JSON logging (`log/slog`)**, **HTTP metrics in both Prometheus text format and `expvar`**, and **distributed tracing with W3C `traceparent` propagation and a hierarchical parent-child span tree**.

## Concepts and Recommended Order

| Order | Concept | Level | Status |
|---|---|---|---|
| 1 | [Observable Service: JSON `slog`, `/metrics`, `/version`, and Feature Flags (`observable-api`)](observable-api/README.en.md) | Deep Dive | Implemented and tested |
| 2 | [`expvar` Metrics and W3C Tracing with a Fake Collector (`tracing-expvar`)](tracing-expvar/README.en.md) | Deep Dive / Advanced | Implemented and tested |

## Prerequisites

- [11 — Web Development](../11-web-development/README.en.md) and [04 — Concurrency](../04-concurrency/README.en.md).

## Real-World Use Cases

- **Centralized structured logging and safe request correlation (`observable-api` with `log/slog`):** feeding log pipelines (Loki, Cloud Logging, ELK) with exact HTTP status codes captured via `statusWriter` and sanitized `X-Trace-ID` headers free from log-injection risks.
- **SLO alerting, rollout verification, and canary toggles (`/metrics`, `/version`, `/feature`):** serving lock-free Prometheus text counters (`atomic.Uint64`) for error-rate alerts, confirming exact `-ldflags` build stamps post-deploy, and gating features via environment configuration.
- **Multi-stage latency root-cause analysis with W3C `traceparent` (`tracing-expvar`):** pinpointing where latency accumulates across API Gateway -> HTTP handler -> SQL repository -> outbound HTTP calls using parent-child span trees verified deterministically in CI via `FakeTraceCollector`.
- **Private runtime and status diagnostics (encapsulated `expvar`):** internal admin endpoints exposing live JSON status-code maps (`expvar.Map`) and goroutine counts (`runtime.NumGoroutine()`) without mutable package globals polluting parallel test suites.

## Architectural Thinking

- **Correlation vs Tracing:** a flat ID in logs answers *which log lines belong to the same request*; a hierarchical parent-child *span* tree with `traceparent` answers *where time was spent inside that request and across downstream services*.
- **Encapsulation:** both atomic counters and `expvar` variables are instantiated per handler/server rather than as package globals, keeping tests hermetic and parallelizable.

## Running and Testing

From the repository root:

```powershell
Copy-Item .env.example .env
go test -v -cover ./14-observability/...
```

## External Dependencies and Fakes

- **External dependencies:** None (`log/slog`, `expvar`, `sync/atomic`, `net/http`).
- **Included fake:** `FakeTraceCollector` in `tracing-expvar` records parent-child spans in memory while validating the W3C `traceparent` standard without needing an OpenTelemetry Collector or Jaeger instance.

## Related Sections and References

- Deployed and verified in: [15 — Configuration and Deployment](../15-configuration-deployment/README.en.md) and applied in [Cloud Native KV](../projects/cloud-native-kv/README.en.md).
- **Bibliography:** [Book 07 — *Cloud Native Go*](../references/books.en.md) (Ch. 10 and 11); [Book 03 — *Distributed Services with Go*](../references/books.en.md) (Ch. 06); [Book 04 — *Efficient Go*](../references/books.en.md) (Ch. 05); [Book 09 — *Let's Go Further*](../references/books.en.md) (Ch. 7, 15, and 16).
