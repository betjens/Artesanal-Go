# Observable Service (`observable-api`)

> 🌐 **Language / Idioma:** [Español](README.md) | **English**

## 1. Definition and Why It Exists

Operating a production service without telemetry forces teams to guess why requests fail or which exact build is running. This unit demonstrates how to instrument an HTTP service using Go's standard library by combining **structured JSON logs (`log/slog`)**, **request correlation (`X-Trace-ID`)**, **atomic HTTP metric counters (`/metrics`)**, **health probes (`/healthz`)**, **compile-time build version injection (`/version`)**, and **configuration-driven feature flags (`/feature`)**.

## 2. Mental Model and How It Works

In [main.go](main.go):
1. **Reliable HTTP status capture (`statusWriter`):** wraps `http.ResponseWriter` to intercept both explicit `WriteHeader(status)` calls and the implicit `200 OK` triggered on the first `Write(body)`, accurately logging real response codes and tallying errors (`status >= 400`).
2. **Per-instance isolated atomic counters:** `requestCount` and `errorCount` (`atomic.Uint64`) are encapsulated inside `newHandler`, avoiding mutex contention on the hot path and eliminating shared mutable global state across tests.
3. **`X-Trace-ID` sanitization and propagation:** `validTraceID` accepts strictly 16-to-64 lowercase/uppercase hexadecimal characters (preventing header/log injection or oversized payloads from untrusted callers); when missing or invalid, `newTraceID()` generates 128 cryptographic random bits via `crypto/rand`.
4. **Build metadata and feature flags:** the `version` variable can be stamped at build time via `-ldflags "-X main.version=1.0.0"` or overridden through `APP_VERSION`; `FEATURE_GREETING` toggles `/feature` on or off.

## 3. Real-World Use Cases

- **Structured JSON request logging for log shippers (`log/slog` + `statusWriter`):** production microservices emitting machine-parseable JSON lines per request containing method, path, latency, and the true HTTP status code (whether explicit `4xx`/`5xx` or implicit `200`).
- **Injection-safe request correlation at public edges (`validTraceID` + `X-Trace-ID`):** internet-facing APIs adopting an upstream proxy's trace ID only when it matches `[16..64]` hex characters —otherwise generating 128 cryptographic bits— to block newline/oversized-header log injection.
- **Zero-dependency RED/SLO metric scraping (`/metrics` via `atomic.Uint64`):** exposing lock-free, per-instance request and error counters in Prometheus text format for error-budget alerting without hot-path mutexes or global test pollution.
- **Post-deploy release verification and runtime toggles (`/version`, `/healthz`, `/feature`):** CD pipelines and Kubernetes workloads ([15 — Configuration and Deployment](../../15-configuration-deployment/README.en.md)) validating `-ldflags` build stamps, polling container health, and toggling features (`FEATURE_GREETING`) without rebuilding binaries.

## 4. Architectural Thinking, Boundaries, and Trade-offs

- **Log correlation vs full distributed tracing:** `X-Trace-ID` lets you filter every log entry for a request, but it does **not** replace a hierarchical parent-child *span* tree with per-operation timings or W3C Trace Context / OpenTelemetry propagation (see [tracing-expvar](../tracing-expvar/README.en.md)).
- **SDK-free Prometheus exposition:** exposing core counters in `version=0.0.4` text format with `atomic.Uint64` carries near-zero overhead and zero dependencies; when complex percentile histograms and dynamic multi-dimensional labels are needed, teams must guard against label cardinality explosion.

## 5. Bad vs Good

```go
// BAD: echoing incoming X-Trace-ID without validating format/length (log injection risk)
// or declaring metric counters as mutable package globals that contaminate parallel tests.
traceID := r.Header.Get("X-Trace-ID") // An attacker could send kilobytes or newline characters.

// GOOD: validate length [16..64] and hexadecimal charset before trusting an external identifier.
traceID := validTraceID(r.Header.Get("X-Trace-ID"))
if traceID == "" {
    traceID = newTraceID()
}
```

### Common Mistakes
- Failing to wrap `ResponseWriter` and logging `200` unconditionally even when the handler returned `404` or `500`.
- Logging secrets, passwords, or raw Bearer tokens inside `slog` attributes.

## 6. When to Use / When to Avoid

- **Use it:** in every HTTP service from its very first deployment.
- **Avoid:** logging full request/response bodies on every line under high load (degrades throughput and leaks PII).

## 7. Running and Testing

From the repository root:

```powershell
Copy-Item .env.example .env
go test -v -cover ./14-observability/observable-api
go run -ldflags "-X main.version=1.0.0" ./14-observability/observable-api
```

Listens on `OBSERVABILITY_ADDR` (defaults to `:8084`). Available routes: `GET /healthz`, `GET /version`, `GET /metrics`, and `GET /feature` (enabled when `FEATURE_GREETING=true`).

## 8. Related Topics and Bibliographic References

- **Next steps:** [W3C Tracing and `expvar`](../tracing-expvar/README.en.md), [15 — Configuration and Deployment](../../15-configuration-deployment/README.en.md), and [Cloud Native Key-Value Store](../../projects/cloud-native-kv/README.en.md).
- **Reference books ([catalog](../../references/books.en.md)):**
  - **Book 07 — *Cloud Native Go***: Ch. 10 (*Configuration & Feature flags*) and Ch. 11 (*Observability: logs, metrics, tracing*).
  - **Book 03 — *Distributed Services with Go***: Ch. 06 (*Observability & Telemetry*).
  - **Book 04 — *Efficient Go***: Ch. 05 (*Performance Observability & metric semantics*).
  - **Book 09 — *Let's Go Further***: Ch. 7 (*Structured JSON logs*), Ch. 15 (*Request-level metrics*), and Ch. 16 (*Build versioning with `-ldflags`*).
