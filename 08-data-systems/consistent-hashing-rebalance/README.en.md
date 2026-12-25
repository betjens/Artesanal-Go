# Consistent Hashing, Rebalancing, and Hotspot Mitigation (`consistent-hashing-rebalance`)

> 🌐 **Language / Idioma:** [Español](README.md) | **English**

## 1. Definition and Why It Exists

In [partition-replication](../partition-replication/README.en.md) we highlighted the Achilles' heel of `hash(key) % N`: if the cluster scales from $N=4$ to $N=5$ nodes, the integer remainder changes for **nearly 80% of all keys** ($\approx \frac{N-1}{N}$), unleashing a network storm during data migration. According to **Book 05 (*Designing Data-Intensive Applications*, Ch. 07)**, **Consistent Hashing with virtual nodes (*vnodes*)** reduces moved keys to the theoretical minimum ($\approx \frac{1}{N_{\text{new}}}$), while **key splitting / salting** relieves extreme *hotspots*.

## 2. Mental Model and How It Works

In [main.go](main.go):
1. **Consistent Hash Ring with `vnodes` (`ConsistentHashRing`):**
   - The `FNV-1a` output space (`0 .. 2^32 - 1`) is modeled as a sorted circle.
   - Each physical node registers `vnodes` scattered positions around the ring (`hash("node-a#0") .. hash("node-a#127")`), preventing any node from drawing an unlucky oversized arc.
   - `NodeFor(key)` binary-searches (`sort.Search`) for the first ring point `>= hash(key)` (wrapping around to index `0` past the end). Inserting a 5th node reclaims only small slices evenly across the 4 existing nodes (~20% of keys).
2. ***Hotspot* / *Celebrity Key* Mitigation (`HotKeySplitter`):**
   - Neither `mod N` nor *Consistent Hashing* alone stops **a single viral key** (`"viral-post-99"` receiving 100,000 writes/sec) from landing on a single partition.
   - Appending a bounded deterministic suffix (`#0` through `#3`) spreads writes across 4 distinct partitions, trading off a fan-out read that sums all 4 subkeys (`ReadTotal`).

## 3. Real-World Use Cases

- **Elastic scaling of distributed caches and stateful routers (`ConsistentHashRing`):** distributed in-memory cache pools (Memcached/`groupcache` style), key-value clusters, and WebSocket session routers adding or draining nodes while migrating only $\approx 1/N$ of keys instead of triggering an `80%` `mod N` cache-miss stampede.
- **Uniform ring balance via virtual nodes (`vnodes`):** smoothing arc-size variance across physical hosts and spreading a failed node's traffic evenly across all surviving peers rather than overwhelming a single neighbor.
- ***Hotspot* / *Celebrity Key* splitting (`HotKeySplitter`):** deterministic key salting (`#0..#3`) for viral post counters, live-event voting, or *flash-sale* inventory SKUs whose concentrated write rate would otherwise saturate a single partition.

## 4. Architectural Thinking and Trade-offs

- **Modern database alternative (*Fixed number of logical partitions*):** many systems (such as Redis Cluster or Elasticsearch) pre-create a fixed high number of logical partitions upfront ($P = 1024 \text{ or } 16384$, far larger than the node count) via `hash(key) % P`, and when a new node joins they simply reassign **whole partitions** to that node in a metadata table. A *vnode* ring shines especially when you want algorithmic routing with minimal metadata.
- ***Key Splitting* trade-off:** multiplies read cost by $k$ and requires identifying which keys are hot so you do not pay that overhead on the 99.9% of normal cold keys.

## 5. Bad vs Good

```go
// BAD 1: computing `hash(key) % len(currentNodes)` directly against the live list of cache servers:
// when 1 out of 10 servers goes down, 90% of the cache suffers simultaneous cache misses and takes down the primary DB!

// BAD 2: a Consistent Hashing ring with only 1 point per physical node (no vnodes):
// yields a heavily skewed ring distribution, and losing 1 node dumps 100% of its load onto a single neighbor.

// GOOD: ring with >= 64–128 vnodes per physical node (or a fixed logical partition table).
```

### Common Mistakes
- Using a non-deterministic tie-breaker when two hash points collide on the ring.
- Applying *key splitting* to every key in the system without *skew* detection, unnecessarily inflating simple reads.

## 6. When to Use / When to Avoid

- **Use *Consistent Hashing*:** when distributing keys dynamically across nodes joining or leaving the cluster.
- **Avoid pure hash partitioning** when your dominant access pattern is range queries (`WHERE key BETWEEN 'a' AND 'd'`), where range partitioning or a composite `(partition_key, sort_key)` is preferable.

## 7. Execution and Tests

From the repository root:

```powershell
go run ./08-data-systems/consistent-hashing-rebalance
go test -v -cover ./08-data-systems/consistent-hashing-rebalance
```

Representative output:

```text
moved(4->5 of 1000): modN=796 ring=199
```

*(Notice the exact empirical difference: `79.6%` of keys moved with `mod N` versus `19.9%` with the consistent ring).*

## 8. Related Topics and Bibliographic References

- **Prerequisite:** [Partitioning and Replication](../partition-replication/README.en.md).
- **Next step:** [Stream Windows, CDC, and Data Governance](../stream-windows-cdc/README.en.md).
- **Reference books ([catalog](../../references/books.en.md)):**
  - **Book 05 — *Designing Data-Intensive Applications***: Ch. 07 (*Partitioning by Hash of Key, Consistent Hashing, Skewed Workloads and Relieving Hot Spots, Rebalancing Strategies*).
