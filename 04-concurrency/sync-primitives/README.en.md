# Advanced `sync` Primitives and `sync/atomic` (`sync-primitives`)

> 🌐 **Language / Idioma:** [Español](README.md) | **English**

## 1. Definition and Why It Exists

While channels are Go's hallmark concurrency abstraction, the standard **`sync`** and **`sync/atomic`** packages provide specialized shared-memory primitives that are simpler, clearer, and faster whenever the goal is not streaming data ownership, but **guarding internal struct state, lazily initializing resources once, or broadcasting condition changes to waiting observers**.

## 2. Mental Model and How It Works

In [main.go](main.go):
1. **`sync.RWMutex` (`FeatureTable`):** lets $N$ concurrent readers proceed in parallel under `RLock()`, serializing access only when a writer acquires `Lock()`. Go gives pending writers priority by blocking new `RLock()` acquisitions so a continuous stream of readers cannot starve writers.
2. **`sync.Once` (`LazyCatalog`):** guarantees the function passed to `once.Do(fn)` runs **at most once**, blocking all concurrent callers until that single initialization finishes before any goroutine reads `catalog.items`.
3. **`sync.Cond` (`ReadyGate`):** coordinates goroutines waiting for an arbitrary boolean predicate to become true. `cond.Wait()` atomically unlocks `gate.mu` and suspends the goroutine; upon wakeup it reacquires `gate.mu` before returning. `cond.Broadcast()` wakes **all** waiting consumers across repeatable rounds (unlike `close(ch)`, which is a one-time irreversible event).
4. **`sync/atomic` (`atomic.Int32` / `atomic.Uint64`):** performs lock-free, indivisible CPU-level atomic operations for standalone counters or state flags.

## 3. Real-World Use Cases

- **`sync.RWMutex` (`FeatureTable`):** in-memory feature-flag caches, active TLS certificate maps, ACL tables, or routing tables read concurrently by thousands of requests per second and updated only by periodic background refreshes.
- **`sync.Once` (`LazyCatalog`):** thread-safe lazy compilation of HTML templates or regexes, one-time loading of static lookup catalogs, or initializing a shared client on first request.
- **`sync.Cond` (`ReadyGate`):** bounded producer-consumer ring buffers, resource pools waking a waiter when a slot frees up (`Signal`), or pausing/resuming a fleet of workers across maintenance windows (`Broadcast`).
- **`sync/atomic`:** high-frequency request/error counters in HTTP telemetry middleware ([`observable-api`](../../14-observability/observable-api/README.en.md)) and lock-free health toggles (`healthy`) queried millions of times per second.

## 4. Architectural Thinking: Channels or `sync`?

Following **Book 01 (Ch. 12)**, **Book 02 (Ch. 03)**, and **Book 06 (#57)**:

| Design Need | Recommended Primitive |
|---|---|
| Transfer data ownership or distribute units of work | Channel (`chan T`) |
| Wire pipeline stages or cancel operations with deadlines/timeouts | Channel + `select` + `context.Context` |
| Protect invariants across internal fields of a `struct` | `sync.Mutex` / `sync.RWMutex` |
| High-frequency standalone telemetry counter or boolean flag | `sync/atomic` (`atomic.Uint64`, `atomic.Bool`) |
| One-time irreversible shutdown/completion broadcast to $N$ readers | `close(doneChan)` |
| Repeatable notification on mutable predicate state to 1 (`Signal`) or $N$ (`Broadcast`) waiters | `sync.Cond` |

## 5. Bad vs Good

```go
// BAD 1: using `if` instead of `for` around cond.Wait()
// (vulnerable to spurious wakeups or another goroutine consuming the condition first).
gate.mu.Lock()
if !gate.ready {
    gate.cond.Wait() // Upon waking up, `gate.ready` may have flipped back to false!
}
gate.mu.Unlock()

// BAD 2: copying a struct containing sync.Mutex, sync.Once, or sync.Cond by value.

// GOOD: always re-check the predicate inside a loop `for !gate.ready { gate.cond.Wait() }` and pass pointers.
```

### Common Mistakes
- Reaching for `sync.RWMutex` on tiny critical sections with frequent writes: `RWMutex`'s atomic reader-accounting overhead can make it **slower** than a plain `sync.Mutex` unless concurrent reads clearly dominate.
- Calling `RLock()` recursively within the same goroutine: if a writer calls `Lock()` between the first and second `RLock()`, Go blocks the second `RLock()` behind the pending writer, causing an **instant deadlock**.

## 6. When to Use / When to Avoid

- **Use `sync.Once` (or `sync.OnceValue` / `sync.OnceValues`):** always prefer it over hand-rolled *double-checked locking* prone to subtle memory-ordering bugs.
- **Avoid `sync.Cond`:** when the signal happens only once in an object's lifetime; closing a `chan struct{}` is simpler and composes naturally with `select` and `context.Done()`.

## 7. Running and Testing

From the repository root:

```powershell
go run ./04-concurrency/sync-primitives
go test -v -cover ./04-concurrency/sync-primitives
```

Expected output:

```text
fast-path=true loads=1 items=3
```

## 8. Related Topics and Bibliographic References

- **Prerequisite:** [Synchronized Counter](../safe-counter/README.en.md) and [Memory Model and Concurrency Hazards](../memory-model-hazards/README.en.md).
- **Next step:** [CSP Pipelines, Fan-out/Fan-in, and Future](../csp-pipelines-fanout/README.en.md).
- **Reference books ([catalog](../../references/books.en.md)):**
  - **Book 02 — *Concurrency in Go***: Ch. 03 (*Mutex, RWMutex, Cond, Once, Atomic operations*).
  - **Book 01 — *Learning Go***: Ch. 12 (*Once, Mutexes, Atomic operations, Channels vs mutexes*).
  - **Book 06 — *100 Go Mistakes***: Ch. 07 (*#57 Being puzzled about when to use channels or mutexes*) and Ch. 08 (*#67 Not using `sync.Cond` properly, #69 Copying a `sync` type*).
