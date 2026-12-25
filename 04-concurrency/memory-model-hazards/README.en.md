# Memory Model and Concurrency Hazards (`memory-model-hazards`)

> 🌐 **Language / Idioma:** [Español](README.md) | **English**

## 1. Definition and Why It Exists

Eliminating *data races* is necessary—but not sufficient—for a concurrent system to be correct and make forward progress. As **Book 02 (*Concurrency in Go*, Ch. 01)** emphasizes, every concurrent design must understand the *happens-before* guarantees of the **Go Memory Model** and guard against four classic hazards:
- **Data race vs logical race condition:** you can wrap every individual step in a mutex (zero memory *data races*) and still suffer a logical race condition whenever the interleaving order between two operations violates a domain invariant.
- **Deadlock:** two or more goroutines circularly wait on resources held by each other; none ever advances.
- **Livelock:** goroutines actively burn CPU reacting symmetrically to one another's state changes (like two polite people stepping aside in the same direction in a hallway) without making useful progress.
- **Starvation:** one or more greedy goroutines monopolize a shared resource, preventing peer goroutines from getting fair service time.

## 2. Mental Model and How It Works

In [main.go](main.go):
1. **Mathematical Deadlock Prevention via Total Lock Ordering (`TransferOrdered`):**
   - One of Coffman's 4 necessary conditions for deadlock is **circular wait** (`G1` locks `A` and requests `B`, while `G2` locks `B` and requests `A`).
   - Enforcing a strict global order by identifier (`first.ID < second.ID`) ensures both `TransferOrdered(A, B)` and `TransferOrdered(B, A)` acquire **`A` first and `B` second**, making a cycle structurally impossible.
2. **Breaking Livelock through Asymmetry (`SimulateHallwayLivelock` vs `SimulateHallwayAsymmetric`):**
   - Whenever two contenders apply the exact same deterministic retry rule upon collision, they oscillate in lockstep forever. Introducing **asymmetric priority** (by ID/rank) or randomized *jitter* breaks symmetry immediately.
3. **Mitigating Starvation (`FairTicketScheduler`):**
   - When a "greedy" worker holds a mutex across coarse critical sections while a "polite" worker requests brief turns, the polite worker starves. Bounding critical-section granularity and queuing fair work tickets guarantees equitable progress.

## 3. Real-World Use Cases

- **Total lock ordering against *Deadlocks* (`TransferOrdered`):** atomic balance transfers between two in-memory accounts, stock reallocation across two warehouse buckets, or cross-shard key migrations.
- **Asymmetric *Livelock* breaking (`SimulateHallwayAsymmetric`):** jittered backoff retries on optimistic concurrency conflicts (`409`), shared-bus collision recovery, and leader-election tie-breakers where peers must avoid backing off and retrying in lockstep.
- **Fair scheduling against *Starvation* (`FairTicketScheduler`):** multi-tenant backends where a tenant running heavy batch exports must not monopolize locks and starve short interactive requests.
- **Eliminating logical *Race Conditions* beyond *Data Races*:** designing single-step atomic state transitions (see the complete 6-type race condition taxonomy in [04 — Concurrency](../README.en.md#race-conditions-and-their-types)).

## 4. Architectural Thinking and Trade-offs

- **Go Memory Model (*happens-before*):** both the compiler and CPU may reorder reads and writes within a single goroutine so long as single-threaded semantics hold. Another goroutine is **only** guaranteed to observe a prior write across an explicit synchronization edge: channel send/receive/close, `sync.Mutex`/`RWMutex`, `sync.WaitGroup`, `sync.Once`, or `sync/atomic`.
- **Prefer single-owner simplicity over nested locks:** whenever practical, let a single owning struct or coordinator goroutine manage state transitions rather than acquiring multiple nested mutexes.

## 5. Bad vs Good

```go
// BAD: acquiring locks in whatever argument order the caller happened to pass.
func TransferDeadlockBad(from, to *SafeAccount, amount int) {
    from.mu.Lock() // G1 locks A; simultaneously G2 locks B in TransferDeadlockBad(B, A).
    defer from.mu.Unlock()
    to.mu.Lock()   // G1 waits for B while G2 waits for A -> permanent DEADLOCK.
    defer to.mu.Unlock()
}

// GOOD: sort locks so first.ID < second.ID before calling Lock().
if first.ID > second.ID {
    first, second = second, first
}
```

### Common Mistakes
- Assuming "it passed 10 times on my laptop" proves freedom from races or deadlocks without analyzing the lock acquisition graph or running `go test -race`.
- Retrying immediately in a tight spin loop (`for { if try() { break } }`) under contention, turning transient conflict into a 100%-CPU livelock.

## 6. When to Use / When to Avoid

- **Use total lock ordering:** strictly when two independent mutex-guarded resources must be mutated atomically together.
- **Avoid:** acquiring a second mutex or invoking unknown external callbacks while already holding a mutex.

## 7. Running and Testing

From the repository root:

```powershell
go run ./04-concurrency/memory-model-hazards
go test -v -cover ./04-concurrency/memory-model-hazards
```

Expected output:

```text
balances=(80,120) livelock-crossed=false asymmetric-crossed=true(step=2)
```

## 8. Related Topics and Bibliographic References

- **Prerequisite:** [Synchronized Counter](../safe-counter/README.en.md).
- **Next step:** [Advanced `sync` Primitives](../sync-primitives/README.en.md).
- **Reference books ([catalog](../../references/books.en.md)):**
  - **Book 02 — *Concurrency in Go***: Ch. 01 (*Concurrency vs Parallelism, Race conditions, Atomicity, Memory synchronization, Deadlocks, Livelocks, Starvation*).
  - **Book 06 — *100 Go Mistakes***: Ch. 07 (*#55 Concurrency vs parallelism, #58 Data races vs race conditions, Go memory model*).
