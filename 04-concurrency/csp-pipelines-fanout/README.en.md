# CSP Pipelines, Confinement, Fan-out/Fan-in, and Future (`csp-pipelines-fanout`)

> 🌐 **Language / Idioma:** [Español](README.md) | **English**

## 1. Definition and Why It Exists

Go's *Communicating Sequential Processes* (CSP) proverb—*"Do not communicate by sharing memory; instead, share memory by communicating"*—shines brightest when connecting independent stages through read-only channels (`<-chan T`). This unit implements four foundational patterns from **Book 02 (*Concurrency in Go*)** and **Book 07 (*Cloud Native Go*)**:
- **Lexical Confinement:** restricting write access to data and its output channel to a single owning goroutine, eliminating the need for mutexes.
- **Generators and Pipelines:** functions transforming an input stream `<-chan A` into `<-chan B` under uniform cancellation.
- **Fan-out / Fan-in:** distributing an expensive stage across multiple worker goroutines (*fan-out*) and multiplexing their outputs back onto a single channel (*fan-in*).
- **Future (`Async` / `Await`):** starting a single-result asynchronous computation while decoupling launch time from the point where its result is awaited.

## 2. Mental Model and How It Works

In [main.go](main.go):
1. **Confinement in `generateConfined`:** defensively clones the input slice (`ownedCopy`) and creates `out := make(chan int)` locally. Callers only receive `<-chan int`: no code outside that generator goroutine can send to or close `out`.
2. **Composable stage (`squareStage`):** reads from `in`, computes `v * v`, and publishes to `out`, honoring `<-ctx.Done()` on both receive and send while guaranteeing `defer close(out)` on exit.
3. **Safe multiplexing (`fanIn`):** spawns one forwarder goroutine per *fan-out* channel, awaits them all via `sync.WaitGroup` inside a dedicated coordinator goroutine, and closes `merged` exactly once.
4. **Buffer-`1` channel in `Future` (`Async`):** `make(chan futureResult[T], 1)` is a crucial architectural detail: if the caller of `Await` cancels its context and walks away before `fn` finishes, the `Async` goroutine can still deposit its single result into the size-`1` buffer and exit cleanly rather than blocking forever (*goroutine leak prevention*).

## 3. Real-World Use Cases

- **Lexical confinement (`generateConfined`):** log-file tailers or event ingesters where a single owning goroutine manages mutable buffers and emits immutable records over `<-chan T` without locks or data races.
- **Staged pipelines (`squareStage`) + *Fan-out / Fan-in*:** document, billing, or telemetry workflows (parse → validate/enrich via remote API or compress across $N$ parallel workers → persist) scaling out only the bottleneck middle stage.
- **`Future` pattern (`Async` / `Await` with capacity-`1` channel):** BFF or composite REST handlers launching user-profile, wallet-balance, and recent-orders lookups concurrently and awaiting them under the request deadline without leaking goroutines on early abort.

## 4. Architectural Thinking and Trade-offs

- **Element ordering:** a linear 1-goroutine-per-stage pipeline preserves FIFO ordering; introducing **fan-out / fan-in breaks relative element order** unless you attach sequence numbers and reorder downstream.
- **Per-item channel overhead:** pushing tiny integers across 4 chained channels costs hundreds of nanoseconds per channel handoff; for CPU-intensive workloads, pass **immutable batches (slices)** over channels rather than individual scalars.

## 5. Bad vs Good

```go
// BAD: Future backed by an unbuffered channel `make(chan result)` (capacity 0).
ch := make(chan result)
go func() {
    ch <- compute() // If the caller canceled its wait and never reads `ch`, this goroutine leaks for life!
}()

// GOOD: capacity-1 channel `make(chan futureResult[T], 1)` for single-result producer goroutines.
```

### Common Mistakes
- Sharing a mutable slice with a generator goroutine while the caller keeps mutating it outside (*confinement violation*).
- Closing `merged` inside each `fanIn` forwarder instead of waiting on `wg.Wait()` in a single coordinator goroutine.

## 6. When to Use / When to Avoid

- **Use Pipelines + Fan-out/Fan-in:** when stages run at different rates, benefit from state isolation, and process medium-to-coarse-grained work items.
- **Use `Future`:** to kick off 2 or 3 concurrent I/O calls returning distinct result types.

## 7. Running and Testing

From the repository root:

```powershell
go run ./04-concurrency/csp-pipelines-fanout
go test -v -cover ./04-concurrency/csp-pipelines-fanout
```

Expected output:

```text
squares-sum=30 future=40
```

## 8. Related Topics and Bibliographic References

- **Prerequisite:** [Worker Pool and Cancellation](../worker-pool/README.en.md).
- **Next step:** [Advanced Channel Composition (`or`, `tee`, `bridge`)](../channel-composition/README.en.md).
- **Reference books ([catalog](../../references/books.en.md)):**
  - **Book 02 — *Concurrency in Go***: Ch. 02 (*CSP philosophy*) and Ch. 05 (*Confinement, Pipelines, Generators, Fan-out, Fan-in*).
  - **Book 07 — *Cloud Native Go***: Ch. 4 (*Concurrency patterns: Fan-in, Fan-out, Future*).
  - **Book 06 — *100 Go Mistakes***: Ch. 08 (*#64 Channel capacity=1 for single-result goroutines*).
