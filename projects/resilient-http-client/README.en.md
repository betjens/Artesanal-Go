# Resilient HTTP Client

> 🌐 **Language / Idioma:** [Español](README.md) | **English**

## Scope and Requirements

Resilient HTTP client built **100% with the Go 1.27 standard library**, with zero external dependencies and zero mutable global state. It wraps `*http.Client` with bounded retries, `context.Context`-cancellable exponential backoff, a deterministic injectable-clock *Circuit Breaker*, and automatic W3C `traceparent` plus `Idempotency-Key` header propagation.

- **Requirements:** Go 1.27 (`module artesanal-go`). Zero third-party packages and zero arbitrary waits in tests.

## Architecture

`ResilientClient` wraps every outbound HTTP request before delegating to `*http.Client`:

```text
HTTP Request + Context
   │
   ├─► Correlation: preserves/generates Idempotency-Key + W3C traceparent (00-<trace>-<span>-01)
   ├─► Bounded retry loop (1..MaxAttempts)
   │      ├─► Circuit Breaker (Closed / Open / Half-Open driven by now func() time.Time)
   │      ├─► *http.Client.Do (safe request body replay + draining transient response bodies)
   │      └─► Failure classifier:
   │             • Network / 429 / 502 / 503 / 504 -> record transient failure + select/ctx.Done() backoff
   │             • 400 / 401 / 404                 -> return immediately without retry or tripping breaker
   └─► ClientMetrics (per-instance atomic counters)
```

## Design Decisions

1. **Selective failure classification:** retrying `400 Bad Request`, `401 Unauthorized`, or `404 Not Found` wastes capacity and can falsely trip a circuit breaker due to bad client input. Only network errors and HTTP `429`, `502`, `503`, and `504` trigger backoff and increment the *Circuit Breaker* failure count.
2. **Injectable clock (`Now func() time.Time`) and cancellable backoff:** `Closed -> Open -> Half-Open -> Closed` transitions compare injected timestamps; backoff uses `time.NewTimer` inside `select` with `<-ctx.Done()`, stopping the timer immediately upon cancellation with zero leaked goroutines or timers.
3. **Stable idempotency across retries:** if the caller omits `Idempotency-Key`, the client generates a 128-bit cryptographic key prior to attempt 1 and reuses **the exact same key** (and the same `traceID` with a fresh child `spanID` per attempt) across every retry of the logical operation.
4. **Draining and closing intermediate bodies:** before retrying, `resp.Body` is drained and closed so `http.Transport` can reuse the underlying TCP keep-alive connection.

## Combined Concepts

- [HTTP and JSON API](../../10-networking-communication/http-json/README.en.md)
- [Resilience Patterns: Retry, Circuit Breaker, and Idempotency](../../13-resilience-scalability/resilient-api/README.en.md)
- [Overload Control and Call Budgets](../../13-resilience-scalability/throttle-debounce-shedding/README.en.md)
- [W3C Traceparent Propagation and Local Metrics](../../14-observability/tracing-expvar/README.en.md)

## Real-World Use Cases

- **Payment gateway and banking integrations (`Idempotency-Key` + selective retry):** automatically retrying transient `502`/`503`/`504` errors with an invariant idempotency key to prevent double charges while failing fast on `400`/`401`/`404`.
- **Preventing microservice cascading failures (*Circuit Breaker*):** short-circuiting calls in memory (`ErrCircuitOpen`) when an upstream dependency degrades, giving it breathing room to recover before probing in *Half-Open* state.
- **Internal platform HTTP SDKs (`traceparent` + `context.Context`):** propagating the distributed `traceID` across every retry attempt and aborting backoff timers immediately when the caller's deadline expires.

## Running Locally

From the repository root:

```powershell
go run ./projects/resilient-http-client
```

`main.go` starts an ephemeral local `http.Server` (`127.0.0.1:0`) with defensive timeouts (`ReadHeaderTimeout: 5s`, `ReadTimeout: 10s`, `WriteTimeout: 10s`, `IdleTimeout: 60s`) and graceful shutdown via `signal.NotifyContext`. The server simulates a transient `503 Service Unavailable` on attempt 1 and returns `201 Created` on attempt 2 while verifying `Idempotency-Key` and `traceparent`.

Expected output (hex IDs vary per run):

```text
status=201 attempts=2 retries=1 body={"attempt":2,"idempotency_key":"idem-...","status":"confirmed","traceparent":"00-...-...-01"}
```

## Tests

```powershell
go test -v -race -cover ./projects/resilient-http-client
```

Scenarios verified in `client_test.go` without blocking sleeps:
- Full recovery after two `503 Service Unavailable` responses followed by `200 OK`, asserting intact JSON body replay and invariant `Idempotency-Key`.
- Zero retries on `400 Bad Request`, `401 Unauthorized`, and `404 Not Found` (`hits == 1`).
- Fast-fail *Circuit Breaker* opening (`ErrCircuitOpen`) once `FailureThreshold` is reached, rejecting in memory without hitting the server, and *half-open* recovery by advancing the injected clock.
- Instant `context.Context` cancellation mid-backoff.
- Incoming `traceID` preservation with fresh child `spanID` formatted as W3C `00-<trace>-<span>-01`.

## Observability and Security

- **Encapsulated metrics (`ClientMetrics`):** each client instance exposes `Snapshot()` with `AttemptsTotal`, `RetriesTotal`, `SuccessTotal`, `CircuitShortTotal`, and `TransientFailTotal` backed by `sync/atomic`.
- **Tracing hygiene:** `crypto/rand` entropy guarantees non-zero IDs compliant with W3C Trace Context.
- **Explicit timeouts:** both the default `*http.Client` and demo `http.Server` enforce strict header, read, write, and idle timeouts against descriptor exhaustion (*Slowloris*).

## Explicit Local/Fake Boundaries

- Circuit-breaker state lives inside each `ResilientClient` instance in memory; it does not coordinate across separate OS processes or enforce global adaptive retry budgets.
- Request body replay buffers payloads in memory (`bufferBody`), suitable for JSON API requests rather than multi-gigabyte file uploads.
- `Idempotency-Key` prevents duplicate side effects only when the receiving server persists and deduplicates idempotency keys transactionally.

## Bibliography

See the [Bibliographic catalog](../../references/books.en.md):
- **Book 07 — *Cloud Native Go* (Matthew A. Titmus):** Ch. 4 (*Stability Patterns: Circuit Breaker, Retry*) and Ch. 11 (*Observability & Telemetry*).
- **Book 06 — *100 Go Mistakes and How to Avoid Them* (Teiva Harsanyi):** Ch. 08 (*Concurrency*), Ch. 09 (*Standard Library: net/http resource leaks & timeouts*), and Ch. 10 (*Testing without arbitrary waits*).
- **Book 01 — *Learning Go* (Jon Bodner):** Ch. 13 (*Standard Library: net/http*) and Ch. 14 (*Context*).
