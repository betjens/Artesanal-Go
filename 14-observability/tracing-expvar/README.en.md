# `expvar` Metrics and W3C Distributed Tracing with a Fake Collector (`tracing-expvar`)

> 🌐 **Language / Idioma:** [Español](README.md) | **English**

## 1. Definition and Why It Exists

In [observable-api](../observable-api/README.en.md) we introduced a flat `X-Trace-ID` to correlate log lines. However, figuring out *which internal stage* consumed 480 ms of a 500 ms request (was it the auth middleware, the SQL query, or an outbound HTTP call?) requires a **hierarchical tree of parent-child *spans*** propagated via the **W3C Trace Context (`traceparent`)** standard, complemented by live metrics from the standard **`expvar`** package (**Book 09 — *Let's Go Further*, Ch. 15** and **Book 07 — *Cloud Native Go*, Ch. 11**).

## 2. Mental Model and How It Works

In [main.go](main.go):
1. **W3C `traceparent` standard (`ParseTraceparent` / `FormatTraceparent`):**
   - Format `00-<32-hex-trace-id>-<16-hex-parent-span-id>-01`. Rejects unknown versions and all-zero identifiers.
   - When `GET /checkout` arrives carrying an upstream `traceparent`, the middleware starts the server span (`ParentSpanID = incomingParentSpan`) and stores it in `r.Context()`.
   - When the handler calls `collector.StartSpan(r.Context(), "db.load_cart")`, the database span automatically inherits the **same `TraceID`** and links its **`ParentSpanID` to the HTTP handler's `SpanID`**, forming an exact causal tree.
2. **Local Fake Collector (`FakeTraceCollector`):**
   - Follows the guide's standard-library and local-fake policy: lets you run, test, and verify span trees, durations, and `context.Context` propagation with `0` external dependencies and without spinning up an OpenTelemetry Collector or Jaeger.
3. **Structured JSON metrics with `expvar` (`ExpvarStats`):**
   - Uses `expvar.Int` (total requests), `expvar.Map` (concurrency-safe breakdown by HTTP status code `"200"`, `"404"`, `"500"`), and `expvar.Func` (live `runtime.NumGoroutine()`).
   - Instantiating `new(expvar.Int)` and `new(expvar.Map).Init()` per server instance instead of `expvar.NewInt("global_name")` avoids duplicate-registration panics during parallel tests.

## 3. Real-World Use Cases

- **Pinpointing p99 latency bottlenecks across services and storage (W3C `traceparent`):** critical paths like `/checkout` parsing an upstream gateway's `traceparent`, spawning child spans (`db.load_cart`) from `r.Context()`, and propagating headers downstream via `InjectTraceparent` to isolate slow hops.
- **Collector-free CI verification of tracing instrumentation (`FakeTraceCollector`):** asserting in unit tests that handlers and repositories preserve exact `TraceID` and `ParentSpanID` hierarchies without spinning up Jaeger or OpenTelemetry Collector containers.
- **Live runtime and HTTP status diagnostics on private admin ports (encapsulated `ExpvarStats`):** internal diagnostic endpoints serving JSON breakdowns by HTTP status code (`expvar.Map`) alongside live `runtime.NumGoroutine()` readings to spot goroutine leaks without global registry panics in parallel tests.

## 4. Architectural Thinking and Operational Security

- **Never expose `expvar`'s `/debug/vars` publicly to the Internet:** the global `expvar` registry publishes `cmdline` (startup arguments) and detailed process `memstats` by default. Serve metrics on an internal admin port or protect them behind authentication / a reverse proxy.
- **Production sampling:** recording 100% of spans on a 50,000 req/s service overwhelms network bandwidth and trace storage; production systems sample a baseline fraction (e.g., 1%–5%) plus 100% of errored or high-latency traces (*tail-based sampling*).

## 5. Bad vs Good

```go
// BAD 1: calling `expvar.NewInt("requests")` inside `newHandler()`:
// the second time a test invokes `newHandler()`, `expvar.Publish` panics with `Reuse of exported var name`!

// BAD 2: starting child spans from `context.Background()` instead of `r.Context()`, severing the parent-child tree.

// GOOD: instantiate encapsulated `new(expvar.Int)` values and always propagate the `ctx` returned by `StartSpan`.
```

## 6. Running and Testing

From the repository root:

```powershell
go run ./14-observability/tracing-expvar
go test -v -cover ./14-observability/tracing-expvar
```

Representative output from `go run`:

```text
trace=01a2... spans=2
```

## 7. Related Topics and Bibliographic References

- **Prerequisite:** [Observable Service (`observable-api`)](../observable-api/README.en.md).
- **Next step:** [15 — Configuration and Deployment](../../15-configuration-deployment/README.en.md).
- **Reference books ([catalog](../../references/books.en.md)):**
  - **Book 09 — *Let's Go Further***: Ch. 15 (*Exposing metrics with `expvar`, custom metrics & recording HTTP status codes*).
  - **Book 07 — *Cloud Native Go***: Ch. 11 (*Observability: distributed tracing spans & context propagation*).
  - **Book 03 — *Distributed Services with Go***: Ch. 06 (*Observability: metrics, structured logs & traces*).
