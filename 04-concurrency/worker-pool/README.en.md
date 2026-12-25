# Worker Pool and Cancellation (`worker-pool`)

> 🌐 **Language / Idioma:** [Español](README.md) | **English**

## 1. Definition and Why It Exists

Even though goroutines are lightweight (~2 KB initial stack), spawning unbounded goroutines for every incoming task can exhaust memory, file descriptors, or downstream database connections. A **worker pool** caps maximum concurrency using a fixed set of worker goroutines that pull jobs from an input channel, publish results onto an output channel, and abort promptly upon cancellation via **`context.Context`**.

## 2. Mental Model and How It Works

In [main.go](main.go), `workerPool(ctx, workerCount, jobs)`:
1. **Channel directionality in signatures:** accepts `jobs <-chan int` (receive-only) and returns `<-chan int` (receive-only for callers), letting the compiler prevent consumers from accidentally closing the output channel.
2. **Dual cancellation guard (`select`):** each worker checks `<-ctx.Done()` both while **waiting for an incoming job** and while **sending the computed result** (`results <- job * 2`). Without that second `select`, if the consumer aborts early and stops draining `results`, workers block forever trying to send (*goroutine leak*).
3. **Coordinated output closure:** a dedicated coordinator goroutine waits on `workers.Wait()` and calls `close(results)` once—and only once—after every worker has exited.
4. **Runtime and `GOMAXPROCS`:** Go's M:P:G scheduler multiplexes goroutines onto OS threads; `GOMAXPROCS` bounds how many logical processors execute Go code simultaneously, not how many goroutines can coexist parked on I/O.

## 3. Real-World Use Cases

- **Concurrency-bounded async dispatch (fixed `workerCount`):** sending transactional emails, push notifications, or webhooks (implemented in [Background Email Worker](../../projects/background-email-worker/README.en.md)) without overwhelming SMTP servers or exhausting TCP sockets.
- **Protecting connection pools and rate-limited upstream APIs (channel backpressure):** bulk data backfills or enrichment jobs capped at e.g. 8 workers so SQL connection pools stay healthy and third-party APIs do not return `429 Too Many Requests`.
- **Prompt cancellation of in-flight batches (`context.Context` on both receive and send):** cleanly aborting queued and active tasks as soon as an HTTP caller disconnects, an SLA deadline expires, or `SIGTERM` arrives during deployment rollout.

## 4. Architectural Thinking and Trade-offs

- **Channel ownership:** whichever goroutine writes to a channel owns closing it (`main` closes `jobs`; the pool coordinator closes `results`).
- **Backpressure:** unbuffered or bounded-buffer channels naturally throttle upstream producers whenever workers saturate, surfacing load pressure explicitly instead of accumulating unbounded memory toward an OOM (*Out Of Memory*) crash.
- **Trade-off:** adds coordination machinery; for tiny pure-in-memory tasks, channel synchronization overhead can exceed sequential loop execution time (see [06 — Performance](../../06-performance/README.en.md)).

## 5. Bad vs Good

```go
// BAD: sending to the output channel without listening to ctx.Done() leaks worker goroutines
// whenever the downstream consumer stops reading after encountering its first error.
for job := range jobs {
    results <- process(job) // Blocks forever if nobody reads results.
}

// GOOD: honor ctx.Done() on the send operation as well.
select {
case results <- process(job):
case <-ctx.Done():
    return
}
```

### Common Mistakes
- Forgetting `close(jobs)` once the producer finishes, leaving workers parked forever waiting for more input.
- Closing `results` from inside individual workers while sibling workers are still sending (causes `panic: send on closed channel`).

## 6. When to Use / When to Avoid

- **Use it:** whenever you must bound concurrency against finite downstream resources (CPU, DB pools, external APIs) and cancel in-flight jobs cleanly as a group.
- **Avoid it:** when a sequential loop already meets latency budgets, or when standard per-request concurrency already managed by `net/http` suffices.

## 7. Running and Testing

From the repository root:

```powershell
go run ./04-concurrency/worker-pool
go test -v ./04-concurrency/worker-pool
```

*(Also verified with zero arbitrary sleeps and `-race` in [CI](../../.github/workflows/ci.yml)).*

Expected output:

```text
jobs: 4 result-sum: 20
```

*(Individual completion order across workers is non-deterministic, whereas item count and total sum are invariants).*

## 8. Related Topics and Bibliographic References

- **Prerequisite:** [Synchronized Counter](../safe-counter/README.en.md).
- **Next step:** [Batch and Stream Processing](../../08-data-systems/batch-stream/README.en.md) and [Background Email Worker](../../projects/background-email-worker/README.en.md).
- **Reference books ([catalog](../../references/books.en.md)):**
  - **Book 02 — *Concurrency in Go***: Ch. 04 (*Channels & Select*), Ch. 05 (*Goroutine leak prevention, Pipelines, Fan-out*), Ch. 06 (*Context & Lifecycle*), and Ch. 08 (*Go scheduler*).
  - **Book 01 — *Learning Go***: Ch. 12 (*Concurrency*) and Ch. 14 (*Context*).
  - **Book 06 — *100 Go Mistakes***: Ch. 08 (*Goroutine lifecycle & termination*).
