# Logical Clocks, Process Pauses, and Fencing Tokens (`logical-clocks-leases`)

> 🌐 **Language / Idioma:** [Español](README.md) | **English**

## 1. Definition and Why It Exists

In a single Go program we take for granted that time moves forward uniformly and that a goroutine holding a `sync.Mutex` never loses it unexpectedly. In a distributed system (**Book 05 — *DDIA*, Ch. 09 and 10**) both assumptions break down:
1. **Imperfect physical clocks (*Wall-clock vs Monotonic*):** NTP-synchronized `time.Now()` can jump backward or drift by tens of milliseconds across machines; in Go, local duration measurements use the **monotonic** clock embedded inside `time.Time`, whereas tracking causality across separate machines requires **logical clocks (Lamport)**.
2. **Unpredictable pauses and *Fencing Tokens*:** a goroutine that acquired a *lease* (a distributed lock with a 5-second TTL) can hit a 6-second GC pause, disk-paging stall, or TCP delay and transmit a write **after** another node has legitimately acquired the very same *lease*.

## 2. Mental Model and How It Works

In [main.go](main.go):
1. **Lamport Clock (`LamportClock`):**
   - Each node maintains an integer `counter`. It increments the counter on local events/sends (`Tick()`) and attaches it to every outgoing message.
   - Upon receiving a message carrying `remote`, it evaluates `counter = max(counter, remote) + 1` (`Witness`), guaranteeing that if event $A$ caused event $B$ ($A \to B$), then $L(A) < L(B)$ always holds regardless of physical clock skew.
2. ***Lease* Coordinator + *Fencing Tokens* (`LeaseCoordinator` and `FencedStorage`):**
   - Every time `LeaseCoordinator.Acquire` grants the *lease*, it increments and hands out a strictly increasing integer `fencingSeq` (`1`, then `2`, then `3`...).
   - The storage service **does not blindly trust whoever claims to hold the lock**: it remembers the highest `maxToken` seen so far and **rejects with `ErrStaleFencingToken` any write carrying `token < maxToken`**.

## 3. Real-World Use Cases

- **Single-writer coordination with *leases* and *fencing tokens* (`LeaseCoordinator` + `FencedStorage`):** billing workers, payment settlement jobs, or storage compactors writing to S3/PostgreSQL where an old leader stalled for seconds by GC or TCP delays is rejected with `ErrStaleFencingToken` upon presenting a token below the storage layer's `maxToken`.
- **Cross-service causal ordering immune to NTP skew (`LamportClock`):** propagating monotonic logical timestamps (`Tick` / `Witness`) to order multi-node audit trails, message-broker partition epochs, and election terms in consensus protocols.
- **Monotonic local timeout measurement (`time.Since`):** computing lease expirations, heartbeats, and latency budgets inside a Go process without misfiring when the host NTP daemon steps the wall-clock time backward.

## 4. Architectural Thinking and Trade-offs

- **Lamport vs Version Vectors ([08/async-replication-conflicts](../../08-data-systems/async-replication-conflicts/README.en.md)):** Lamport defines a compact **total order** in a single `uint64` (if $A \to B \implies L(A) < L(B)$), but the converse does not hold: seeing $L(A) < L(B)$ does not tell you whether $A$ caused $B$ or they were concurrent. When you must detect exact concurrency, use *Version Vectors*; when you need a global event ordering (e.g., sortable unique IDs), Lamport suffices.
- **A distributed lock for correctness requires cooperation from the protected resource:** if the downstream resource (S3, DB, API) does not validate the *fencing token* (or a conditional CAS version), a TTL lock provides **efficiency** only (avoiding routine duplicate work), never **absolute correctness**.

## 5. Bad vs Good

```go
// BAD: checking `if time.Now().Before(myLocalLeaseExpiry)` right before writing to storage!
// A GC/network pause can strike RIGHT BETWEEN the `if` check and the TCP packet reaching disk/DB.

// GOOD: attach `fencingToken` to the write and have storage reject `token < maxToken`.
```

### Common Mistakes
- Measuring local timeouts by subtracting `time.Now().UnixNano() - startedUnixNano` (which strips `time.Time`'s monotonic clock reading and breaks if NTP steps the system clock; in Go always use `time.Since(started)`).

## 6. When to Use / When to Avoid

- **Use plain *Leases*:** to prevent two cron jobs from running the same heavy report simultaneously (*efficiency optimization*).
- **Require *Fencing Tokens* (or conditional transactions):** whenever a delayed zombie write would corrupt data (*safety/correctness*).

## 7. Execution and Tests

From the repository root:

```powershell
go run ./09-distributed-systems/logical-clocks-leases
go test -v -cover ./09-distributed-systems/logical-clocks-leases
```

Expected output:

```text
lamport=(1->2) value=from-worker-2 stale-rejected=true
```

## 8. Related Topics and Bibliographic References

- **Related to:** [Version Vectors (`08/async-replication-conflicts`)](../../08-data-systems/async-replication-conflicts/README.en.md) and [Raft Consensus](../raft-consensus-sim/README.en.md).
- **Reference books ([catalog](../../references/books.en.md)):**
  - **Book 05 — *Designing Data-Intensive Applications***: Ch. 09 (*Unreliable Clocks: monotonic vs time-of-day, Process Pauses, Distributed Locks and Fencing*) and Ch. 10 (*Lamport timestamps & total order*).
  - **Book 06 — *100 Go Mistakes***: Ch. 09 (*Monotonic clocks in Go `time.Time`*).
