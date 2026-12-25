# 07 — Data Models and Storage (`07-data-models-storage`)

> 🌐 **Language / Idioma:** [Español](README.md) | **English**

## Pedagogical Goal

Understand and implement in pure Go the internal mechanisms of modern storage engines: consistent secondary indexing, segmented *commit logs* with binary offset indexes, hands-on comparison between **LSM-Tree** and **B-Tree** engines, **OLTP (row) vs OLAP (columnar)** storage with latency percentile computation ($p_{50}, p_{95}, p_{99}$), and compatible schema evolution (*backward* and *forward*).

## Concepts and Recommended Order

| Order | Concept | Level | Status |
|---|---|---|---|
| 1 | [Model and Secondary Index (`model-index`)](model-index/README.en.md) | Fundamentals | Implemented and tested |
| 2 | [Append-Only JSON Log (`append-log`)](append-log/README.en.md) | Fundamentals | Implemented and tested |
| 3 | [Segmented Commit Log with Binary Index (`segmented-commit-log`)](segmented-commit-log/README.en.md) | Deep Dive / Advanced | Implemented and tested |
| 4 | [LSM-Tree vs B-Tree Engines (`lsm-vs-btree`)](lsm-vs-btree/README.en.md) | Advanced | Implemented and tested |
| 5 | [OLTP vs Columnar OLAP and Percentiles (`oltp-vs-olap-columnar`)](oltp-vs-olap-columnar/README.en.md) | Deep Dive | Implemented and tested |
| 6 | [Encoding and Schema Evolution (`schema-evolution`)](schema-evolution/README.en.md) | Deep Dive | Implemented and tested |

## Prerequisites

- [02 — Data Structures and Memory](../02-data-structures-memory/README.en.md) and [06 — Performance](../06-performance/README.en.md).

## Real-World Use Cases

- **Consistent secondary indexing (`model-index`):** user directories and product catalogs resolving unique secondary lookups (`Email -> UserID`, `Slug -> ProductID`) in $O(1)$ while keeping index entries synchronized across renames and deletes.
- **Append-only journals and segmented WALs (`append-log`, `segmented-commit-log`):** rotated *Write-Ahead Logs* and event-broker partitions pairing length-prefixed `.store` files with fixed-width `.index` offset lookups ($O(1)$ per segment).
- **Storage engine selection (`lsm-vs-btree`):** *write-heavy* telemetry/event ingestion backed by LSM-Trees (MemTable, SSTables, tombstones, compaction) versus predictable OLTP point/range reads on B-Tree sorted pages.
- **OLTP vs columnar OLAP separation and percentile SLOs (`oltp-vs-olap-columnar`):** isolating row-oriented transactional stores from dictionary-encoded columnar analytical engines while governing latency via $p_{50} / p_{95} / p_{99}$ percentiles instead of averages.
- **Zero-downtime *rolling upgrades* (`schema-evolution`):** running `V1` and `V2` services side by side with full *backward* and *forward* schema compatibility, preserving unknown fields across *read-modify-write* cycles.

## Architectural Thinking

Every storage engine optimizes a specific access pattern at the expense of others:
1. **Indexes** and **columnar orientation** accelerate targeted reads but make point writes more expensive.
2. **LSM-Trees** and **commit logs** maximize sequential write throughput but require background compaction and segment/tombstone management.
3. Any evolution of stored data must preserve unknown fields across *read-modify-write* cycles so older nodes do not destroy attributes written by newer versions.

## Execution and Tests

From the repository root:

```powershell
go test -v -cover ./07-data-models-storage/...
```

## External Dependencies and Fakes

- **External dependencies:** None (uses memory and isolated temporary directories via `t.TempDir()` / `os.MkdirTemp`).
- **Documented boundaries:** Implementations teach single-process storage data structures and algorithms; each README specifies how it differs from `fsync`, `mmap`, CRCs, and distributed production engines.

## Related Sections and References

- Related to: [08 — Data Systems](../08-data-systems/README.en.md), [06 — AoS vs SoA Layout](../06-performance/memory-layout-alignment/README.en.md), and [10 — gRPC and Protobuf](../10-networking-communication/grpc-protobuf/README.en.md).
- **Bibliography:** [Book 03 — *Distributed Services with Go*](../references/books.en.md) (Ch. 02 and Ch. 03); [Book 05 — *Designing Data-Intensive Applications*](../references/books.en.md) (Ch. 01–05); [Book 07 — *Cloud Native Go*](../references/books.en.md) (Ch. 5).
