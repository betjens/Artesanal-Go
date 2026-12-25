# 04 — Concurrency (`04-concurrency`)

> 🌐 **Language / Idioma:** [Español](README.md) | **English**

## Learning Objective

Design safe, bounded, composable, and cancelable concurrent code in Go by mastering both shared-memory synchronization (`sync.Mutex`, `RWMutex`, `Once`, `Cond`, `sync/atomic`, and the Go Memory Model) and CSP-style composition (pipelines, lexical confinement, `fan-out`/`fan-in`, `Future`, `or`, `orDone`, `tee`, `bridge`), production-scale concurrent resilience patterns (error groups, *heartbeats*, *hedging*, *token bucket*), and the runtime M:P:G scheduler.

## Concepts and Recommended Order

| Order | Concept | Level | Status |
|---|---|---|---|
| 1 | [Synchronized Counter (`safe-counter`)](safe-counter/README.en.md) | Foundations | Implemented and tested |
| 2 | [Memory Model and Concurrency Hazards (`memory-model-hazards`)](memory-model-hazards/README.en.md) | Foundations / Deep Dive | Implemented and tested |
| 3 | [Advanced `sync` Primitives and `atomic` (`sync-primitives`)](sync-primitives/README.en.md) | Deep Dive | Implemented and tested |
| 4 | [Worker Pool and Cancellation (`worker-pool`)](worker-pool/README.en.md) | Deep Dive | Implemented and tested |
| 5 | [CSP Pipelines, Confinement, Fan-out/Fan-in, and Future (`csp-pipelines-fanout`)](csp-pipelines-fanout/README.en.md) | Deep Dive | Implemented and tested |
| 6 | [Advanced Channel Composition: `or`, `orDone`, `tee`, and `bridge` (`channel-composition`)](channel-composition/README.en.md) | Advanced | Implemented and tested |
| 7 | [Concurrency at Scale: TaskGroup, Heartbeats, Hedging, and Token Bucket (`concurrency-at-scale`)](concurrency-at-scale/README.en.md) | Advanced | Implemented and tested |
| 8 | [Go Scheduler (M:P:G), Work Stealing, and `GOMAXPROCS` (`scheduler-runtime`)](scheduler-runtime/README.en.md) | Advanced | Implemented and tested |

## Prerequisites

- [02 — Data Structures and Memory](../02-data-structures-memory/README.en.md) and [03 — Types, Functions, and Errors](../03-types-functions-errors/README.en.md).

## Real-World Use Cases

- **Counters and shared in-memory state (`safe-counter`):** in-process metrics, active session tables, per-IP rate counters, and key-value shards hit simultaneously by hundreds of HTTP request goroutines.
- **Deadlock-free multi-resource coordination (`memory-model-hazards`):** atomic transfers across two in-memory accounts or shards (total lock ordering), asymmetric contention resolution (*livelock* prevention), and fair work scheduling against *starvation*.
- **Hot-reloaded config and lazy initialization (`sync-primitives`):** read-heavy feature-flag and routing tables (`RWMutex`), one-time template or certificate loading (`Once`), reusable multi-round barriers (`Cond`), and lock-free telemetry flags (`atomic`).
- **Resource-bounded ingestion and dispatch (`worker-pool`):** email, webhook, or media-processing queues capping simultaneous downstream DB/API connections with clean `context.Context` cancellation.
- **Staged stream transformations and parallel BFF aggregation (`csp-pipelines-fanout`):** in-memory ETL pipelines using lexical confinement, *fan-out/fan-in* across CPU/IO-heavy stages, and concurrent independent backend lookups via `Future` (`Async`/`Await`).
- **Event-stream routing and bifurcation (`channel-composition`):** composite cancellation on the first of many signals (`or`), cancellation-aware consumption (`orDone`), teeing an event stream toward both storage and audit sinks (`tee`), and flattening paginated async channels (`bridge`).
- **Tail-latency-resilient microservices (`concurrency-at-scale`):** fail-fast sibling cancellation on first error (`TaskGroup`), liveness pulses for long-running workers (*heartbeats*), hedged reads against slow replicas ($p_{99}$ reduction), and burst smoothing (*Token Bucket*).
- **CPU-bound batch analytics and container tuning (`scheduler-runtime`):** partitioning numerical workloads into `GOMAXPROCS` slices without *false sharing*, and aligning `GOMAXPROCS` with Kubernetes pod CPU quotas to avoid Linux CFS throttling.

## Race Conditions and Their Types

In concurrent systems engineering, distinguishing a **Data Race** from a **Logical Race Condition** is critical:
- **Data Race (memory level):** occurs when two or more goroutines concurrently access the same memory address, at least one writes, and no synchronization (*happens-before*) orders them. It leads to undefined or memory-unsafe behavior.
- **Race Condition (semantic/domain level):** occurs whenever program correctness depends on non-deterministic timing or interleaving order. **A Go service can report `0` data races under `go test -race` and still suffer catastrophic logical race conditions.**

### Practical Taxonomy of Race Conditions in Go and Backend Systems

| Race Condition Type | Caught by `go test -race`? | Mechanics and Real Production Symptom | Idiomatic Go Solution |
|---|---|---|---|
| **1. Scalar Data Race (*Read-Modify-Write*)** | **Yes** (when that code path executes during tests) | Two goroutines run `counter++` or flip a plain `bool` without synchronization; increments silently disappear or a loop never observes a state transition cached in a CPU register. | `sync/atomic` (`atomic.Int64`, `atomic.Bool`) for standalone values, or `sync.Mutex` when tied to a multi-field invariant ([`safe-counter`](safe-counter/README.en.md)). |
| **2. Structural Data Race (*Torn Reads / Concurrent Map Crash*)** | **Yes** | Concurrent read/write on a Go `map` terminates the entire process with `fatal error: concurrent map read and map write` (unrecoverable via `recover`). On multi-word headers (`slice` `{ptr,len,cap}`, `string`, `interface` `{itab,data}`) it causes torn headers and memory corruption. | Guard the `map` or `slice` behind `sync.Mutex` / `sync.RWMutex`, or confine write ownership to a single goroutine ([`csp-pipelines-fanout`](csp-pipelines-fanout/README.en.md)). |
| **3. Logical *Check-Then-Act* / TOCTOU (*Time-of-Check to Time-of-Use*)** | **No** (each individual call acquires/releases its own lock) | Goroutines A and B both check `if store.GetBalance(id) >= 100` (both observe `100`) and then both call `store.Withdraw(id, 100)`, driving balance to `-100` (double spend, inventory overselling, or replaying a single-use token). | Combine validation and state mutation inside **a single atomic method holding the lock once** (e.g., single-step `Consume` in [`token-activation-reset`](../12-security/token-activation-reset/README.en.md)). |
| **4. Order Violation** | **Partially** (only if unsynchronized memory touches overlap) | A consumer goroutine reads a shared dependency assuming a startup goroutine has already initialized it without awaiting a barrier; causes sporadic `nil pointer dereference` crashes under startup load or different `GOMAXPROCS`. | Enforce explicit *happens-before* edges via `sync.Once`, `WaitGroup.Wait()`, or closing/receiving from a `ready` channel ([`sync-primitives`](sync-primitives/README.en.md)). |
| **5. Lifecycle, Channel-Close, and Cancellation Races** | **Sometimes** (`WaitGroup` misuse / concurrent send-close) | Calling `wg.Add(1)` inside the child goroutine after `wg.Wait()`, closing a shared output channel from multiple workers (`panic: send on closed channel`), or a context timeout firing while a worker tries to send on an unbuffered channel (permanent goroutine leak). | Use `wg.Go(...)` (Go 1.25+), close output channels from a single coordinator after `wg.Wait()`, guard sends with `select` + `<-ctx.Done()`, and use buffer `1`/`N` channels for `Future` and *hedging* ([`worker-pool`](worker-pool/README.en.md), [`concurrency-at-scale`](concurrency-at-scale/README.en.md)). |
| **6. Distributed / Cross-Request Race Conditions** | **No** (spans separate HTTP requests or cluster nodes) | Two concurrent HTTP clients read record version `1` and overwrite each other (*Lost Update*), make conflicting decisions against concurrent snapshots (*Write Skew*), or a GC-paused former leader writes stale data (*split-brain*). | *Optimistic Concurrency Control* (`expected_version` → `409 Conflict` in [`notes-api`](../11-web-development/notes-api/README.en.md)), SSI checks ([`mvcc-isolation-anomalies`](../08-data-systems/mvcc-isolation-anomalies/README.en.md)), and monotonic *Fencing Tokens* ([`logical-clocks-leases`](../09-distributed-systems/logical-clocks-leases/README.en.md)). |

> **Operational note on `-race`:** Go's race detector instruments dynamic memory accesses actually executed at runtime (carrying roughly `2×–10×` CPU and `5×–10×` memory overhead, making it ideal for CI and staging load tests rather than every production binary). If a concurrent code path is never exercised by tests, `-race` cannot flag it—always pair `go test -race` with deterministic concurrency tests and explicit lock-invariant design.

## Architectural Thinking

Every goroutine must have a **clear owner, a guaranteed termination condition, and an explicit memory/concurrency budget**:
1. Use `sync` primitives when the responsibility is protecting internal struct invariants or coordinating repeatable state transitions.
2. Use channels, lexical confinement, and `context.Context` when transferring ownership of data streams or wiring cancelable pipeline stages without shared locks.
3. Size channel buffers deliberately (e.g., capacity `1` in `Future` or `N` in `HedgedRequest`) so no producer goroutine leaks if a consumer walks away early.

## Running and Testing

From the repository root:

```powershell
go test -v -cover ./04-concurrency/...
```

*(In environments with `CGO_ENABLED=1` and a C compiler—such as the [CI](../.github/workflows/ci.yml) pipeline—`go test -race -cover ./04-concurrency/...` is executed automatically).*

## External Dependencies and Fakes

- **External dependencies:** None (100% standard library).
- **Determinism:** Not a single test across all 8 units uses `time.Sleep`; timing and concurrency coordination are verified exclusively via channels, `WaitGroup`, barriers, and explicit injected clocks (`AllowAt(now)`).

## Related Sections and References

- Applied in: [Background Email Worker](../projects/background-email-worker/README.en.md), [Cloud Native KV](../projects/cloud-native-kv/README.en.md), [06 — Performance](../06-performance/README.en.md), and [13 — Resilience and Scalability](../13-resilience-scalability/README.en.md).
- **Bibliography:** [Book 02 — *Concurrency in Go*](../references/books.en.md) (Ch. 01–08 complete); [Book 01 — *Learning Go*](../references/books.en.md) (Ch. 12 and 14); [Book 04 — *Efficient Go*](../references/books.en.md) (Ch. 03); [Book 06 — *100 Go Mistakes*](../references/books.en.md) (Ch. 07, 08, 10, and 11); [Book 07 — *Cloud Native Go*](../references/books.en.md) (Ch. 4).
