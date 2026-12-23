# Concurrency at Scale: Error Propagation, Heartbeats, Hedging, and Rate Limiting (`concurrency-at-scale`)

> 🌐 **Language / Idioma:** [Español](README.md) | **English**

## 1. Definition and Why It Exists

In production concurrent systems, simply passing messages is not enough: goroutines fail, stall waiting on slow downstream dependencies (*tail latency*), or face traffic spikes exceeding downstream capacity. **Book 02 (*Concurrency in Go*, Ch. 07)** brings together four operational patterns to keep concurrent systems healthy under real faults and load.

## 2. Mental Model and How It Works

In [main.go](main.go):
1. **Structured task and error group (`TaskGroup`):**
   - Implements the `errgroup` pattern using pure standard library primitives: subtasks share a derived `context.WithCancel`. As soon as **the first subtask returns an `error`**, `sync.Once` records that root error and immediately cancels the shared context so sibling goroutines abort early without wasting resources.
2. **Non-blocking Heartbeats (`WorkWithHeartbeat`):**
   - The worker emits a pulse over a buffer-`1` channel using `select { case heartbeats <- struct{}{}: default: }` at the start of each unit of work.
   - That `default` branch is critical: if no supervisor is actively reading heartbeats at that instant, the worker **never blocks** because of its own health telemetry.
3. **Replicated Requests / *Hedging* (`HedgedRequest`):**
   - Cuts tail latency ($p_{99}$) by querying $N$ idempotent replicas concurrently, returning the fastest successful response and invoking `defer cancel()` on exit.
   - The `outcomes` channel is sized to `len(replicas)` so losing replica goroutines can always deposit their result and exit without ever leaking.
4. **Continuous *Token Bucket* Rate Limiting (`TokenBucket`):**
   - Maintains a bucket of maximum burst `capacity` continuously refilled at `refillRate` tokens/second based on the elapsed delta `now.Sub(lastRefill)`. Accepting an explicit `now time.Time` parameter allows verifying bursts and sub-second refills with mathematical precision and zero `time.Sleep` calls.

## 3. Use Cases

- **`TaskGroup`:** BFF/aggregator handlers firing 3 parallel backend queries that must abort the remaining 2 as soon as any required query fails.
- **`Heartbeats`:** long-running background workers whose supervisors must distinguish "legitimately long job making steady progress" from "goroutine wedged in a deadlock".
- **`HedgedRequest`:** latency-critical reads against stateless replicas or replicated key-value stores.
- **`TokenBucket`:** protecting both outgoing API clients and inbound server endpoints against abusive bursts while enforcing a steady sustained rate.

## 4. Architectural Thinking and Trade-offs

- **Cost of *Hedging*:** unconditionally querying 3 replicas triples cluster read load. Production systems typically apply *hedged requests with delay* (firing the backup request only after the primary exceeds the $p_{95}$ latency budget) and restrict hedging strictly to **reads or idempotent operations**.
- **Structured concurrency:** `TaskGroup.Wait()` guarantees no child goroutine outlives the lexical scope that spawned it, eliminating context leaks and post-return races over local state.

## 5. Bad vs Good

```go
// BAD 1: sending heartbeats via a blocking send `heartbeats <- struct{}{}`:
// if the monitor crashes or stops reading, the monitoring mechanism itself freezes the worker!

// BAD 2: HedgedRequest using an unbuffered `outcomes := make(chan outcome)`:
// after receiving the winner and returning, the N-1 slower goroutines leak forever trying to send to `outcomes`.

// GOOD: `select { case heartbeats <- struct{}{}: default: }` and `make(chan outcome, len(replicas))`.
```

### Common Mistakes
- Applying `HedgedRequest` to non-idempotent mutations without an `Idempotency-Key`, multiplying side effects.
- Implementing rate limiting by resetting integer counters on fixed minute boundaries (allowing `2×` the allowed burst across the `00:59` -> `01:00` boundary—an edge spike continuous *Token Bucket* eliminates).

## 6. When to Use / When to Avoid

- **Use `TaskGroup`:** whenever you launch a bounded set of goroutines cooperating to assemble a single composite response.
- **Use `TokenBucket`:** on clients calling quota-bound external APIs and in high-frequency ingress middleware.

## 7. Running and Testing

From the repository root:

```powershell
go run ./04-concurrency/concurrency-at-scale
go test -v -cover ./04-concurrency/concurrency-at-scale
```

Expected output:

```text
winner=replica-fast allow1=true allow2=true allow3=false
```

## 8. Related Topics and Bibliographic References

- **Prerequisite:** [Advanced Channel Composition](../channel-composition/README.en.md).
- **Next step:** [Go Scheduler and `GOMAXPROCS`](../scheduler-runtime/README.en.md) and [Resilient API](../../13-resilience-scalability/resilient-api/README.en.md).
- **Reference books ([catalog](../../references/books.en.md)):**
  - **Book 02 — *Concurrency in Go***: Ch. 07 (*Error propagation, Heartbeats, Replicated requests, Rate limiting, Healing unhealthy goroutines*).
  - **Book 06 — *100 Go Mistakes***: Ch. 08 (*#64 Channel buffer sizing, #66 `errgroup` coordination*).
  - **Book 07 — *Cloud Native Go***: Ch. 4 (*Throttle & stability patterns*).
