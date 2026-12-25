# Go Scheduler (M:P:G), Work Stealing, and `GOMAXPROCS` (`scheduler-runtime`)

> 🌐 **Language / Idioma:** [Español](README.md) | **English**

## 1. Definition and Why It Exists

Spawning OS threads carries multi-megabyte fixed stacks and expensive kernel context switches. Go's runtime embeds its own **cooperative scheduler with asynchronous preemption (*M:P:G scheduler*)**, multiplexing tens of thousands of lightweight goroutines onto a small pool of OS threads via **work stealing**. Understanding how Go schedules work prevents two opposite pitfalls: assuming "more concurrency is always faster" and mistaking incidental runtime scheduling behavior for language guarantees.

## 2. Mental Model: The M:P:G Architecture

- **`G` (Goroutine):** lightweight execution unit (~2 KB dynamically growable initial stack, instruction pointer, and scheduling state).
- **`M` (Machine):** real OS kernel thread.
- **`P` (Processor):** logical execution resource context required to run Go code. The count of `P`s equals **`runtime.GOMAXPROCS(0)`** (defaulting to the visible logical CPU count).
- **Local run queues and *Work Stealing* (*Book 02 Ch. 08*):**
  1. Each `P` owns a lock-free fast-path *Local Run Queue* (LRQ), complemented by a *Global Run Queue* (GRQ) and the asynchronous *netpoller*.
  2. Whenever a `P` drains its local queue, it attempts to **steal half of the runnable goroutines** from another randomly chosen `P`'s local queue (*work stealing*), keeping CPU cores balanced.
  3. When a goroutine parks on network I/O or a channel operation, only `G` parks without blocking the underlying `M`; if `G` makes a blocking OS *syscall*, `P` detaches (*handoff*) onto another `M` so remaining runnable goroutines continue executing uninterrupted.

## 3. Workload Type and Sizing (`ParallelChunkSum`)

Following **Book 04 (Ch. 03)** and **Book 06 (#56 and #59)**:
- **I/O-bound workloads:** goroutines spend 99% of their lifetime parked on the *netpoller* awaiting network responses; running hundreds or thousands of active goroutines over `GOMAXPROCS = 8` makes complete sense (bounded by downstream service capacity).
- **CPU-bound workloads:** no pure CPU algorithm runs faster with 10,000 goroutines than with `GOMAXPROCS` goroutines; piling on thousands of extra goroutines only adds scheduling overhead and degrades CPU cache locality.
- In [main.go](main.go), `ParallelChunkSum` splits the input slice into `GOMAXPROCS` contiguous chunks and **accumulates into a stack-local `localSum`** before writing `partials[slot]` once, preventing *false sharing* (which occurs when concurrent cores repeatedly execute `partials[slot] += v` on adjacent elements sharing the same 64-byte CPU cache line!).

## 4. Real-World Use Cases

- **High-concurrency HTTP and WebSocket gateways (*I/O-bound* on the *netpoller*):** serving tens of thousands of concurrent connections across a handful of OS threads thanks to non-blocking goroutine (`G`) parking over `M:P`.
- **In-memory batch analytics and numerical reductions (`ParallelChunkSum`):** slicing large price, telemetry, or feature vectors into `GOMAXPROCS` contiguous chunks using stack-local accumulators to utilize all CPU cores without 64B cache-line *false sharing*.
- **Right-sizing Go pods on Kubernetes and Linux containers (`GOMAXPROCS`):** matching logical processor count `P` to the container's actual `limits.cpu` quota to prevent Linux *CFS CPU throttling* pauses and artificial $p_{99}$ latency spikes.

## 5. Architectural Thinking: Abstraction vs Guarantee

- **Scheduling order is NOT a language guarantee:** never write code whose correctness relies on which goroutine runs first or on inserting `runtime.Gosched()`. Whenever ordering matters, enforce it explicitly via channels, `WaitGroup`, or mutexes.
- **`GOMAXPROCS` in containers (*Book 06 Ch. 11*):** ensure `GOMAXPROCS` matches the container's actual CPU quota; over-provisioning `GOMAXPROCS` inside a pod capped at 1 vCPU causes Linux CFS *CPU throttling* and spikes tail latency.

## 5. Bad vs Good

```go
// BAD 1: spawning 1 goroutine per element for tiny CPU-bound work and mutating a shared slice on every inner-loop step.
for i := range partials {
    go func(slot int) {
        for _, v := range chunk {
            partials[slot] += v // False sharing: continuously invalidates the 64B cache line across CPU cores!
        }
    }(i)
}

// GOOD: bound workers to GOMAXPROCS and accumulate in a local variable `localSum` before storing `partials[slot] = localSum`.
```

### Common Mistakes
- Believing `runtime.GOMAXPROCS(1)` eliminates logical *race conditions* (the scheduler still preempts goroutines asynchronously at safe points, so two goroutines multiplexed on a single `P` still interleave and corrupt unguarded multi-step invariants!).
- Calling `runtime.GOMAXPROCS` repeatedly on hot paths (changing it triggers a *Stop-The-World* pause to resize `P` structures).

## 6. When to Use / When to Avoid

- **Parallelize across `GOMAXPROCS` chunks:** only when the in-memory dataset is large enough to amortize goroutine launch and `WaitGroup` synchronization (always verify with `go test -bench`, as shown in [06 — Performance](../../06-performance/experiments/README.en.md)).
- **Avoid parallelizing** small slices (< a few thousand simple integers), where a single-core sequential loop runs faster and allocates `0 B/op`.

## 7. Running and Testing

From the repository root:

```powershell
go run ./04-concurrency/scheduler-runtime
go test -v -cover ./04-concurrency/scheduler-runtime
```

Representative output (varies with machine logical cores):

```text
gomaxprocs=16 sum=5050
```

## 8. Related Topics and Bibliographic References

- **Prerequisite:** [Concurrency at Scale](../concurrency-at-scale/README.en.md).
- **Next step:** [Performance Experiments and Execution Tracing (`go tool trace`)](../../06-performance/experiments/README.en.md).
- **Reference books ([catalog](../../references/books.en.md)):**
  - **Book 02 — *Concurrency in Go***: Ch. 03 (`GOMAXPROCS`) and Ch. 08 (*Go Runtime & Scheduling: work stealing vs continuation stealing, M:P:G*).
  - **Book 04 — *Efficient Go***: Ch. 03 (*OS scheduler vs Go runtime scheduler, Concurrency and CPU utilization*).
  - **Book 06 — *100 Go Mistakes***: Ch. 07 (*#56 Thinking concurrency is always faster, #59 Not understanding the concurrency impacts of a workload type*) and Ch. 11 (*#92 Writing concurrent code that leads to false sharing, #99 Go in Docker/Kubernetes*).
