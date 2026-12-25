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

## Real-World Use Cases

- **Empirical algorithm and allocation trade-offs (`experiments`):** choosing between zero-allocation linear scans and $O(n)$ `map` sets by payload size, assembling outputs via `strings.Builder.Grow`, writing L1/L2 cache-friendly loops, and auditing heap escapes (`-gcflags=-m`).
- **Trustworthy benchmark harness design (`benchmark-pitfalls`):** evaluating candidate algorithms while isolating fixture setup (`b.ResetTimer`), preventing misleading *in-place* input mutation, sweeping input scales via `b.Run`, and anchoring sinks against dead-code elimination.
- **Relieving GC pressure on high-throughput hot paths (`three-rs-optimization`):** zero-allocation *streaming* log/telemetry parsers (*Reduce*), reusable scratch buffers (*Reuse*), and cap-bounded `*bytes.Buffer` pooling via `sync.Pool` (*Recycle*) validated with `pprof -diff_base`.
- **Hardware-sympathetic CPU cache layout (`memory-layout-alignment`):** 2× faster in-memory analytical scans using columnar *Struct of Arrays* (SoA) layouts and 8× faster multi-core atomic counters by eliminating *false sharing* via 64-byte cache-line padding.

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
