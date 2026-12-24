# 09 — Distributed Systems (`09-distributed-systems`)

> 🌐 **Language / Idioma:** [Español](README.md) | **English**

## Pedagogical Goal

Master coordination, logical time, consensus, and routing mechanisms in distributed systems with Go: service discovery, strict-majority quorums, Lamport clocks and **fencing tokens** against process/GC pauses, the **Raft** consensus protocol state machine verified over a deterministic fake network with partitions, and client-side load balancing with leadership- and in-flight-aware *pickers*.

## Concepts and Recommended Order

| Order | Concept | Level | Status |
|---|---|---|---|
| 1 | [Service Discovery and Round-Robin (`service-discovery`)](service-discovery/README.en.md) | Fundamentals | Implemented and tested |
| 2 | [Quorum (`quorum`)](quorum/README.en.md) | Fundamentals | Implemented and tested |
| 3 | [Logical Clocks, Pauses, and Fencing Tokens (`logical-clocks-leases`)](logical-clocks-leases/README.en.md) | Deep Dive | Implemented and tested |
| 4 | [Raft Consensus over Deterministic Fake Network (`raft-consensus-sim`)](raft-consensus-sim/README.en.md) | Advanced | Implemented and tested |
| 5 | [Client-Side Load Balancing and Pickers (`client-load-balancer`)](client-load-balancer/README.en.md) | Deep Dive / Advanced | Implemented and tested |

## Prerequisites

- [04 — Concurrency](../04-concurrency/README.en.md) and [08 — Data Systems](../08-data-systems/README.en.md).

## Use Cases

- Protecting shared storage from corruption caused by paused writers (*zombie leaders*) via monotonic *fencing tokens*.
- Understanding and verifying leader-election and majority-replication invariants under real network partitions.
- Smart routing in RPC/HTTP clients that direct mutations to the leader and balance reads across the least-loaded healthy followers.

## Architectural Thinking

Distributing a system introduces **partial failures, unbounded network delays, and unpredictable process pauses**:
1. Never rely on physical `time.Now()` across separate machines to determine causality or lock safety; use logical clocks/monotonic terms and *fencing tokens* validated by the target storage service.
2. Decouple the protocol state machine (e.g., `RaftNode`) from the network transport so you can test partitions, dropped packets, and re-elections 100% deterministically in microseconds without `time.Sleep`.

## Execution and Tests

From the repository root:

```powershell
go test -v -cover ./09-distributed-systems/...
```

## External Dependencies and Fakes

- **External dependencies:** None (100% standard library).
- **Included fakes:** `Registry` (in-memory discovery), `FakeCluster` (simulated network transport supporting bidirectional link cuts via `Isolate` and recovery via `HealAll` for Raft), and `ClientBalancer` (local topology).

## Related Sections and References

- Related to: [07 — Segmented Commit Log](../07-data-models-storage/segmented-commit-log/README.en.md), [08 — Asynchronous Replication](../08-data-systems/async-replication-conflicts/README.en.md), [10 — Networking and Communication](../10-networking-communication/README.en.md), and [13 — Resilience](../13-resilience-scalability/README.en.md).
- **Bibliography:** [Book 03 — *Distributed Services with Go*](../references/books.en.md) (Ch. 01, 07, 08, and 09); [Book 05 — *Designing Data-Intensive Applications*](../references/books.en.md) (Ch. 08, 09, and 10).
