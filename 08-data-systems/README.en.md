# 08 — Data Systems (`08-data-systems`)

> 🌐 **Language / Idioma:** [Español](README.md) | **English**

## Pedagogical Goal

Model and verify in standard Go the foundational principles of data-intensive systems: transactional atomicity, **MVCC isolation (*Snapshot Isolation* vs *Serializable Snapshot Isolation*)** against *lost updates* and *write skew*, asynchronous replication with *replication lag* and **version vectors**, partitioning with **Consistent Hashing** and *hotspot* mitigation, and **Event-Time stream processing, CDC, end-to-end idempotency, and data governance/privacy**.

## Concepts and Recommended Order

| Order | Concept | Level | Status |
|---|---|---|---|
| 1 | [Transaction Simulation (`transaction-simulation`)](transaction-simulation/README.en.md) | Fundamentals | Implemented and tested |
| 2 | [MVCC Isolation, Lost Updates, and Write Skew (`mvcc-isolation-anomalies`)](mvcc-isolation-anomalies/README.en.md) | Advanced | Implemented and tested |
| 3 | [Partitioning and Replication (`partition-replication`)](partition-replication/README.en.md) | Fundamentals | Implemented and tested |
| 4 | [Asynchronous Replication, Lag, and Version Vectors (`async-replication-conflicts`)](async-replication-conflicts/README.en.md) | Advanced | Implemented and tested |
| 5 | [Consistent Hashing, Rebalancing, and Hotspots (`consistent-hashing-rebalance`)](consistent-hashing-rebalance/README.en.md) | Deep Dive / Advanced | Implemented and tested |
| 6 | [Batch and Stream Processing (`batch-stream`)](batch-stream/README.en.md) | Fundamentals | Implemented and tested |
| 7 | [Stream Windows (Event Time), CDC, and Governance (`stream-windows-cdc`)](stream-windows-cdc/README.en.md) | Advanced | Implemented and tested |

## Prerequisites

- [04 — Concurrency](../04-concurrency/README.en.md) and [07 — Data Models and Storage](../07-data-models-storage/README.en.md).

## Real-World Use Cases

- **Transactional atomicity and MVCC isolation (`transaction-simulation`, `mvcc-isolation-anomalies`):** atomic `sql.Tx` workflows guarded by `defer tx.Rollback()`, non-blocking MVCC snapshot reads, *lost update* rejection, and cross-row *write skew* prevention under `SERIALIZABLE` (SSI) with client retry loops.
- **Sharding, elastic rebalancing, and hotspot mitigation (`partition-replication`, `consistent-hashing-rebalance`):** lock-striped in-memory stores (as in [Cloud Native Key-Value Store](../projects/cloud-native-kv/README.en.md)), elastic cache cluster scaling migrating only $\approx 1/N$ keys via *vnode* Consistent Hashing, and *key splitting* for viral celebrity keys.
- **Asynchronous replication and causal conflict resolution (`async-replication-conflicts`):** LSN-token *Read-Your-Writes* routing across lagging read replicas and commutative sibling merging backed by *Version Vectors* instead of data-dropping *Last Write Wins*.
- **Derived dataflows, *Event-Time* windows, CDC, and governance (`batch-stream`, `stream-windows-cdc`):** deterministic batch/stream state convergence, dual-write-free CDC projections with *watermarks*, `EventID` idempotency, and consent/right-to-erasure propagation across derived views.

## Architectural Thinking

Deterministic Go simulations let us reproduce in milliseconds anomalies that in production surface only under rare race conditions (*write skew*, *replication lag*, out-of-order events). At the same time, we uphold a strict intellectual boundary: **no single-process simulation replaces physical on-disk durability guarantees or real partial network failures**, whose consensus and coordination protocols are covered in [09 — Distributed Systems](../09-distributed-systems/README.en.md).

## Execution and Tests

From the repository root:

```powershell
go test -v -cover ./08-data-systems/...
```

## External Dependencies and Fakes

- **External dependencies:** None (100% standard library, deterministic clocks and replication queues with zero `time.Sleep`).

## Related Sections and References

- Applied in: [Cloud Native Key-Value Store](../projects/cloud-native-kv/README.en.md), [09 — Distributed Systems](../09-distributed-systems/README.en.md), and [13 — Resilience (`Idempotency-Key`)](../13-resilience-scalability/resilient-api/README.en.md).
- **Bibliography:** [Book 05 — *Designing Data-Intensive Applications*](../references/books.en.md) (Ch. 06, 07, 08, 11, 12, 13, and 14); [Book 07 — *Cloud Native Go*](../references/books.en.md) (Ch. 4 and 5); [Book 08 — *Let's Go*](../references/books.en.md) (Ch. 3).
