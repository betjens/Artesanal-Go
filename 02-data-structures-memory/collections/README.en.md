# Arrays, Slices, Maps, and Pointers (`collections`)

> 🌐 **Language / Idioma:** [Español](README.md) | **English**

## 1. Definition and Why It Exists

Go transparently exposes the memory layout of its built-in data structures so developers can control copies, allocations, and mutability without hidden surprises:
- **Array (`[N]T`):** compile-time fixed-length sequence with pure value semantics (assigning or passing an array copies every element).
- **Slice (`[]T`):** lightweight 3-word descriptor (`pointer`, `len`, `cap`) referencing a dynamically resizable backing array grown via `append`.
- **Map (`map[K]V`):** associative hash table that returns the value type's zero value when a key is missing, plus an optional second boolean (`comma ok`) confirming presence.
- **Pointer (`*T`):** typed memory address (with no pointer arithmetic) enabling explicit sharing or mutation of caller-owned state.

## 2. Mental Model and How It Works

In [main.go](main.go):
1. `replaceFirst(pair [2]string, ...)` receives a **full copy** of the `pair` array; mutating `pair[0]` inside the function leaves the original array in `main` untouched.
2. `setFirst(tags []string, ...)` receives a copy of the slice header by value, but that header points to the **same backing array** as the caller's slice, so `tags[0] = value` is visible outside.
3. `addTag(tags, tag)` always returns the result of `append`, because whenever `len == cap`, Go allocates a new larger backing array and the old slice header would still point to the stale array.
4. `stockFor` uses `quantity, found := stock[product]` so out-of-stock items (`0, true`) are never confused with nonexistent products (`0, false`).
5. `increment(&quantity)` dereferences `*value` to mutate the integer owned by `main`.

## 3. Real-World Use Cases

- **Fixed-size arrays (`[N]T`):** value-semantic representation of UUIDs (`[16]byte`) or SHA-256 digests (`[32]byte`) that can be compared directly with `==` and used as `map` keys without extra heap allocations.
- **Dynamic slices (`[]T` + `append`):** assembling event batches for bulk database inserts, paginating REST API responses, and managing resizable I/O buffers.
- **Associative maps with `comma-ok` (`val, ok := m[k]`):** catalog caches or rate-limit overrides where distinguishing an item with real `0` stock (`0, true`) from an unknown SKU (`0, false`) prevents inventory bugs.
- **Explicit pointers (`*T`):** sharing repositories, concurrent counters, or large structs carrying unique identity (such as an internal `sync.Mutex`) or mutating caller-owned state in place.

## 4. Architectural Thinking and Trade-offs

Aliasing in slices and maps (which also act as descriptors over shared backing storage) demands **explicit ownership boundaries**:
- If an in-memory repository hands out an internal slice directly, callers can mutate private repository state while bypassing validation and mutexes.
- Go maps are **not safe for concurrent writes**; the runtime aborts the entire process with a non-recoverable *fatal error* upon unsynchronized concurrent read/write or write/write access (`sync.Mutex` / `sync.RWMutex` is required).

## 5. Bad vs Good

```go
// BAD 1: calling append without capturing the returned slice, and failing to distinguish missing map keys.
func badUsage(tags []string, stock map[string]int) {
    _ = append(tags, "backend") // The appended element or newly allocated backing array is lost.
    if stock["missing"] == 0 {  // Ambiguous: is the product missing or is its actual stock 0?
    }
}

// GOOD: always reassign the return value of append and verify map key existence with comma-ok.
func goodUsage(tags []string, stock map[string]int) ([]string, bool) {
    tags = append(tags, "backend")
    qty, found := stock["missing"]
    return tags, found && qty == 0
}
```

### Common Mistakes
- Assuming `map` iteration order is deterministic (Go intentionally randomizes map iteration order).
- Writing to an uninitialized `nil` `map` without `make` or a `map[K]V{}` literal (causes an immediate `panic`, whereas `append` on a `nil` slice works seamlessly).

## 6. When to Use / When to Avoid

- **Slice vs Array:** use slices across almost all APIs; reserve fixed-size arrays for cryptographic buffers (e.g., `[32]byte` tokens/digests) or constant lookup tables of fixed size.
- **Value vs Pointer:** prefer passing small, immutable values by copy (friendlier to stack allocation and the GC); use pointers when shared mutation or unique identity is required (such as structs containing a `sync.Mutex`).

## 7. Running and Testing

From the repository root:

```powershell
go run ./02-data-structures-memory/collections
go test -v ./02-data-structures-memory/collections
```

Expected output:

```text
array original: Go
tags: [go slices]
quantity: 3
book stock: 3
```

## 8. Related Topics and Bibliographic References

- **Prerequisite:** [Control Flow](../../01-go-language/control-flow/README.en.md).
- **Next step:** [Defined Types and Errors](../../03-types-functions-errors/typed-errors/README.en.md), [Synchronized Counter](../../04-concurrency/safe-counter/README.en.md), and [Performance Experiments](../../06-performance/experiments/README.en.md).
- **Reference books ([catalog](../../references/books.en.md)):**
  - **Book 01 — *Learning Go***: Ch. 03 (*Composite Types & Data Structures*) and Ch. 06 (*Pointers & Memory Management*).
  - **Book 06 — *100 Go Mistakes***: Ch. 02 (*Slice length and capacity*, *Nil vs empty slices*, *Slice append side effects*).
