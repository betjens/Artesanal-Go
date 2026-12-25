# OLTP vs Columnar OLAP Systems and Latency Percentiles (`oltp-vs-olap-columnar`)

> 🌐 **Language / Idioma:** [Español](README.md) | **English**

## 1. Definition and Why It Exists

According to **Book 05 (*Designing Data-Intensive Applications*, Ch. 01, 02, and 04)**, running massive analytical queries against the same physical structure serving live user transactions degrades both worlds:
- **OLTP (*Online Transaction Processing*):** reads or modifies a handful of complete records identified by primary key under strict low-latency requirements ($p_{99}$ in milliseconds).
- **OLAP (*Online Analytical Processing*):** scans hundreds of thousands or millions of records while aggregating only **2 or 3 columns** out of a table that might have 100 columns.
- **Response-time metrics (`p50`, `p95`, `p99` vs Mean):** the arithmetic mean does not reflect any real user's experience and hides *tail latency outliers*.

## 2. Mental Model and How It Works

In [main.go](main.go):
1. **Row orientation (`OLTPStore`):** stores each complete `SaleRecord` contiguously and keeps a `byID` index for instant `GetByID` lookups. When an analytical query sums `AmountCents` grouped by `Region`, it must pull every other column (`ID`, `ProductCode`, etc.) into CPU cache.
2. **Columnar orientation with dictionary encoding (`ColumnarOLAP`):**
   - Physically separates `regionCodes []uint16` and `amounts []int64` (applying the *Struct of Arrays* layout measured in [06/memory-layout-alignment](../../06-performance/memory-layout-alignment/README.en.md)).
   - Compresses repeated strings (`"EU"`, `"LATAM"`) via an integer dictionary `map[string]uint16`, so the inner loop compares contiguous 2-byte integers in L1 cache instead of comparing strings.
3. ***Nearest-rank* percentiles (`SummarizeLatencies`):** on a sample of 99 requests at `10ms` and 1 stalled request at `1000ms`, the median ($p_{50} = 10\text{ms}$) describes the typical user and the upper percentile exposes the tail outlier, whereas the mean (`~19.9ms`) fabricates a misleading number.

## 3. Real-World Use Cases

- **Row-oriented storage for live transactions (`OLTPStore`):** checkout APIs, shopping carts, and account ledgers (*System of Record*) fetching or mutating a complete entity by primary `ID` within single-digit milliseconds.
- **Dictionary-encoded columnar analytics (`ColumnarOLAP`):** revenue dashboards, regional billing rollups, and observability warehouses (ClickHouse, Parquet, DuckDB style) aggregating millions of rows by scanning only 2–3 contiguous integer-coded columns in CPU cache.
- **Percentile-driven SLO governance ($p_{50}, p_{95}, p_{99}$) over averages:** API gateway and database latency alerting that catches tail-latency spikes hitting high-volume enterprise customers—outliers that arithmetic means completely hide.

## 4. Architectural Thinking and Trade-offs

- **Why not use columnar storage for OLTP:** inserting or updating a row in the middle of a compressed columnar table forces rewriting **all** column files in lockstep; consequently, columnar engines batch inserts or buffer them in in-memory LSM layers before writing immutable columnar blocks.
- **Tail Latency Amplification:** if an end-user request makes 5 parallel calls to internal microservices and each service has $p_{99} = 1\text{s}$, the probability that the user experiences at least one slow call climbs to $1 - 0.99^5 \approx 4.9\%$!

## 5. Bad vs Good

```go
// BAD 1: averaging percentiles across separate windows `(p99_minute1 + p99_minute2) / 2`
// (mathematically invalid: completely distorts the true underlying distribution!).

// BAD 2: firing heavy unindexed `SELECT SUM(...)` queries against the primary OLTP table during peak hours.

// GOOD: compute percentiles over raw samples (or HDR histograms / cumulative buckets) and isolate OLAP workloads.
```

### Common Mistakes
- Defining availability alerts around "average latency < 100 ms", leaving your most valuable customers invisible (since they typically hold the largest accounts and suffer the $p_{99}$).

## 6. When to Use / When to Avoid

- **Use row-oriented OLTP:** for user-facing CRUD APIs, carts, payments, and sessions.
- **Use columnar OLAP:** for aggregate reporting, business dashboards, historical telemetry, and *data warehouses*.

## 7. Execution and Tests

From the repository root:

```powershell
go run ./07-data-models-storage/oltp-vs-olap-columnar
go test -v -cover ./07-data-models-storage/oltp-vs-olap-columnar
```

Expected output:

```text
eu-oltp=4000 eu-olap=4000 p50=10ms mean=19.9ms p99=10ms
```

## 8. Related Topics and Bibliographic References

- **Related to:** [CPU Cache AoS vs SoA (`06/memory-layout-alignment`)](../../06-performance/memory-layout-alignment/README.en.md) and [Batch and Stream Processing](../../08-data-systems/batch-stream/README.en.md).
- **Reference books ([catalog](../../references/books.en.md)):**
  - **Book 05 — *Designing Data-Intensive Applications***: Ch. 01 (*OLTP vs OLAP, Systems of record vs derived data*), Ch. 02 (*Describing performance: average, median & percentiles*), and Ch. 04 (*Column-oriented storage & column compression*).
