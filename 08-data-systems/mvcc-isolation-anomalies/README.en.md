# MVCC Isolation, Lost Updates, and Write Skew (`mvcc-isolation-anomalies`)

> 🌐 **Language / Idioma:** [Español](README.md) | **English**

## 1. Definition and Why It Exists

The basic [transaction-simulation](../transaction-simulation/README.en.md) package covered sequential *all-or-nothing* validation, whereas real databases execute dozens of transactions **at the same time**. According to **Book 05 (*Designing Data-Intensive Applications*, Ch. 08)**, modern engines use **MVCC (*Multi-Version Concurrency Control*)** so readers observe a consistent snapshot without blocking writers, distinguishing isolation levels against concurrent anomalies such as **Lost Updates** and **Write Skew**.

## 2. Mental Model and How It Works

In [main.go](main.go) and [main_test.go](main_test.go):
1. **MVCC Snapshots (`Begin`, `Get`):**
   - Every `Commit` increments a monotonic sequence number `commitSeq` and **appends** a new `{commitSeq, value}` version without overwriting older ones.
   - A transaction started at `snapshotSeq = 5` ignores any version with `commitSeq > 5`: it sees the world frozen right at instant `5` without acquiring read locks.
2. **Preventing *Lost Updates* (*First-Committer-Wins*):**
   - Two transactions read `counter = 10` at `snapshotSeq = 1` and attempt to write `11` and `12` to the **same key**.
   - On `Commit`, `IsolationSnapshot` checks whether any key in `writeSet` received a version `> snapshotSeq`: the first wins (`commitSeq = 2`) and the second aborts with `ErrSerializationConflict` so the caller retries by reading `11`.
3. **The *Write Skew* Anomaly and Why *Snapshot Isolation* Is NOT Enough:**
   - Classic scenario from *DDIA Ch. 08*: `doctor:alice = on` and `doctor:bob = on`, under the invariant *"at least 1 doctor must remain on call"*.
   - `txAlice` and `txBob` read **both keys** in the same snapshot (both see 2 active doctors). `txAlice` writes `doctor:alice = off` and `txBob` writes `doctor:bob = off`.
   - Because their `writeSet`s are **disjoint** (`alice` vs `bob`), pure *Snapshot Isolation* allows **both to commit**, violating the business rule (`0` doctors remain on call).
   - **`IsolationSerializable` (SSI model):** also tracks the `readSet`. When `txBob` attempts to commit, it detects that a key its premise depended on (`doctor:alice`) changed since `snapshotSeq`, aborting with `ErrSerializationConflict` and preserving the invariant.

## 3. Real-World Use Cases

- **Non-blocking consistent reads via MVCC snapshots (`snapshotSeq`):** monthly financial statement generation, multi-table audit exports, and logical backups reading a frozen point-in-time snapshot without blocking live checkout writes.
- **Preventing *Lost Updates* (*First-Committer-Wins* under `IsolationSnapshot`):** concurrent wallet balance updates, promotional coupon redemptions, or wiki document edits where the losing writer aborts on conflict and retries against the newly committed value.
- **Defending against *Write Skew* with `IsolationSerializable` (SSI):** cross-row business invariants—such as minimum on-call doctor staffing, non-overlapping room/seat bookings, or shared credit ceilings across sub-accounts—paired with application retry loops on `ErrSerializationConflict` (`SQLSTATE 40001`).

## 4. Architectural Thinking, Boundaries, and Trade-offs

- **Optimistic (SSI) vs Pessimistic (`SELECT ... FOR UPDATE` / 2PL):** SSI never blocks readers and performs great under low-to-moderate contention, but requires the application layer to be ready to **retry the entire transaction** upon receiving a serialization error (`SQLSTATE 40001` in PostgreSQL).
- **Boundaries of the in-memory simulation:** a production MVCC engine also includes garbage collection of obsolete versions (*vacuuming* once no active transaction holds an older `snapshotSeq`), *phantom* detection over range predicates (*index-range locks*), and a durable on-disk WAL.

## 5. Bad vs Good

```go
// BAD: running a Read-Check-Write cycle across multiple rows under Read Committed or Snapshot Isolation
// assuming that "being inside a SQL transaction" prevents cross-row invariant violations (Write Skew!).

// GOOD: use SERIALIZABLE isolation (or explicitly materialize/lock the shared resource)
// and handle ErrSerializationConflict by retrying the transaction from Begin().
```

### Common Mistakes
- Assuming PostgreSQL's `REPEATABLE READ` (which implements *Snapshot Isolation*) prevents *Write Skew* (in PostgreSQL you must explicitly request `ISOLATION LEVEL SERIALIZABLE` to enable SSI).
- Leaving long-running transactions open unboundedly, preventing an MVCC engine from vacuuming old versions.

## 6. When to Use / When to Avoid

- **Use *Snapshot Isolation*:** for consistent read/report queries and single-row updates with *lost update* detection.
- **Use *Serializable (SSI)*:** whenever a write decision depends on a premise read from **other** rows that could mutate concurrently.

## 7. Execution and Tests

From the repository root:

```powershell
go run ./08-data-systems/mvcc-isolation-anomalies
go test -v -cover ./08-data-systems/mvcc-isolation-anomalies
```

Expected output:

```text
tx1-err=<nil> tx2-conflict=true
```

## 8. Related Topics and Bibliographic References

- **Prerequisite:** [Transaction Simulation](../transaction-simulation/README.en.md).
- **Next step:** [Asynchronous Replication, Lag, and Conflicts](../async-replication-conflicts/README.en.md).
- **Reference books ([catalog](../../references/books.en.md)):**
  - **Book 05 — *Designing Data-Intensive Applications***: Ch. 08 (*Snapshot Isolation and Repeatable Read, Preventing Lost Updates, Write Skew and Phantoms, Serializable Snapshot Isolation*).
