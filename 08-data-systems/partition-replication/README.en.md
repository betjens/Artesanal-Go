# Partitioning and Replication (`partition-replication`)

> 🌐 **Language / Idioma:** [Español](README.md) | **English**

## 1. Definition and Why It Exists

When data volume or traffic exceeds the capacity of a single node or locked structure, data systems combine two orthogonal mechanisms that are often conflated:
- **Partitioning (*Sharding*):** splits the keyspace into disjoint subsets to spread storage, memory, or write-contention load.
- **Replication:** maintains redundant copies of the **same** data to tolerate failures and serve additional reads.

## 2. Mental Model and How It Works

In [main.go](main.go):
- **Deterministic hash routing (`partitionFor`):** computes a 32-bit `FNV-1a` hash over the key and evaluates `hash % uint32(len(partitions))`, ensuring the same key always lands on the same partition with zero central lookup state.
- **Primary and replica copies per partition:** each `partition` holds two maps (`primary` and `replica`). `put(key, value)` updates both maps locally before returning, conceptually modeling an in-process synchronously replicated write.

## 3. Real-World Use Cases

- **Multi-core mutex contention reduction (*Lock Striping* / *Sharded Maps*):** splitting an in-memory concurrent cache or store into 16–64 independent shards, each guarded by its own `sync.RWMutex` (applied directly in [Cloud Native Key-Value Store](../../projects/cloud-native-kv/README.en.md)).
- **Directory-free deterministic routing (`FNV-1a`):** ingestion gateways and partitioned worker pools routing every event for a given `TenantID` or `AccountID` to the exact same shard to preserve per-entity ordering without querying a central coordinator.
- **Combining sharding (capacity) with replication (redundancy):** data topologies where horizontal partitions scale write/memory capacity while per-partition `primary`/`replica` copies provide read scaling and fault redundancy.

## 4. Architectural Thinking, Boundaries, and Trade-offs

- **Limitation of `hash mod N`:** works well when the partition count $N$ is fixed (such as in-memory shards inside a single process). However, if $N$ changes as network nodes join or leave, nearly every key changes partition, triggering a data-migration storm (which is why distributed clusters use *consistent hashing* or fixed logical partitions, studied in [consistent-hashing-rebalance](../consistent-hashing-rebalance/README.en.md)).
- **Explicit boundaries of the local simulation:**
  1. **No real fault tolerance:** if the Go process exits or the machine crashes, both `primary` and `replica` vanish together.
  2. **No network or *replication lag*:** in real TCP systems, writing synchronously to every replica sacrifices availability when any single replica goes down, whereas asynchronous replication introduces *stale reads*.
  3. **Hotspots (*workload skew*):** if 90% of requests target a single famous key (*celebrity key*), hash partitioning alone cannot stop that specific partition from saturating.

## 5. Bad vs Good

```go
// BAD: using a non-deterministic hash across runs or assuming 0 partitions is valid.
// Nor should anyone claim that two maps in the same RAM provide high availability against node crashes.

// GOOD: validate count >= 1 in the constructor and use a deterministic hash function (FNV-1a).
func newStore(count int) (*Store, error) {
    if count < 1 {
        return nil, errNoPartitions
    }
    // ...
}
```

### Common Mistakes
- Believing partitioning automatically improves crash availability (without replication, losing 1 out of $N$ partitions breaks $1/N$ of your keys).
- Changing `count` over persisted data without running an explicit rebalancing protocol.

## 6. When to Use / When to Avoid

- **Use it inside a single process:** to split a large `RWMutex`-protected `map` into $8, 16, \text{or } 64$ independent shards and drastically reduce cross-core CPU contention.
- **Avoid it:** when the dataset fits comfortably inside a single structure with no measurable contention, or for key-range queries (hashing destroys lexicographic key order, making *range scans* inefficient).

## 7. Execution and Tests

From the repository root:

```powershell
go run ./08-data-systems/partition-replication
go test -v -cover ./08-data-systems/partition-replication
```

Expected output:

```text
partition=2 primary=Ada replica=Ada
```

## 8. Related Topics and Bibliographic References

- **Related to:** [Transaction Simulation](../transaction-simulation/README.en.md), [Quorum](../../09-distributed-systems/quorum/README.en.md), and [Cloud Native Key-Value Store](../../projects/cloud-native-kv/README.en.md).
- **Reference books ([catalog](../../references/books.en.md)):**
  - **Book 05 — *Designing Data-Intensive Applications***: Ch. 06 (*Replication*: synchronous vs asynchronous) and Ch. 07 (*Sharding & Partitioning*: hash-based sharding, hotspots, `mod N` rebalancing problem).
  - **Book 07 — *Cloud Native Go***: Ch. 4 (*Sharding*) and Ch. 5 (*Building a Cloud Native Key-Value Store*).
