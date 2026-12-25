# Distributed Consensus and Raft State Machine over a Fake Network (`raft-consensus-sim`)

> 🌐 **Language / Idioma:** [Español](README.md) | **English**

## 1. Definition and Why It Exists

In [quorum](../quorum/README.en.md) we saw that a strict majority ($n/2 + 1$) guarantees intersection, yet by itself cannot stop two leaders from different epochs or carrying divergent logs from corrupting state. **Raft** (**Book 03 — *Distributed Services with Go*, Ch. 08** and **Book 05 — *DDIA*, Ch. 10**) decomposes replicated state-machine consensus into three understandable subproblems: **term-based leader election**, **ordered log replication**, and **strict *safety invariants***.

## 2. Implemented Raft States and Invariants

In [main.go](main.go), each `RaftNode` transitions among `RoleFollower`, `RoleCandidate`, and `RoleLeader` while enforcing the protocol's core invariants:
1. **Election Safety (at most 1 leader per term):** each node votes at most once per `CurrentTerm` (`VotedFor`) and requires a strict majority (`len(cluster)/2 + 1`).
2. **Term Monotonicity and Immediate *Step-Down*:** terms act as a logical clock ([logical-clocks-leases](../logical-clocks-leases/README.en.md)). As soon as a candidate or isolated leader observes a message carrying `remoteTerm > CurrentTerm`, it updates its term and **immediately steps down to `RoleFollower`**.
3. **Voter Log-Completeness Restriction (*Raft §5.4.1*):** in `HandleVoteRequest`, a voter **denies its vote** to any candidate whose last log entry is less up to date (`LastLogTerm < myLastTerm`, or equal term with a shorter log). Consequently, no lagging node can ever win leadership and overwrite entries already committed by a majority (verified in `TestRaftVoterRejectsCandidateWithOutdatedLog`).
4. **Log Matching and Truncation of Uncommitted Suffixes (*Raft §5.3*):** during a network partition, an old leader isolated in a minority may append local entries that never reach quorum. Once the network heals, `HandleAppendEntries` from the new leader backs up to the matching `PrevLogIndex` and cleanly overwrites the orphaned suffix without touching any committed entry.

## 3. Deterministic Simulation over `FakeCluster` (Zero `time.Sleep`)

Following the philosophy of deterministic distributed-systems testing:
- Protocol logic (`HandleVoteRequest`, `HandleAppendEntries`) is a **pure state machine** decoupled from TCP sockets and OS timers.
- `FakeCluster` acts as a network adapter/fake capable of cutting bidirectional links (`Isolate("n1")`) and restoring them (`HealAll()`) to reproduce network partitions and thwarted *split-brain* scenarios in under 1 millisecond.

## 4. Real-World Use Cases

- **Control-plane metadata and critical configuration stores (*Election Safety*):** electing at most one active coordinator per term in `etcd`-, Consul-, or Kubernetes-style control planes where concurrent leaders would corrupt cluster-wide state.
- **Zero-data-loss replicated state machines (*Raft §5.4.1 Log Completeness*):** financial ledgers, transactional queues, or distributed lock/lease managers (`RPO = 0`) where a restarted or lagging replica is barred from winning leadership and overwriting quorum-acknowledged commits.
- **Clean recovery after rack or availability-zone partitions (*Step-Down* & *Raft §5.3*):** when an isolated minority leader reconnects, it immediately steps down upon seeing a higher `CurrentTerm` and truncates its uncommitted local suffix to converge with the new leader's log.
- **Deterministic fault-injection testing in CI (`FakeCluster`):** verifying complex network split-and-heal interleavings (`Isolate` / `HealAll`) against pure protocol state machines in microseconds without flaky OS sockets or `time.Sleep`.

## 5. Architectural Thinking, Boundaries, and Trade-offs

- **Cost of strong consensus:** every linearizable write in Raft requires at least one network round-trip to a majority of nodes plus a durable disk write before replying to the client; it is therefore reserved for **critical metadata, coordination, and consistent replicated logs**, not high-volume ephemeral telemetry.
- **Boundaries of this educational implementation vs `hashicorp/raft` or `etcd/raft`:**
  - In production, `CurrentTerm`, `VotedFor`, and `Log` must be persisted with `fsync` (e.g., atop [segmented-commit-log](../../07-data-models-storage/segmented-commit-log/README.en.md)) **before** replying to any RPC.
  - A full production engine also adds randomized *election timeouts* (e.g., `150ms–300ms` to prevent split votes), *log compaction / snapshotting* (`InstallSnapshot`), linearizable reads via *ReadIndex*, and dynamic membership changes (*Joint Consensus*).

## 6. Bad vs Good

```go
// BAD 1: granting a vote to any candidate with `req.Term >= myTerm` without comparing whose log is more up to date!
// A freshly restarted or lagging node could win the election and wipe out writes already acknowledged to users.

// BAD 2: allowing a leader to reply "commit succeeded" to a client before receiving ACKs from a majority.

// GOOD: enforce `candidateUpToDate` in RequestVote and require a majority of current-term ACKs before advancing CommitIndex.
```

### Common Mistakes
- Configuring Raft clusters with an even node count (4 nodes requires 3 live nodes just like 3 nodes: zero extra crash tolerance).
- Testing consensus exclusively over real sockets and `time.Sleep(500 * time.Millisecond)`, making exact partition interleavings impossible to reproduce.

## 7. When to Use / When to Avoid

- **Use consensus (Raft / etcd):** for stateful leader election, critical configuration catalogs, and fault-tolerant replication with zero loss of acknowledged writes (`RPO = 0`).
- **Avoid rolling your own Raft in production:** use this state machine to build deep intuition for its invariants so you can operate and debug battle-tested implementations effectively.

## 8. Execution and Tests

From the repository root:

```powershell
go run ./09-distributed-systems/raft-consensus-sim
go test -v -cover ./09-distributed-systems/raft-consensus-sim
```

Expected output:

```text
leader-n1=true committed=true n3-log=[set k=v1]
```

## 9. Related Topics and Bibliographic References

- **Prerequisite:** [Quorum](../quorum/README.en.md), [Logical Clocks and Fencing Tokens](../logical-clocks-leases/README.en.md), and [Segmented Commit Log](../../07-data-models-storage/segmented-commit-log/README.en.md).
- **Next step:** [Client-Side Load Balancing with Pickers](../client-load-balancer/README.en.md).
- **Reference books ([catalog](../../references/books.en.md)):**
  - **Book 03 — *Distributed Services with Go***: Ch. 08 (*Distributed Coordination & Consensus: Raft fundamentals, leader election & log replication*).
  - **Book 05 — *Designing Data-Intensive Applications***: Ch. 09 and Ch. 10 (*Linearizability & Consensus algorithms, Epoch numbering and quorums*).
