# Batch and Stream Processing (`batch-stream`)

> 🌐 **Language / Idioma:** [Español](README.md) | **English**

## 1. Definition and Why It Exists

Data systems derive aggregated state (counters, materialized views, metrics, balances) from event sequences through two complementary paradigms:
- **Batch Processing:** operates over a **bounded** dataset known upfront, optimizing total throughput at the cost of higher latency until the batch completes.
- **Stream Processing:** operates over an **unbounded** flow of events as they arrive, lowering reaction latency to milliseconds or seconds.

## 2. Mental Model and How It Works

In [main.go](main.go):
- An `Event{Key, Delta}` represents an immutable fact.
- `processBatch(events []Event)` iterates over the full slice in a single synchronous pass.
- `streamEvents` publishes events onto a `<-chan Event` channel from a producer goroutine and closes it (`defer close(stream)`) upon completion; `processStream` consumes incrementally via `for event := range events`.
- **Determinism of derived state:** given the same ordered sequence of deterministic events, both engines converge to the exact same final state (`orders: batch=5 stream=5`).

## 3. Real-World Use Cases

- **Bounded Batch processing (`processBatch`):** nightly financial settlements, historical backfills after fixing a fee calculation rule, and full search-index rebuilds from the immutable event archive.
- **Continuous Stream processing (`<-chan Event` closed by the owning producer):** real-time fraud-velocity counters, live operational dashboards, and millisecond-latency CQRS read-model projections.
- **Cross-paradigm convergence auditing (Batch == Stream):** reconciliation jobs periodically comparing live streaming materialized totals against a deterministic batch replay over the same event range to detect drift.

## 4. Architectural Thinking, Boundaries, and Trade-offs

- **Delivery semantics and the *exactly-once* fallacy:** over an in-memory Go channel, each event arrives once while the process lives. In a distributed system with networks and node crashes, brokers retry deliveries (*at-least-once*); achieving **effectively-once** outcomes requires idempotent operations or transactional deduplication by event identifier (see [Resilient API](../../13-resilience-scalability/resilient-api/README.en.md)).
- **Boundaries of this example:** all state lives in an in-RAM `map` without *checkpointing*, key partitioning, or late-event handling (*event time* vs *processing time*, covered in [stream-windows-cdc](../stream-windows-cdc/README.en.md)).

## 5. Bad vs Good

```go
// BAD: a stream producer that forgets to close the channel blocks the `range` consumer forever.
func streamBad(events []Event) <-chan Event {
    ch := make(chan Event)
    go func() {
        for _, e := range events {
            ch <- e
        }
        // Missing close(ch): `for e := range ch` causes a deadlock or goroutine leak.
    }()
    return ch
}

// GOOD: the owning producer guarantees `defer close(stream)` on exit.
go func() {
    defer close(stream)
    for _, event := range events {
        stream <- event
    }
}()
```

### Common Mistakes
- Applying non-idempotent mutations (`state[k] += delta`) across network retries without recording which `EventID` or `offset` has already been processed.
- Leaving memory unbounded or omitting backpressure when the producer generates events faster than the consumer.

## 6. When to Use / When to Avoid

- **Use Batch:** when data arrives in periodic windows or you need to reprocess the entire history with minimal operational complexity.
- **Use Stream:** when the business requires continuous low-latency visibility or action on incoming events.

## 7. Execution and Tests

From the repository root:

```powershell
go run ./08-data-systems/batch-stream
go test -v -cover ./08-data-systems/batch-stream
```

Expected output:

```text
orders: batch=5 stream=5
```

## 8. Related Topics and Bibliographic References

- **Prerequisite:** [Worker Pool and Cancellation](../../04-concurrency/worker-pool/README.en.md) and [Append-Only JSON Log](../../07-data-models-storage/append-log/README.en.md).
- **Next step:** [Partitioning and Replication](../partition-replication/README.en.md).
- **Reference books ([catalog](../../references/books.en.md)):**
  - **Book 05 — *Designing Data-Intensive Applications***: Ch. 11 (*Batch Processing*), Ch. 12 (*Stream Processing*), and Ch. 13 (*Batch vs stream processing, Derived state, End-to-end correctness*).
  - **Book 02 — *Concurrency in Go***: Ch. 04 and Ch. 05 (*Generators & Pipelines*).
