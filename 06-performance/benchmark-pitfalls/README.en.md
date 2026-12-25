# Benchmark Methodology and Pitfalls (`benchmark-pitfalls`)

> 🌐 **Language / Idioma:** [Español](README.md) | **English**

## 1. Definition and Why It Exists

A poorly written benchmark is worse than having no benchmark at all: it leads teams into complex architectural decisions backed by bogus numbers. According to **Book 04 (*Efficient Go*, Ch. 06 and 07)** and **Book 06 (*100 Go Mistakes*, Ch. 10)**, before optimizing you must distinguish evaluation levels and avoid Go's classic measurement pitfalls.

## 2. Evaluation Levels and Mental Model

1. **Performance Testing Hierarchy (*Efficient Go Ch. 07*):**
   - **Microbenchmarks (`testing.B`):** measure an isolated function or algorithm in nanoseconds/microseconds to compare allocations and CPU usage; they do not capture network I/O, real OS contention, or user-perceived latency.
   - **Macrobenchmarks:** exercise multiple components integrated in-process (e.g., HTTP handler + serializer + fake/local store).
   - **End-to-End Benchmarks:** evaluate the deployed service under realistic traffic in a production-equivalent environment.
2. **Reproducible Pitfalls in [main_test.go](main_test.go):**
   - **Including setup cost (`BenchmarkSetupIncludedBad`):** generating `dataset` inside the `for i := 0; i < b.N` loop adds the cost of the pseudo-random generator to the function under test.
   - ***In-place* mutation of the input (`BenchmarkInPlaceMutationBad`):** calling `sort.Ints(dataset)` on the same shared slice sorts the data on iteration `0`, and for the remaining `b.N - 1` iterations **measures how long `sort.Ints` takes on an already-sorted slice** (producing a falsely 5× faster result).
   - **Controlled design (`BenchmarkFilterAndSortControlled`):** generates deterministic data (`MakeDeterministicDataset`), calls `b.ResetTimer()` once outside the loop, clones before sorting, parameterizes sizes with sub-benchmarks (`size=64`, `256`, `1024`), and assigns the result to `benchmarkSink`.

## 3. Real-World Use Cases

- **Isolating expensive fixture setup (`b.ResetTimer`):** accurately measuring cryptographic verifiers, template renderers, or query planners without inflating per-operation latency with synthetic test-data generation.
- **Guarding against *in-place* input mutation:** honestly benchmarking sorting, deduplication, or buffer-compaction routines over untouched inputs rather than accidentally timing an already-sorted slice on iterations `1..b.N-1`.
- **Multi-scale crossover analysis (`b.Run("size=...")`):** empirically finding the exact payload size where an $O(n)$ hash set overtakes a zero-allocation linear scan (e.g., 16 HTTP headers vs 10,000 batch IDs).
- **CI performance regression gates (`benchmarkSink` + `-count`):** preventing compiler dead-code elimination on pure helpers and collecting statistically stable `B/op` and `allocs/op` samples across library releases.

## 4. Architectural Thinking and Trade-offs

- **Observer effect and `StopTimer`/`StartTimer`:** calling `b.StopTimer()` and `b.StartTimer()` *inside* every iteration of a fast microbenchmark lasting only a few hundred nanoseconds introduces more clock overhead and variance than the measured function itself. Prefer pre-generating an immutable batch outside the loop and calling `b.ResetTimer()` once.
- **Requirements first (*TFBO*):** always define concrete latency or memory targets before complicating a readable algorithm.

## 5. Bad vs Good

```go
// BAD: mutating the input slice on every iteration of the b.N loop.
dataset := MakeDeterministicDataset(256)
b.ResetTimer()
for i := 0; i < b.N; i++ {
    sort.Ints(dataset) // Iterations 1..b.N-1 receive an already-sorted slice!
}

// GOOD: preserve input immutability, isolate setup with b.ResetTimer(), and anchor sink.
dataset := MakeDeterministicDataset(256)
b.ReportAllocs()
b.ResetTimer()
var local []int
for i := 0; i < b.N; i++ {
    local = FilterAndSortPositive(dataset)
}
benchmarkSink = local
```

### Common Mistakes
- Comparing a single run (`-count=1`) while ignoring thermal throttling or OS background processes (run at least `-count=5` or `-count=10` when making real decisions).
- Extrapolating a 100 ns gain at `size=64` to workloads of `size=1_000_000` without parameterizing sizes via `b.Run`.

## 6. Measured Empirical Evidence

Measurement environment: `go1.27.5 windows/amd64`, CPU `AMD Ryzen 9 5900HX` (16 logical threads):

| Benchmark (`size=256` unless noted) | Measured Time | Memory / op | Allocs / op | Technical Observation |
|---|---|---|---|---|
| `BenchmarkSetupIncludedBad` | `1,167 ns/op` | `2,048 B/op` | `1 allocs/op` | Inflated by ~37% due to the generator inside the loop |
| `BenchmarkInPlaceMutationBad` | `161.5 ns/op` | `0 B/op` | `0 allocs/op` | **False positive (5.3× lower)** from measuring already-sorted data |
| `FilterAndSortControlled/size=64` | `176.2 ns/op` | `512 B/op` | `1 allocs/op` | Real controlled scale ($n=64$) |
| `FilterAndSortControlled/size=256` | `852.6 ns/op` | `2,048 B/op` | `1 allocs/op` | Real controlled scale ($n=256$, $O(n \log n)$ growth) |
| `FilterAndSortControlled/size=1024` | `4,525 ns/op` | `8,192 B/op` | `1 allocs/op` | Real controlled scale ($n=1024$) |

## 7. Execution and Tests

From the repository root:

```powershell
go run ./06-performance/benchmark-pitfalls
go test -v -cover ./06-performance/benchmark-pitfalls
go test -run '^$' -bench . -benchmem -count 3 ./06-performance/benchmark-pitfalls
```

## 8. Related Topics and Bibliographic References

- **Prerequisite:** [Performance Experiments](../experiments/README.en.md).
- **Next step:** [*Three Rs* Optimization and `sync.Pool`](../three-rs-optimization/README.en.md).
- **Reference books ([catalog](../../references/books.en.md)):**
  - **Book 04 — *Efficient Go***: Ch. 01 (*Efficiency workflow*), Ch. 06 (*Benchmark reliability & reproducibility*), and Ch. 07 (*Microbenchmarks, macrobenchmarks, inputs, variance & correctness*).
  - **Book 06 — *100 Go Mistakes***: Ch. 10 (*#89 Writing inaccurate benchmarks: timer management, compiler optimizations, observer effect*).
