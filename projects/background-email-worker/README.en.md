# Background Email Worker

> 🌐 **Language / Idioma:** [Español](README.md) | **English**

## Scope

HTTP API that enqueues email jobs onto a bounded channel and processes them asynchronously with a worker pool, **bounded immediate retries** for transient failures, and a **bounded in-memory Dead-Letter Queue (DLQ)** inspectable via HTTP. The default sender simulates delivery via structured JSON logs without requiring SMTP servers or external credentials.

## Architecture

```text
POST /emails -> bounded queue -> worker (up to 3 attempts) -> simulated sender
                                       \-(exhausts retries)-> bounded DLQ (GET /dead-letters)
```

In [api.go](api.go), `POST /emails` validates payloads and returns `202 Accepted` when enqueued or `503 Service Unavailable` when the queue is full (*backpressure*). In [worker.go](worker.go), each worker attempts delivery up to `maxAttempts` times (default `3`) deterministically without `time.Sleep`. If all attempts fail, it records the job, attempt count, and final error cause in a `sync.RWMutex`-guarded Dead-Letter Queue. During graceful shutdown, in-flight HTTP requests complete first, followed by `shutdown()` draining remaining queued jobs.

## Design Decisions

- **Bounded retries without arbitrary sleeps:** recovering transient adapter errors inside the worker prevents dropped emails while keeping unit tests fast and deterministic.
- **Fixed-capacity Dead-Letter Queue:** the DLQ retains at most a bounded window (default 64 entries, evicting the oldest entry when full) to prevent memory exhaustion during prolonged downstream outages.
- **Built-in observability:** `GET /metrics` exposes accepted, delivered, retried, and failed job counters, while `GET /dead-letters` returns a thread-safe JSON snapshot for operational inspection.

## Real-World Use Cases

- **Decoupling transactional emails from latency-sensitive HTTP paths (`202 Accepted`):** replying in milliseconds during user signup or checkout by handing off email/webhook delivery to an asynchronous worker pool.
- **Memory-safe traffic-spike protection (`503` Backpressure):** shedding excess load immediately once the bounded queue saturates instead of letting unbounded goroutines exhaust process RAM during an SMTP outage.
- **Fault isolation and operational triage (Bounded Retries + `/dead-letters`):** recovering transient delivery glitches within 3 attempts while routing permanently failing jobs to a bounded Dead-Letter Queue for inspection.

## Running Locally

From the repository root:

```powershell
go run ./projects/background-email-worker
```

Listens on `:8088` (configurable via `WORKER_ADDR`, `ReadHeaderTimeout: 5s`) running two workers with a 16-job queue, up to 3 attempts per job, and a 64-entry DLQ.

```powershell
curl.exe -X POST http://localhost:8088/emails -H "Content-Type: application/json" -d '{"to":"ana@example.com","subject":"Hello","body":"Test message"}'
curl.exe http://localhost:8088/dead-letters
curl.exe http://localhost:8088/healthz
curl.exe http://localhost:8088/metrics
```

## Tests

```powershell
go test -v -cover ./projects/background-email-worker
```

Tests verify `202` acceptance, payload validation, `503` backpressure when the queue fills up, transient second-attempt recovery, and bounded `/dead-letters` routing on permanent failures.

## Limitations

Both the primary queue and Dead-Letter Queue reside in memory and are lost on abrupt process termination. Retries execute immediately (without persistent exponential backoff or disk-backed delayed scheduling), and the default sender does not speak live SMTP or guarantee end-to-end recipient idempotency.

## Related Concepts and Bibliography

- [Worker Pool](../../04-concurrency/worker-pool/README.en.md)
- [Batch and Stream Processing](../../08-data-systems/batch-stream/README.en.md)
- [Resilient API](../../13-resilience-scalability/resilient-api/README.en.md)
- [Authentication Service](../authentication-service/README.en.md)
- **Reference Books ([catalog](../../references/books.en.md)):** Book 02 (*Concurrency in Go*, Ch. 04 & 06), Book 07 (*Cloud Native Go*, Ch. 04), and Book 09 (*Let's Go Further*, Ch. 9, 11 & 12).
