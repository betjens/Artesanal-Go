# CPU Memory Layout: AoS vs SoA and False Sharing (`memory-layout-alignment`)

> 🌐 **Language / Idioma:** [Español](README.md) | **English**

## 1. Definition and Why It Exists

Modern CPUs neither read nor invalidate individual bytes from RAM: they transfer contiguous blocks called **cache lines**, whose standard size on common x86-64 and ARM64 architectures is **64 bytes**. Ignoring this physical unit produces two bottlenecks invisible at the Big-O complexity level:
1. **Cache bandwidth waste (*AoS vs SoA*):** loading 128 bytes into cache just to read a single 8-byte `int64` field.
2. **Cross-core invalidation (*False Sharing*):** two goroutines on different cores modify independent atomic variables that happen to share the same 64-byte cache line, forcing the cache-coherency protocol (MESI/MOESI) to bounce the line back and forth between cores continuously.

## 2. Mental Model and How It Works

In [main.go](main.go) and [main_test.go](main_test.go):
1. **Array of Structs (`[]OrderAoS`) vs Struct of Arrays (`OrdersSoA`):**
   - `OrderAoS` occupies `128 bytes` (`AmountCents int64` + `ColdNotes [120]byte`). When running `SumAoS` across 4,096 orders, each 64-byte cache line contains at most **1** useful amount; 93% of the bytes loaded into L1/L2 are cold notes untouched by the operation.
   - `OrdersSoA` stores `Amounts []int64` in a contiguous slice separate from `ColdNotes`: every 64-byte cache line delivers **8 consecutive useful amounts** to the hardware prefetcher.
2. **False Sharing (`SharedLineCounters` vs `PaddedCounters`):**
   - In `SharedLineCounters{a, b atomic.Uint64}`, `a` (bytes `0..7`) and `b` (bytes `8..15`) reside on the same 64-byte cache line. Even though Goroutine 1 only touches `a` and Goroutine 2 only touches `b`, every `Add(1)` invalidates the entire line in the other core's L1 cache.
   - In `PaddedCounters`, inserting `pad [56]byte` (`8 + 56 = 64 bytes`) pushes `b` onto a separate cache line, eliminating all hardware contention between the two cores.

## 3. Real-World Use Cases

- **In-memory columnar layout (*Struct of Arrays*, SoA):** real-time OLAP rollups, financial tick aggregators, and telemetry downsamplers sweeping millions of contiguous `int64` amounts (8 values per 64 B cache line) without polluting L1/L2 caches with cold metadata fields.
- **Entity-cohesive transactional layout (*Array of Structs*, AoS):** CRUD domain caches and repositories where the dominant access pattern fetches or updates an entire `Order` or `User` record by primary ID.
- **64-byte cache-line padding against *False Sharing*:** per-worker sharded atomic metrics counters, producer/consumer `head`/`tail` cursors in concurrent ring buffers, and multi-core rate limiters avoiding constant MESI cache-line bouncing.

## 4. Architectural Thinking and Trade-offs

- **Readability and cohesion of AoS vs scan speed of SoA:** in 95% of transactional domain code (CRUD where you fetch or update an entire `Order` entity by ID), **AoS (`[]Order`) is vastly superior** in cohesion, maintainability, and per-entity locality. Use **SoA** only in analytical subsystems or *hot loops* that repeatedly sweep 1 or 2 columns across thousands of rows.
- **Cost of padding:** adding `[56]byte` deliberately wastes memory. It only makes sense on a handful of heavily parallel-written concurrent structures, never on ordinary business entities.

## 5. Bad vs Good

```go
// BAD: placing hot atomic counters from different workers adjacent in a slice or struct.
type HotWorkerStatsBad struct {
    worker0 atomic.Uint64 // Offset 0
    worker1 atomic.Uint64 // Offset 8 -> Same 64B cache line! Constant bouncing across CPUs.
}

// GOOD: separate high-frequency concurrent counters onto 64B lines (or accumulate on the local stack first).
type HotWorkerStatsPadded struct {
    worker0 atomic.Uint64
    _       [56]byte
    worker1 atomic.Uint64
}
```

### Common Mistakes
- Applying 64-byte padding without measuring first with `go test -bench` (or when you could do even better by accumulating into a local stack variable and adding once at the end, as in [scheduler-runtime](../../04-concurrency/scheduler-runtime/README.en.md)).
- Rewriting an entire readable domain model into SoA without proven columnar scan bottlenecks.

## 6. Measured Empirical Evidence

Environment: `go1.27.5 windows/amd64`, CPU `AMD Ryzen 9 5900HX` (4,096 orders in AoS/SoA; 20,000 atomic increments per goroutine in False Sharing):

| Experiment | Variant | Measured Time | Allocs / op | Speedup Factor |
|---|---|---|---|---|
| `DataLayoutAoSVsSoA` | `AoS-fat-struct` | `2,223 ns/op` | `0 allocs/op` | Baseline |
| `DataLayoutAoSVsSoA` | `SoA-contiguous-field` | **`1,013 ns/op`** | `0 allocs/op` | **2.19× faster** (same $O(n)$ complexity) |
| `FalseSharing` | `shared-cache-line` | `349,447 ns/op` | `4 allocs/op` | Penalized by cross-core cache invalidation |
| `FalseSharing` | `padded-cache-lines` | **`43,833 ns/op`** | `4 allocs/op` | **7.97× faster** by eliminating *false sharing* |

## 7. Execution and Tests

From the repository root:

```powershell
go run ./06-performance/memory-layout-alignment
go test -v -cover ./06-performance/memory-layout-alignment
go test -run '^$' -bench . -benchmem ./06-performance/memory-layout-alignment
```

Expected output of `go run`:

```text
aos=350 soa=350 padded-counts=2000
```

## 8. Related Topics and Bibliographic References

- **Related to:** [Struct Field Alignment (`03/reflection-unsafe-notes`)](../../03-types-functions-errors/reflection-unsafe-notes/README.en.md), [Scheduler and CPU-Bound Blocks (`04/scheduler-runtime`)](../../04-concurrency/scheduler-runtime/README.en.md), and [Performance Experiments](../experiments/README.en.md).
- **Reference books ([catalog](../../references/books.en.md)):**
  - **Book 06 — *100 Go Mistakes***: Ch. 11 (*#91 Not understanding CPU caches: AoS vs SoA, #92 Writing concurrent code that leads to false sharing*).
  - **Book 04 — *Efficient Go***: Ch. 03 (*CPU and memory wall, Cache hierarchy*) and Ch. 09 (*Concurrency-based optimization*).
