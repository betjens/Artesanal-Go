# Synchronized Counter (`safe-counter`)

> 🌐 **Language / Idioma:** [Español](README.md) | **English**

## 1. Definition and Why It Exists

Whenever two or more goroutines concurrently access the same memory location and at least one performs an unsynchronized write, a **data race** occurs, producing undefined or corrupted results (`counter.value++` is not atomic: it reads, increments, and writes back in separate machine steps). This unit demonstrates how to combine **`sync.Mutex`** (mutual exclusion over shared state) with **`sync.WaitGroup`** (goroutine completion lifecycle coordination).

## 2. Mental Model and How It Works

- **`sync.Mutex` protects data, not code:** in [main.go](main.go), `Counter` encapsulates `mu sync.Mutex` right next to `value int` inside the same struct. Both `Add()` (write) and `Value()` (read) acquire the same lock and guarantee release via `defer counter.mu.Unlock()`, establishing a *happens-before* edge under the Go Memory Model.
- **`sync.WaitGroup` coordinates lifecycle:** `workers.Add(1)` runs **before** launching each goroutine (`go func()`), `defer workers.Done()` is registered at the top of the goroutine, and `workers.Wait()` blocks until the active counter reaches zero.

## 3. Real-World Use Cases

- **Mutual exclusion over shared in-memory state (`sync.Mutex`):** HTTP session tables ([session-cookie](../../11-web-development/session-cookie/README.en.md)), dynamic endpoint registries ([service-discovery](../../09-distributed-systems/service-discovery/README.en.md)), per-client rate-limit windows, and sharded key-value stores ([cloud-native-kv](../../projects/cloud-native-kv/README.en.md)).
- **Batch completion barriers (`sync.WaitGroup` / `wg.Go`):** waiting for $N$ indexing, notification, or shard-validation workers to finish cleanly before aggregating totals or releasing shared resources.

## 4. Architectural Thinking and Trade-offs

- **Encapsulate synchronization:** callers should never acquire an external mutex before invoking `counter.Add()`. The state-owning type must keep its mutex private to prevent missed locks or inconsistent lock-ordering deadlocks.
- **`sync.Mutex` vs `sync/atomic` vs Channels:** for a single standalone integer, `atomic.Int64` offers lower lock-free overhead; however, `sync.Mutex` becomes indispensable as soon as you must preserve invariants across **multiple struct fields or a `map`**. Reserve channels for coordinating workflow across goroutines, not for wrapping a simple counter.

## 5. Bad vs Good

```go
// BAD: calling wg.Add(1) inside the child goroutine, and reading value without holding the mutex.
for i := 0; i < 4; i++ {
    go func() {
        workers.Add(1) // Race: Wait() in main can execute before this Add(1) runs.
        defer workers.Done()
        counter.Add()
    }()
}
fmt.Println(counter.value) // Data race if any goroutine is still writing or unsynchronized.

// GOOD: call wg.Add(1) in the parent goroutine prior to `go`, and guard reads via Value().
for i := 0; i < 4; i++ {
    workers.Add(1)
    go func() {
        defer workers.Done()
        counter.Add()
    }()
}
workers.Wait()
fmt.Println(counter.Value())
```

### Common Mistakes
- Passing `Counter` by value (`func (c Counter) Add()`), which copies `sync.Mutex`: every call locks a distinct copy and protects nothing (`go vet` flags `sync.Mutex` value copies).
- Believing `WaitGroup` alone prevents data races while worker goroutines concurrently mutate the same variable without a mutex or atomic operation.

## 6. When to Use / When to Avoid

- **Use it:** whenever multiple goroutines mutate and query shared in-memory state.
- **Avoid it:** never hold a `Mutex` locked across slow network or disk I/O calls; copy the required data under the lock, release it immediately, and perform I/O outside the critical section.

## 7. Running and Testing

From the repository root:

```powershell
go run ./04-concurrency/safe-counter
go test -v ./04-concurrency/safe-counter
```

*(With a C compiler available or in [GitHub Actions CI](../../.github/workflows/ci.yml): `go test -race ./04-concurrency/safe-counter`).*

Expected output:

```text
counter: 400
```

## 8. Related Topics and Bibliographic References

- **Prerequisite:** [Arrays, Slices, Maps, and Pointers](../../02-data-structures-memory/collections/README.en.md).
- **Next step:** [Worker Pool and Cancellation](../worker-pool/README.en.md).
- **Reference books ([catalog](../../references/books.en.md)):**
  - **Book 02 — *Concurrency in Go***: Ch. 01 (*Race conditions, Atomicity, Memory synchronization*) and Ch. 03 (*WaitGroup, Mutex*).
  - **Book 01 — *Learning Go***: Ch. 12 (*Mutexes, WaitGroups, Channels vs mutexes*).
  - **Book 06 — *100 Go Mistakes***: Ch. 07 (*Data races, Go memory model*) and Ch. 08 (*WaitGroup misuse, Copying synchronization primitives*).
