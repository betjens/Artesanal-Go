# Performance Experiments (`experiments`)

> 🌐 **Language / Idioma:** [Español](README.md) | **English**

## 1. Definition and Why It Exists

Performance intuitions often fail unless tested against the actual costs of the CPU, cache hierarchy, and Garbage Collector. This package demonstrates four pillars of Go performance engineering through reproducible experiments: **algorithmic complexity vs allocations**, **efficient string building**, **spatial locality in CPU caches**, and **compiler escape analysis**.

## 2. Mental Model and How It Works

In [main.go](main.go) and [benchmark_test.go](benchmark_test.go) ($n$ = number of elements or matrix dimension):
1. **Complexity vs Memory (`hasDuplicateQuadratic` vs `hasDuplicateMap`):**
   - The nested double loop has $O(n^2)$ worst-case time complexity, but $O(1)$ auxiliary memory (`0 allocs/op`).
   - The `map[int]struct{}` set lowers expected time to $O(n)$, paying $O(n)$ auxiliary memory on the heap. For tiny $n$, zero-allocation $O(n^2)$ can win; beyond tens or hundreds of elements, $O(n)$ dominates clearly.
2. **`string` Immutability and Allocations (`BenchmarkStringBuild`):**
   - Because `string` in Go is immutable, `result += part` inside a loop allocates and copies a brand-new string on every iteration ($O(k^2)$ bytes copied for $k$ parts).
   - `strings.Builder` with `builder.Grow(length)` preallocates a single exact buffer (`1 alloc/op`).
3. **CPU Cache Hierarchy (`sumRows` vs `sumColumns`):**
   - Both algorithms execute exact $N \times N$ additions ($O(N^2)$), yet `sumRows` traverses contiguous memory taking advantage of processor cache lines (64 bytes), whereas `sumColumns` jumps across rows causing *cache misses* that make it 2×–3× slower.
4. **Sinks Against Dead-Code Elimination and Escape Analysis:**
   - Benchmarks assign their results to package-level global variables (`benchmarkBool`, `benchmarkString`, `benchmarkTotal`) to prevent the compiler from optimizing away calls whose return values go unobserved.
   - `makePointValue` vs `makePointPointer` lets you verify with `-gcflags=-m` when a value stays on the stack versus when it escapes to the heap.

## 3. Real-World Use Cases

- **Size-aware selection between zero-alloc $O(n^2)$ and $O(n)$ `map` sets:** using zero-allocation linear scans on small HTTP header lists or JWT claims ($n \le 16$) while switching to `map[ID]struct{}` sets when deduplicating batches of thousands of ingestion events.
- **Preallocated string assembly (`strings.Builder` + `Grow`):** building dynamic SQL `IN (...)` clauses, Prometheus text-exposition payloads, or CSV/NDJSON exports in a single heap allocation.
- **Spatial locality in CPU caches (contiguous row-major traversal):** aggregating time-series windows, ML feature matrices, or image buffers sequentially so hardware prefetchers utilize full 64-byte cache lines instead of stalling on cache misses.
- **Profiling with `pprof` and Escape Analysis (`-gcflags=-m`):** designing value-semantic helpers and request structs that stay on the goroutine stack in high-RPS services, cutting Garbage Collector scan CPU and tail latency.

## 4. Architectural Thinking and Trade-offs

- **Do not extrapolate an isolated microbenchmark directly to production:** a change saving 200 ns in an isolated microbenchmark may be irrelevant next to a 5 ms network query, or conversely critical if executed $10^6$ times per second to relieve GC pressure.
- **Measure before and re-run functional tests after:** [main_test.go](main_test.go) verifies that `hasDuplicateQuadratic` and `hasDuplicateMap`, as well as `buildWithConcat`, `buildWithJoin`, and `buildWithBuilder`, are functionally equivalent before comparing their runtimes.

## 5. Bad vs Good

```go
// BAD: concatenating with += in a loop and discarding the result in the benchmark.
func BenchmarkBad(b *testing.B) {
    for i := 0; i < b.N; i++ {
        _ = buildWithConcat(parts) // Risk of distorted compiler optimization + O(k) allocs/op.
    }
}

// GOOD: preallocate with strings.Builder.Grow and anchor the result in an observable variable.
func BenchmarkGood(b *testing.B) {
    b.ReportAllocs()
    for i := 0; i < b.N; i++ {
        benchmarkString = buildWithBuilder(parts)
    }
}
```

### Common Mistakes
- Assuming returning a pointer `*T` is always faster than returning a small struct `T` by value (escaping to the heap usually costs far more than copying a few words in registers/stack).
- Treating a single benchmark run without `-count` or system load control as definitive proof.

## 6. When to Use / When to Avoid

- **Use profiling and benchmarks:** whenever there is a measurable latency, throughput, or memory/GC budget requirement.
- **Avoid:** sacrificing architectural clarity without first locating the real bottleneck with `pprof`.

## 7. Execution, Diagnostics, and Reference Results

From the repository root (PowerShell- and bash-compatible syntax):

```powershell
go run ./06-performance/experiments
go test -v ./06-performance/experiments
go test -run '^$' -bench . -benchmem -count 3 ./06-performance/experiments
```

Representative measurements verified on Windows (`go1.27.5 windows/amd64`, AMD Ryzen 9 5900HX, inputs $n=256$ / 64 parts / $256 \times 256$ matrix):

| Benchmark | Measured Time | Memory / op | Allocs / op |
|---|---|---|---|
| `DuplicateDetection/quadratic` | ~10.4 µs/op | `0 B/op` | `0 allocs/op` |
| `DuplicateDetection/map` | ~5.8 µs/op | `9,512 B/op` | `3 allocs/op` |
| `StringBuild/concat` | ~2,546 ns/op | `4,528 B/op` | `63 allocs/op` |
| `StringBuild/join` | ~526 ns/op | `128 B/op` | `1 allocs/op` |
| `StringBuild/builder` | ~276 ns/op | `128 B/op` | `1 allocs/op` |
| `CacheTraversal/rows` | ~35.4 µs/op | `0 B/op` | `0 allocs/op` |
| `CacheTraversal/columns` | ~91.4 µs/op | `0 B/op` | `0 allocs/op` |

*(Absolute numbers vary by hardware and system load; allocation ratios and cache-locality ratios are the key takeaways).*

### `pprof`, Escape Analysis, GC, and Execution Trace Commands

```powershell
# Separate CPU and Heap profiles
go test -run '^$' -bench BenchmarkDuplicateDetection -cpuprofile cpu.prof ./06-performance/experiments
go tool pprof -top cpu.prof

go test -run '^$' -bench BenchmarkStringBuild -memprofile mem.prof ./06-performance/experiments
go tool pprof -alloc_space -top mem.prof

# Compiler escape decisions
go test -gcflags=-m ./06-performance/experiments

# Runtime and GC trace in PowerShell
$env:GODEBUG = "gctrace=1"
go test -run '^$' -bench BenchmarkStringBuild -benchtime 1s ./06-performance/experiments
Remove-Item Env:GODEBUG

go test -run '^$' -bench BenchmarkCacheTraversal -trace trace.out ./06-performance/experiments
go tool trace trace.out
```

## 8. Related Topics and Bibliographic References

- **Prerequisite:** [Testing and Quality Workflow](../../05-testing-quality/quality-workflow/README.en.md) and [Arrays, Slices, and Maps](../../02-data-structures-memory/collections/README.en.md).
- **Reference books ([catalog](../../references/books.en.md)):**
  - **Book 04 — *Efficient Go***: Ch. 03 (*CPU caching*), Ch. 04 (*Go memory allocator & GC*), Ch. 06 (*Practical complexity analysis*), Ch. 07 (*Benchmarking*), Ch. 08 (*Profiling with `pprof`*), and Ch. 09–10 (*String & allocation optimization*).
  - **Book 06 — *100 Go Mistakes***: Ch. 04 (*Efficient string concatenation*), Ch. 10 (*Compiler optimizations in benchmarks*), and Ch. 11 (*CPU caches, Stack vs heap, Escape analysis, Diagnostics*).
