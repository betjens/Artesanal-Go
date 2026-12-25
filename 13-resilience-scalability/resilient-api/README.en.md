# Resilient API (`resilient-api`)

> 🌐 **Language / Idioma:** [Español](README.md) | **English**

## 1. Definition and Why It Exists

In networks and distributed environments, transient failures (brief drops, timeouts, replica restarts) are inevitable. Without coordinated stability mechanisms, a minor hiccup triggers blind retries that duplicate charges or saturate an upstream dependency until the entire system collapses (*cascading failure*). This unit implements four essential patterns in standard Go: **key-based idempotency (`Idempotency-Key`)**, **cancellable exponential-backoff retries (`retry`)**, **circuit breaking (`circuitBreaker`)**, and **sequential failover (`failover`)**.

## 2. Mental Model and How It Works

In [main.go](main.go) and [main_test.go](main_test.go):
1. **Receiver-side idempotency (`POST /payments`):** requires the `Idempotency-Key` header. The first execution assigns an ID, stores the response bound to that key, and returns `201 Created`; any subsequent retry carrying the same key returns the exact stored payload with `200 OK` and `Idempotency-Replayed: true`, without duplicating the charge.
2. **Retry with exponential backoff and clean timer release:** `retry(ctx, attempts, delay, op)` doubles the wait after each failure (`delay << attempt`), uses `time.NewTimer` (stopping and draining it if `ctx.Done()` fires first), and aborts immediately upon context cancellation.
3. **Deterministic Circuit Breaker:** `breaker.call(now, op)` accepts `now time.Time` explicitly so state transitions can be tested without `time.Sleep`. After `threshold` consecutive failures, it opens the circuit until `openUntil`, rejecting calls instantaneously with `errCircuitOpen`; once the cooldown elapses, it allows probing recovery.
4. **Sequential Failover:** tries targets in priority order while honoring `ctx.Err()` and returns as soon as the first healthy target succeeds.

## 3. Real-World Use Cases

- **Duplicate-charge prevention on network retries (`POST /payments` + `Idempotency-Key`):** checkout APIs and webhook receivers where a dropped response after persisting a charge replays the exact original payload (`200 OK` + `Idempotency-Replayed: true`) instead of billing a customer twice.
- **Cancellable exponential-backoff retries (`retry` + `time.NewTimer`):** internal HTTP/RPC clients absorbing brief upstream `503`s or TCP resets while aborting immediately and draining timers as soon as the caller's `context.Context` expires.
- **Fast-fail containment of cascading outages (deterministic `circuitBreaker`):** integrations with external fraud-scoring, email, or KYC vendors that trip open (`errCircuitOpen`) after consecutive failures rather than exhausting worker goroutines on doomed timeouts.
- **Priority failover across vendors or multi-AZ replicas (`failover`):** read queries or notification dispatchers automatically falling back to a secondary replica or backup provider within the remaining context deadline.

## 4. Architectural Thinking, Boundaries, and Trade-offs

- **Idempotency + Retry are inseparable:** a client can only safely `retry` a `POST` request when the server guarantees key-based idempotency.
- **Retry storm risk:** if 1,000 clients retry at the exact same millisecond (`delay << attempt`), they hammer the recovering dependency in synchronized waves; high-traffic clients should add random *jitter* and wrap calls inside a `circuitBreaker`.
- **Example boundaries:** `paymentStore` lives in memory without key TTL expiration or verification that the second request's payload matches the original body.

## 5. Bad vs Good

```go
// BAD: using fixed time.Sleep inside retry while ignoring context cancellation,
// or calling time.After inside a long loop and retaining timers on the heap.
for i := 0; i < attempts; i++ {
    if op() == nil { return nil }
    time.Sleep(time.Second) // Ignores ctx.Done(): goroutine stays blocked even after the caller hung up.
}

// GOOD: select between ctx.Done() and an explicitly stopped time.NewTimer.
timer := time.NewTimer(delay << attempt)
select {
case <-ctx.Done():
    if !timer.Stop() { <-timer.C }
    return ctx.Err()
case <-timer.C:
}
```

### Common Mistakes
- Retrying permanent validation errors (`400 Bad Request`, `401 Unauthorized`) that will never succeed on repetition.
- Leaving `attempts` unbounded (infinite retries that exhaust all server goroutines).

## 6. When to Use / When to Avoid

- **Use `Idempotency-Key`:** on every non-naturally-idempotent mutating operation (`POST`) exposed to network clients.
- **Use Retry + Circuit Breaker:** for transient network/`503` failures bounded by a `context.Context` deadline.
- **Avoid Retry:** when the remaining context deadline budget is already too small to complete another attempt.

## 7. Running and Testing

From the repository root:

```powershell
go test -v -cover ./13-resilience-scalability/resilient-api
go run ./13-resilience-scalability/resilient-api
```

Listens on `:8083` (`GET /health` and `POST /payments` with `Idempotency-Key` header).

## 8. Related Topics and Bibliographic References

- **Related to:** [Service Discovery and Round-Robin](../../09-distributed-systems/service-discovery/README.en.md) and [Worker Pool and Cancellation](../../04-concurrency/worker-pool/README.en.md).
- **Reference books ([catalog](../../references/books.en.md)):**
  - **Book 07 — *Cloud Native Go***: Ch. 4 (*Stability patterns: Circuit breaker, Retry, Timeout*), Ch. 5 (*Idempotence*), and Ch. 9 (*Cascading failures, Backoff algorithms, Health checks*).
  - **Book 06 — *100 Go Mistakes***: Ch. 09 (`time.After` and timer management) and Ch. 10 (*Time-dependent testing without sleeps*).
  - **Book 05 — *Designing Data-Intensive Applications***: Ch. 08 and Ch. 09 (*Idempotency & network timeouts*).
