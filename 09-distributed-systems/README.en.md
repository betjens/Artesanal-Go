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

## Real-World Use Cases

- **Dynamic service discovery and round-robin (`service-discovery`):** live endpoint catalogs enabling internal clients in autoscaled or rolling-deployment environments to route traffic without hardcoded IPs, evict failed nodes safely, and test failover against deterministic in-memory fakes.
- **Strict-majority quorums (`quorum`):** intersection checks ($\lfloor n/2 \rfloor + 1$) powering leader elections, odd-sized cluster commits (3 or 5 nodes), and $R + W > N$ reads/writes in leaderless stores to prevent *split-brain* decisions.
- **Logical clocks and *fencing tokens* (`logical-clocks-leases`):** cross-node causal event ordering under NTP clock skew via Lamport timestamps, paired with monotonic *fencing tokens* that shield shared storage (billing runs, primary partitions) from GC-paused *zombie writers*.
- **Deterministic Raft consensus (`raft-consensus-sim`):** fault-tolerant replication for critical metadata and configuration stores (`RPO = 0`), verifying term elections, voter log-completeness (§5.4.1), and orphaned-suffix truncation across network partitions without `time.Sleep`.
- **Role- and load-aware client-side load balancing (`client-load-balancer`):** smart routing inside internal RPC/HTTP client SDKs that send mutations exclusively to the healthy Raft leader while spreading reads across healthy followers with the lowest *Least-In-Flight* load.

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
