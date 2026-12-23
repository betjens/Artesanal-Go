# 06 — Performance (`06-performance`)

> 🌐 **Language / Idioma:** [Español](README.md) | **English**

## Pedagogical Goal

Evaluate and optimize Go software with empirical rigor: distinguish asymptotic complexity (Big-O) from real-world measurements, design reproducible benchmarks free from compiler traps or *in-place* mutations, profile CPU and memory with `pprof` using before/after comparisons, apply the **Three Rs** method (*Reduce, Reuse, Recycle* with `sync.Pool`), and optimize physical layout in CPU caches (AoS vs SoA and eliminating *false sharing*).

## Concepts and Recommended Order

| Order | Concept | Level | Status |
|---|---|---|---|
| 1 | [Performance Experiments (`experiments`)](experiments/README.en.md) | Deep Dive | Implemented and tested |
| 2 | [Benchmark Methodology and Pitfalls (`benchmark-pitfalls`)](benchmark-pitfalls/README.en.md) | Deep Dive | Implemented and tested |
| 3 | [*Three Rs* Optimization and `sync.Pool` (`three-rs-optimization`)](three-rs-optimization/README.en.md) | Advanced | Implemented and tested |
| 4 | [CPU Memory Layout: AoS vs SoA and False Sharing (`memory-layout-alignment`)](memory-layout-alignment/README.en.md) | Advanced | Implemented and tested |

## Prerequisites

- [02 — Data Structures and Memory](../02-data-structures-memory/README.en.md), [04 — Concurrency](../04-concurrency/README.en.md), and [05 — Testing and Quality](../05-testing-quality/README.en.md).

## Use Cases

- Evidence-based data structure selection, zero-allocation *streaming* parsers, and controlled recycling of temporary buffers on *hot paths*.
- Diagnosing Garbage Collector pressure, unnecessary heap escapes, cache-line waste, and inter-core *false sharing* before scaling horizontally.

## Architectural Thinking

Correctness, readability, and simplicity come before micro-optimization:
1. Always define measurable requirements before optimizing, and verify with tests that the optimized version is functionally equivalent to the baseline.
2. The largest gains come first from **doing less work** (algorithm and *streaming*), next from **reusing local memory**, and only as a last resort from **recycling with `sync.Pool`** (always remembering that `sync.Pool` can be cleared by the GC on any cycle and is not a persistent cache).
3. Always document the measurement environment and the added complexity trade-off.

## Execution and Tests

From the repository root:

```powershell
go test -v -cover ./06-performance/...
go test -run '^$' -bench . -benchmem ./06-performance/...
```

## External Dependencies and Fakes

- **External dependencies:** None (`testing`, `go tool pprof`, `go tool trace`, `sync.Pool`, and `-gcflags=-m`).
- **Required fakes:** Not applicable; benchmark inputs are generated deterministically and repeatably in memory.

## Related Sections and References

- Related to: [03 — Struct Alignment (`reflection-unsafe-notes`)](../03-types-functions-errors/reflection-unsafe-notes/README.en.md), [04 — M:P:G Scheduler (`scheduler-runtime`)](../04-concurrency/scheduler-runtime/README.en.md), and [14 — Observability](../14-observability/README.en.md).
- **Bibliography:** [Book 04 — *Efficient Go*](../references/books.en.md) (Ch. 01–10 complete); [Book 06 — *100 Go Mistakes*](../references/books.en.md) (Ch. 04, 10, and 11).
