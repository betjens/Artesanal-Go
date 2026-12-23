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

## Use Cases

- In-memory caches, configuration tables, and stores accessed simultaneously by hundreds of HTTP request goroutines.
- Multi-stage asynchronous pipelines, BFF aggregators with fail-fast cancellation on the first error, and replicated (*hedged*) requests to shave tail latency ($p_{99}$).
- Contention-free, false-sharing-free chunk partitioning for CPU-bound algorithms tuned to `GOMAXPROCS`.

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
