# "Three Rs" Optimization: Streaming, Reuse, and `sync.Pool` (`three-rs-optimization`)

> 🌐 **Language / Idioma:** [Español](README.md) | **English**

## 1. Definition and Why It Exists

In data-intensive Go services, pressure on the memory allocator and Garbage Collector often dominates both latency and RAM consumption. **Book 04 (*Efficient Go*, Ch. 09 and 10)** systematizes resource optimization around the **Three Rs** method:
1. **Reduce (Reduce work and allocations):** process via *streaming* over `[]byte`, avoiding loading entire files into memory and avoiding unnecessary `[]byte -> string` conversions.
2. **Reuse (Reuse local memory):** pass or retain a working scratch buffer (`scratchBuf[:0]`) across iterations of the same stream.
3. **Recycle (Recycle across concurrent requests with `sync.Pool`):** amortize short-lived temporary objects when they cannot belong to a single local loop.

## 2. Mental Model and How It Works

In [main.go](main.go) and [main_test.go](main_test.go):
- **Baseline (`SummarizeLogsNaive`):** calls `io.ReadAll`, converts the entire batch to `string`, allocates a slice with `strings.Split`, and allocates a fresh slice per line with `strings.Fields`. On a 200-line batch it performs **211 heap allocations (`33,280 B/op`)**.
- **Reduce + Reuse (`SummarizeLogsStreaming`):** reads incrementally with `bufio.Scanner` backed by a preallocated `scratchBuf` and inspects `scanner.Bytes()` directly (parsing HTTP status codes and byte counts in ASCII without converting to `string`). It performs **`0 allocs/op` (`0 B/op`)** with identical functional equivalence verified by tests.
- **Recycle (`SummaryFormatter` with `sync.Pool`):** acquires a temporary `*bytes.Buffer` via `pool.Get()`, mandatorily clears it with `buf.Reset()`, writes using `strconv.AppendInt` over a stack-local `[20]byte` array, copies out the decoupled final result, and returns the buffer to the pool **only if `buf.Cap() <= 16 KiB`**.

## Real-World Use Cases

- **Reduce (*streaming* over `[]byte` without `io.ReadAll` or `string` conversions):** log-shipping agents, NDJSON/CSV ETL pipelines, and multipart upload processors handling multi-gigabyte streams in constant RAM with `0 allocs/op` per record.
- **Reuse (per-worker `scratchBuf[:0]` scratch buffers):** long-lived Kafka partition consumers, TCP frame readers, and WAL scanners reusing a single preallocated working buffer across millions of consecutive messages.
- **Recycle (cap-bounded `sync.Pool` with mandatory `Reset()`):** high-concurrency HTTP JSON response encoders, `gzip` compression middlewares, and HTML/template renderers pooling short-lived `*bytes.Buffer` instances while evicting outlier `> 16 KiB` buffers to prevent heap-pinning leaks.
- **Differential heap profiling (`pprof -diff_base`):** quantitative before-vs-after engineering verification proving exact `-alloc_space` reductions prior to merging low-level optimizations into production hot paths.

## 3. Critical `sync.Pool` Rules

> **Fundamental warning:** `sync.Pool` **is NOT a persistent cache, NOT a connection pool, and offers NO guarantee of reuse**.

1. **The Garbage Collector clears `sync.Pool` automatically:** items stored in a `sync.Pool` may be evicted by the runtime during any GC cycle without prior notice (demonstrated in `TestSummaryFormatterSurvivesGarbageCollection` by forcing `runtime.GC()`). Never store unique state or resources requiring deterministic teardown (sockets, files, transactions) in a `sync.Pool`.
2. **Always reset before use (`buf.Reset()`):** never assume an object returned by `Get()` is zeroed, and never read from the buffer after calling `Put(buf)` (*use-after-put data race*).
3. **Discard oversized buffers (`buf.Cap() <= maxPooledBufferCap`):** if an outlier 50 MiB request grows a `bytes.Buffer` and you return it to the pool unchecked, those 50 MiB remain pinned in RAM across subsequent small requests (*pool pinning leak*).

## 4. Before-vs-After Profile Comparison Workflow (`pprof -base`)

Before and after applying the *Three Rs*, capture separate profiles and compare them with `-diff_base` (or `-base`):

```powershell
# 1. Capture allocation profile of the Baseline
go test -run '^$' -bench 'BenchmarkLogSummarization/baseline-naive' -memprofile base_mem.prof ./06-performance/three-rs-optimization

# 2. Capture allocation profile of the optimized version
go test -run '^$' -bench 'BenchmarkLogSummarization/optimized-streaming-reuse' -memprofile opt_mem.prof ./06-performance/three-rs-optimization

# 3. Compare the allocated-memory delta between both profiles
go tool pprof -alloc_space -diff_base base_mem.prof -top opt_mem.prof
```

## 5. Measured Empirical Evidence

Environment: `go1.27.5 windows/amd64`, CPU `AMD Ryzen 9 5900HX` (200-line access-log batch):

| Experiment | Variant | Measured Time | Memory / op | Allocs / op | Observed Gain |
|---|---|---|---|---|---|
| `LogSummarization` | `baseline-naive` | `19,542 ns/op` | `33,280 B/op` | `211 allocs/op` | Baseline |
| `LogSummarization` | `optimized-streaming-reuse` | `7,897 ns/op` | **`0 B/op`** | **`0 allocs/op`** | **2.47× faster and -100% allocs** |
| `SummaryFormatterPool` | `fresh-fmt-sprintf` | `136.2 ns/op` | `72 B/op` | `4 allocs/op` | Formatting baseline |
| `SummaryFormatterPool` | `pooled-buffer-recycle` | `92.7 ns/op` | `48 B/op` | `1 allocs/op` | **1.47× faster** (only allocates the returned slice) |

*(Documented trade-off: `SummarizeLogsStreaming` requires ~55 lines of manual ASCII token scanning compared to ~25 lines using `strings.Fields`; that extra complexity is justified only on hot paths where a heap profile demonstrates real pressure).*

## 6. When to Use / When to Avoid

- **Use *Streaming + Reuse*:** when processing files, large HTTP bodies, or high-throughput telemetry streams.
- **Use `sync.Pool`:** only for high-frequency, homogeneous concurrent temporary buffers after confirming with `pprof -alloc_space` that those allocations dominate.
- **Avoid `sync.Pool`:** for objects with a deterministic lifecycle (SQL/TCP connections) or small structs that the compiler already stack-allocates.

## 7. Execution and Tests

From the repository root:

```powershell
go run ./06-performance/three-rs-optimization
go test -v -cover ./06-performance/three-rs-optimization
go test -run '^$' -bench . -benchmem ./06-performance/three-rs-optimization
```

Expected output of `go run`:

```text
summary={"requests":3,"errors":1,"bytes":592}
```

## 8. Related Topics and Bibliographic References

- **Prerequisite:** [Benchmark Methodology and Pitfalls](../benchmark-pitfalls/README.en.md).
- **Next step:** [CPU Memory Layout: AoS vs SoA and False Sharing](../memory-layout-alignment/README.en.md).
- **Reference books ([catalog](../../references/books.en.md)):**
  - **Book 04 — *Efficient Go***: Ch. 08 (*Profile comparison*), Ch. 09 (*Streaming, byte manipulation & scanner optimization*), and Ch. 10 (*Three Rs optimization method: Reduce, Reuse, Recycle, `sync.Pool`*).
  - **Book 06 — *100 Go Mistakes***: Ch. 11 (*#95–#97 Allocation reduction & `sync.Pool` caveats*).
