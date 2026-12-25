# Quorum (`quorum`)

> 🌐 **Language / Idioma:** [Español](README.md) | **English**

## 1. Definition and Why It Exists

In a distributed system, nodes can crash, pause, or become temporarily unreachable; waiting for 100% of members to respond would halt the system when a single node fails, whereas accepting a response from just 1 node would allow contradictory decisions (*split-brain*). A **strict-majority quorum** ($\lfloor n/2 \rfloor + 1$) mathematically guarantees that any two majority subsets of an $n$-member group **share at least one node in common**.

## 2. Mental Model and How It Works

In [main.go](main.go), `hasQuorum(acknowledgements, members int) bool` checks three simultaneous conditions:
1. The group has valid membership (`members > 0`).
2. Acknowledgements reach a strict majority (`acknowledgements >= members/2 + 1`).
3. Acknowledgements do not exceed group size (`acknowledgements <= members`), catching duplicate counts or desynchronized membership views.

| Cluster Size ($n$) | Required Quorum ($\lfloor n/2 \rfloor + 1$) | Tolerated Node Failures |
|---|---|---|
| `3` | `2` | `1` |
| `4` | `3` | `1` *(same fault tolerance as 3, while requiring 1 extra vote)* |
| `5` | `3` | `2` |

*(This is why consensus clusters such as Raft or etcd are typically deployed with an **odd** number of nodes: 3 or 5).*

## 3. Real-World Use Cases

- **Leader election and write commits in consensus engines:** strict-majority checks ($\lfloor n/2 \rfloor + 1$) inside control planes such as `etcd`, Consul, or Kafka KRaft controllers ensuring no term ever elects two leaders and every committed entry intersects future majorities.
- **Tunable quorum reads and writes ($R + W > N$):** leaderless distributed data stores (*Dynamo-style* systems such as Cassandra or Riak) where enforcing overlap between write and read replica sets guarantees seeing the latest acknowledged version despite individual node crashes.
- **Odd-sized cluster sizing and defensive membership validation:** production capacity planning across availability zones (deploying 3 or 5 replicas rather than 4) while rejecting out-of-bounds tallies (`acknowledgements > members`) caused by un-deduplicated retry votes.

## 4. Architectural Thinking, Boundaries, and Trade-offs

- **A majority check is NOT full consensus:** `hasQuorum` evaluates only the arithmetic inequality. A real consensus protocol also requires:
  1. **Monotonic terms or epochs** to invalidate stale leaders after a network partition.
  2. **Vote deduplication by node identity** (receiving 3 retry responses from the same node does not equal 3 distinct votes).
  3. **Agreed-upon membership** (if two halves disagree on $n$, two disjoint majorities can form).
  4. **Non-Byzantine (*crash-recovery*) failure model:** if malicious or corrupted nodes exist (*Byzantine faults*), $n/2 + 1$ is insufficient ($3f + 1$ nodes are required).

## 5. Bad vs Good

```go
// BAD: checking `>= members/2` (at n=4 this accepts 2 of 4, permitting a 2-vs-2 tie = split-brain)
// or failing to validate `acknowledgements <= members` and `members > 0`.
func hasQuorumBad(ack, members int) bool {
    return ack >= members/2
}

// GOOD: strict majority `members/2 + 1` with validated lower and upper bounds.
func hasQuorum(acknowledgements, members int) bool {
    return members > 0 && acknowledgements >= members/2+1 && acknowledgements <= members
}
```

### Common Mistakes
- Deploying 4 nodes thinking it tolerates more node crashes than 3 (both tolerate only 1 downed node, and 4 is less available because it requires 3 live nodes instead of 2).
- Counting acknowledgements without deduplicating the sender `NodeID`.

## 6. When to Use / When to Avoid

- **Use it:** as an intersection rule inside protocols with known membership and unique per-replica identifiers.
- **Avoid it:** when an operation can be served by a single source of truth or independent partition without cross-node coordination overhead.

## 7. Execution and Tests

From the repository root:

```powershell
go run ./09-distributed-systems/quorum
go test -v -cover ./09-distributed-systems/quorum
```

Expected output:

```text
3 of 5: true
2 of 5: false
```

## 8. Related Topics and Bibliographic References

- **Related to:** [Partitioning and Replication](../../08-data-systems/partition-replication/README.en.md) and [Service Discovery and Round-Robin](../service-discovery/README.en.md).
- **Reference books ([catalog](../../references/books.en.md)):**
  - **Book 03 — *Distributed Services with Go***: Ch. 08 (*Distributed Coordination & Consensus / Raft fundamentals*).
  - **Book 05 — *Designing Data-Intensive Applications***: Ch. 06 (*Quorums for reading and writing*), Ch. 09 (*Majority voting, Byzantine faults*), and Ch. 10 (*Consensus*).
