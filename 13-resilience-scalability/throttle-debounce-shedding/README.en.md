# Throttle, Debounce, Load Shedding, and Liveness vs Readiness Probes (`throttle-debounce-shedding`)

> 🌐 **Language / Idioma:** [Español](README.md) | **English**

## 1. Definition and Why It Exists

Complementing `retry` and `circuitBreaker` from [resilient-api](../resilient-api/README.en.md), **Book 07 (*Cloud Native Go*, Ch. 4 and 9)** introduces four essential mechanisms to keep a traffic spike or partial database outage from escalating into a full cluster collapse:
1. **Throttle:** enforces a maximum call budget against a resource per time window.
2. **Debounce (`DebounceFirst`):** collapses a rapid burst of equivalent events (repeated clicks, file/config change notifications) into a single execution, suppressing subsequent calls until a `quietGap` of silence elapses.
3. **Load Shedding:** immediately rejects excess concurrent requests with `503 Service Unavailable` + `Retry-After` before the server exhausts all RAM queuing goroutines.
4. **Strict Liveness (`/livez`) vs Readiness (`/readyz`) separation:** prevents the orchestrator from killing healthy processes when the fault lies in an external dependency.

## 2. Mental Model and How It Works

In [main.go](main.go):
- **`LoadSheddingMiddleware`:** uses a buffered channel `sem := make(chan struct{}, maxInFlight)` inside a non-blocking `select` with a `default` branch. When all `maxInFlight` slots are occupied, it never queues: it responds `503` in microseconds, preserving low latency for admitted requests.
- **`/livez` vs `/readyz` (`HealthProbesHandler`):**
  - **`/readyz` (Readiness):** answers *"can this instance serve traffic right now?"*. If PostgreSQL or a critical cache drops temporarily, `/readyz` returns `503` so Kubernetes temporarily removes the pod from `Service` endpoints.
  - **`/livez` (Liveness):** answers *"is this Go process irrecoverably deadlocked and in need of being killed and restarted?"*. **Never query shared external dependencies inside `/livez`**: if the database blips for 5 seconds and `/livez` returns `503`, Kubernetes will kill and restart **every pod of your service simultaneously**, causing a total outage and a reconnection stampede on startup.

## 3. Real-World Use Cases

- **Outbound or per-tenant call-budget enforcement (`Throttle`):** Go clients integrating with quota-bound third-party APIs (SMS gateways, legacy ERPs, LLM inference tiers) to stay within contractual time-window limits.
- **Collapsing redundant event bursts (`DebounceFirst`):** filesystem/`ConfigMap` watchers, cache-invalidation webhooks, or search-reindex triggers receiving dozens of duplicate signals within milliseconds and executing once per `quietGap`.
- **Microsecond overload rejection (`LoadSheddingMiddleware`):** shielding CPU- or RAM-intensive routes (PDF report exports, PBKDF2 `/login` hashing, heavy analytics queries) by returning `503 Service Unavailable` + `Retry-After` immediately instead of queuing unbounded goroutines into an OOM crash.
- **Separate `/livez` and `/readyz` probes on Kubernetes (`HealthProbesHandler`):** production deployments where `/readyz` temporarily detaches a pod from `Service` load balancing during a 5-second PostgreSQL blip while `/livez` stays `200 OK` to prevent cascading cluster-wide pod restarts.

## 4. Bad vs Good

```go
// BAD: pointing both livenessProbe and readinessProbe at a single `/health` endpoint that runs `db.Ping()`:
// a brief DB hiccup causes Kubernetes to kill every healthy container in a cascading restart loop!

// GOOD: lightweight self-check on `/livez` and critical dependency check (with short timeout/cache) on `/readyz`.
```

### Common Mistakes
- Queuing requests indefinitely instead of applying *load shedding* (`503`): long after the caller gave up at its 2 s timeout, your server wastes CPU processing 30-second-old ghost requests.

## 5. Running and Testing

From the repository root:

```powershell
go run ./13-resilience-scalability/throttle-debounce-shedding
go test -v -cover ./13-resilience-scalability/throttle-debounce-shedding
```

Expected output:

```text
debounced-executions=1
```

## 6. Related Topics and Bibliographic References

- **Related to:** [Resilient API (Retry, Circuit Breaker, Idempotency)](../resilient-api/README.en.md), [Token Bucket (`04/concurrency-at-scale`)](../../04-concurrency/concurrency-at-scale/README.en.md), and [15 — Kubernetes Configuration and Deployment](../../15-configuration-deployment/README.en.md).
- **Reference books ([catalog](../../references/books.en.md)):**
  - **Book 07 — *Cloud Native Go***: Ch. 4 (*Stability patterns: Debounce, Throttle*) and Ch. 9 (*Overload prevention, Cascading failures & Types of health checks: liveness vs readiness*).
