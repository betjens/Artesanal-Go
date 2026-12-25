# Asynchronous Replication, Replication Lag, and Version Vectors (`async-replication-conflicts`)

> 🌐 **Language / Idioma:** [Español](README.md) | **English**

## 1. Definition and Why It Exists

The introductory unit [partition-replication](../partition-replication/README.en.md) updated primary and replica synchronously inside the same call. In geographically distributed systems (**Book 05 — *DDIA*, Ch. 06**), synchronous replication across every follower would allow a single slow or unreachable replica to stall all writes. Most read replicas are therefore **asynchronous**, introducing two central architectural challenges:
1. **Replication Lag anomalies:** a user saves their profile on the leader and immediately reads from a lagging replica where their change does not exist yet.
2. **Concurrent write conflicts (*Multi-Leader / Leaderless*):** two nodes accept independent writes to the same key without knowing about each other's edit.

## 2. Mental Model and How It Works

In [main.go](main.go):
1. ***Read-Your-Writes* guarantee via LSN token (`AsyncPrimaryFollower`):**
   - Every write on the leader assigns a monotonic *Log Sequence Number* (`leaderLSN`) and appends the mutation to `pendingLog`.
   - If the client attaches the `minLSN` of its last write (e.g., in a cookie or session token), `ReadConsistent(key, minLSN)` checks `followerLSN >= minLSN`: if the replica has caught up, it serves from the replica; if it is still behind, it **transparently routes to the leader**.
2. **Exact concurrency detection with Version Vectors (`VersionVector`):**
   - Unlike physical *wall-clock timestamps*, a `VersionVector` maintains a logical counter per replica (`{"nodeA": 2, "nodeB": 1}`).
   - `CompareVersionVectors(a, b)`:
     - If every counter in `b` is `>=` the counter in `a` (and at least one is `>`), then `a` happened causally **before** `b` (`"before"`): `b` can safely overwrite `a` with no data loss.
     - If `a` has some counter greater than `b` **and** `b` has another counter greater than `a`, the edits were **concurrent** (`"concurrent"`): a genuine conflict (*siblings*) exists, which `MergeSiblings` resolves explicitly (shopping-cart-style or CRDT commutative union) instead of silently dropping data.

## 3. Real-World Use Cases

- **LSN-gated *Read-Your-Writes* consistency (`ReadConsistent`):** API gateways scaling read traffic across asynchronous PostgreSQL/MySQL replicas while transparently routing a user's post-edit `GET` to the primary whenever a replica's `followerLSN` trails the user's last-write `minLSN` token.
- **Causal concurrency detection via Version Vectors (`VersionVector`):** geo-distributed multi-leader stores and *offline-first* mobile apps distinguishing valid sequential overwrites (`"before"`) from genuinely concurrent edits (`"concurrent"`) without trusting skewed NTP wall clocks.
- **Commutative sibling merging over *Last Write Wins*:** e-commerce shopping carts, collaborative lists, and tag sets merging concurrent additions (`MergeSiblings`) deterministically rather than silently dropping items already acknowledged to users.

## 4. Architectural Thinking: The Danger of *Last Write Wins (LWW)*

Many distributed stores resolve conflicts by picking the highest physical `time.Now()` (*Last Write Wins*). As explained in *DDIA Ch. 06 and Ch. 09*, **LWW silently discards concurrent writes already acknowledged to clients** because NTP clocks across servers suffer from millisecond- or second-scale *clock skew*: a node whose clock trails by 50 ms loses every write against another node even when its writes happened later in real time. LWW is safe only when keys are immutable (e.g., a unique UUID per event).

## 5. Bad vs Good

```go
// BAD 1: routing a GET right after a POST to a random asynchronous replica
// without passing the required LSN/replication position (the user thinks their edit was lost!).

// BAD 2: resolving concurrent writes with `time.Now().UnixNano()` across different machines (LWW with silent data loss).

// GOOD: propagate causal LSNs for Read-Your-Writes and use Version Vectors / commutative domain rules for conflicts.
```

### Common Mistakes
- Ignoring the *Monotonic Reads* anomaly (if a user refreshes twice and hits an up-to-date replica first and a lagging replica second, they witness "time moving backward"; prevent this by pinning the user to the same replica by session hash or enforcing a non-decreasing `minLSN`).

## 6. When to Use / When to Avoid

- **Use single-leader + LSN-based *Read-Your-Writes*:** in 90% of web applications backed by read replicas.
- **Use multi-leader replication / Version Vectors:** only when accepting offline writes or multi-region local writes without cross-ocean round-trips is strictly required.

## 7. Execution and Tests

From the repository root:

```powershell
go run ./08-data-systems/async-replication-conflicts
go test -v -cover ./08-data-systems/async-replication-conflicts
```

Expected output:

```text
stale-found=false ryw=(Architect from leader) relation=concurrent merged=coffee+milk
```

## 8. Related Topics and Bibliographic References

- **Prerequisite:** [Partitioning and Replication](../partition-replication/README.en.md) and [MVCC Isolation](../mvcc-isolation-anomalies/README.en.md).
- **Next step:** [Consistent Hashing and Hotspots](../consistent-hashing-rebalance/README.en.md).
- **Reference books ([catalog](../../references/books.en.md)):**
  - **Book 05 — *Designing Data-Intensive Applications***: Ch. 06 (*Problems with Replication Lag: Read-your-writes, Multi-leader conflict resolution, Detecting concurrent writes & Version vectors*).
