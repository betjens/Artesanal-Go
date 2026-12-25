# Storage Engines: LSM-Tree vs B-Tree (`lsm-vs-btree`)

> 🌐 **Language / Idioma:** [Español](README.md) | **English**

## 1. Definition and Why It Exists

Virtually all modern transactional databases and key-value stores fall into two major engine families, as analyzed in **Book 05 (*Designing Data-Intensive Applications*, Ch. 04)**:
- **Log-structured engines (*LSM-Tree* — Pebble, RocksDB, Cassandra, LevelDB):** turn random writes into fast sequential writes to an in-memory *MemTable* plus immutable sorted files (*SSTables*) merged in the background (*compaction*).
- **Page-oriented engines (*B-Tree* — PostgreSQL, MySQL/InnoDB, SQLite, BoltDB):** divide storage into fixed-size sorted pages updated *in-place* and split (*page split*) when full.

## 2. Mental Model and How It Works

In [main.go](main.go):
1. **`LSMEngine` (MemTable + SSTables + Sparse Index + Tombstones + Compaction):**
   - `Put` inserts into `memTable` (paired in a production engine with a WAL such as [segmented-commit-log](../segmented-commit-log/README.en.md) so RAM contents survive crashes).
   - `Delete` **does not search or erase on disk**: it writes a **`tombstone: true`** marker that shadows older versions during reads.
   - `Flush` sorts `memTable` and builds an immutable `sstable` with a **sparse index** that jumps directly to the block near the target key.
   - `Get` checks `memTable` first and then scans `SSTables` **from newest to oldest** (reads cost more when many uncompacted tables accumulate or when a key is absent—accelerated in production with *Bloom filters*).
   - `Compact` merges multiple `SSTables`, discards overwritten versions, and permanently purges `tombstones`.
2. **`SortedPageIndex` (B-Tree-style sorted page model):**
   - Each key lives in **a single location** inside a sorted page.
   - When a page exceeds `maxPageItems`, it splits down the middle into two sorted pages (*split*), answering lexicographic interval queries `Range(start, end)` directly and predictably.

## Real-World Use Cases

- **Write-heavy ingestion with LSM-Trees (`MemTable` + `SSTables`):** time-series stores, IoT telemetry pipelines, chat/event timelines, and embedded state engines (Pebble, RocksDB, Scylla/Cassandra) turning random key mutations into fast sequential disk flushes.
- **Non-blocking logical deletes and compaction (*Tombstones* + `Compact`):** recording high-rate key deletions or TTL expirations via `tombstone: true` markers whose physical disk reclamation happens asynchronously during background SSTable merges.
- **Sparse indexes over immutable SSTables:** jumping directly to target key blocks inside multi-gigabyte sorted segment files while keeping only lightweight block-boundary keys in RAM.
- **Predictable OLTP point and range queries with B-Trees (`SortedPageIndex` + *page splits*):** relational databases and coordination stores (PostgreSQL, MySQL/InnoDB, `etcd`/bbolt) requiring single-leaf lookup latency, lexicographic `Range(start, end)` scans, and direct page/range transactional locking.

## 3. Architectural Comparison and Trade-offs (*DDIA Ch. 04*)

| Criterion | LSM-Tree (`LSMEngine`) | B-Tree (`SortedPageIndex`) |
|---|---|---|
| **Write throughput** | Higher (append-only sequential writes) | Lower (rewrites full pages + WAL) |
| **Point-read latency** | May check multiple SSTables (*read amplification*) | More predictable: each key exists on a single leaf |
| **Disk space** | More compact after compaction (no page fragmentation) | Internal fragmentation in partially filled pages |
| **Transactional key locking** | More complex (a key can appear across multiple segments) | Natural: tree ranges/pages are locked directly |
| **Operational risk** | I/O storms if compaction falls behind incoming writes | Tail-latency spikes during *page splits* |

## 4. Bad vs Good

```go
// BAD in an LSM-Tree: deleting a key by running `delete(memTable, key)`!
// If the key existed in an older on-disk SSTable, `Get(key)` would resurrect the stale value ("zombie data").
delete(engine.memTable, key) // Classic BUG!

// GOOD: write an explicit `tombstone: true` record that is dropped only when compacting across all prior levels.
engine.memTable[key] = lsmEntry{key: key, tombstone: true}
```

### Common Mistakes
- Scanning `SSTables` from oldest to newest in `Get(key)`, returning stale versions.
- Assuming this in-memory simulation includes an on-disk *Write-Ahead Log* or Bloom filters.

## 5. When to Use / When to Avoid

- **Choose LSM-Tree engines:** *write-heavy* workloads (time series, IoT events, high-volume log/metric ingestion).
- **Choose B-Tree engines:** general OLTP workloads with heavy point/range reads and strong transactional isolation over keys/intervals.

## 6. Execution and Tests

From the repository root:

```powershell
go run ./07-data-models-storage/lsm-vs-btree
go test -v -cover ./07-data-models-storage/lsm-vs-btree
```

Expected output:

```text
lsm-tables=2->1 k2=v2 range=3
```

## 7. Related Topics and Bibliographic References

- **Prerequisite:** [Model and Secondary Index](../model-index/README.en.md) and [Segmented Commit Log](../segmented-commit-log/README.en.md).
- **Next step:** [OLTP vs Columnar OLAP and Percentiles](../oltp-vs-olap-columnar/README.en.md).
- **Reference books ([catalog](../../references/books.en.md)):**
  - **Book 05 — *Designing Data-Intensive Applications***: Ch. 04 (*SSTables and LSM-Trees, B-Trees, Comparing B-Trees and LSM-Trees*).
