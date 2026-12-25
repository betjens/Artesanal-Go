# Slice Capacity, Aliasing, and Memory Leaks (`slice-internals-leaks`)

> 🌐 **Language / Idioma:** [Español](README.md) | **English**

## 1. Definition and Why It Exists

Go's slice layout (`ptr`, `len`, `cap`) enables near-zero-cost views without copying memory. That same strength, however, creates three of the subtlest defects in long-running Go services: **silent data corruption when calling `append` on a sub-slice**, **accidental retention of huge backing buffers on the heap**, and **memory leaks of heap objects still referenced by discarded tail slots of a pointer slice**.

## 2. Mental Model and How It Works

In [main.go](main.go):
1. **Full slice expression `s[low:high:max]` (`appendOnSubsliceSafe`):**
   - An ordinary two-index slice expression `sub := parent[:2]` over a length-4 `parent` yields `len=2, cap=4`. Because spare capacity remains (`cap > len`), `append(sub, 99)` **writes `99` directly on top of `parent[2]`**.
   - The three-index expression `sub := parent[:2:2]` clamps `cap = max - low = 2`. Consequently, the very first `append` on `sub` is forced to allocate an independent backing array without touching `parent`.
2. **Capacity-retention memory leak (`extractHeaderDetached`):** if you read a 64 KiB network packet and keep `packet[:4]` in memory, the Garbage Collector cannot reclaim the entire 64 KiB backing array as long as that 4-byte view stays reachable. Copying into a fresh 4-byte slice with `copy` releases the remaining 64 KiB.
3. **Pointer leak after shrinking a slice (`shrinkPointerSliceSafe`):** slicing `items = items[:1]` on a `[]*SessionPayload` of capacity 3 leaves backing-array slots `1` and `2` **holding live non-nil pointers** even though they sit beyond `len`, preventing the GC from collecting those structs. Calling the predeclared `clear(items[keep:])` zeroes those trailing elements (`nil`).
4. **`nil` slice vs empty slice (`encodeIDsJSON`):** `var s []int` (`nil`) allocates no memory and satisfies `len(s) == 0`; `[]int{}` also has zero elements, yet `encoding/json` marshals `nil` as `null` whereas `[]int{}` (or `make([]int, 0)`) marshals as `[]`.

## 3. Real-World Use Cases

- **Three-index full slice expressions (`s[low:high:max]`):** handing out sub-slice views from an in-memory cache to downstream handlers or plugins, forcing any subsequent `append` to allocate a fresh backing array instead of silently overwriting neighboring cache slots.
- **Detaching small headers from large buffers (`make` + `copy`):** TCP, Kafka, or WAL frame parsers extracting 4–16 byte routing headers out of 64 KiB read buffers without pinning the entire 64 KiB block on the heap for the lifetime of the daemon.
- **Zeroing discarded pointer tails with `clear()`:** in-memory job queues, ring buffers, or WebSocket registries (`[]*SessionPayload`) clearing truncated tail slots so the Garbage Collector immediately reclaims closed session payloads.
- **JSON contract control (`nil` vs empty slice `[]T{}`):** REST collection endpoints (such as [notes-api](../../11-web-development/notes-api/README.en.md)) returning `make([]Note, 0)` so zero-row queries serialize as `[]` rather than `null`, honoring strict frontend and OpenAPI array schemas.

## 4. Architectural Thinking and Trade-offs

- **Always check emptiness with `len(s) == 0`**, never `s == nil`: your functions will transparently handle both `nil` and `[]T{}`.
- **API boundaries:** whenever you return an internal view of a mutable slice that a caller might pass to `append`, either cap its capacity with `s[a:b:b]` or clone it with `copy`.

## 5. Bad vs Good

```go
// BAD 1: uncapped sub-slice followed by append silently overwrites the parent slice.
sub := parent[:2]
sub = append(sub, 99) // Overwrites parent[2]!

// BAD 2: shrinking a slice of pointers without clearing the hidden tail for the GC.
sessions = sessions[:1] // sessions[1..cap-1] remain retained on the heap.

// GOOD: full slice expression `parent[:2:2]`, and `clear(sessions[1:])` before shrinking.
clear(sessions[1:])
sessions = sessions[:1]
```

### Common Mistakes
- Checking `if slice != nil` to test whether elements exist (breaks whenever an upstream caller returns `[]string{}`).
- Forgetting that `copy(dst, src)` copies `min(len(dst), len(src))` elements: if `dst` was declared as `var dst []byte` (`len == 0`), `copy` copies **0 bytes** without returning an error.

## 6. When to Use / When to Avoid

- **Use direct sub-slicing (`s[a:b]`):** for short-lived, read-only processing scoped to a single function or brief request.
- **Use `make` + `copy`:** whenever the extracted fragment will outlive the original large buffer.

## 7. Running and Testing

From the repository root:

```powershell
go run ./02-data-structures-memory/slice-internals-leaks
go test -v -cover ./02-data-structures-memory/slice-internals-leaks
```

Expected output:

```text
base=[10 20 30 40] branched=[10 20 99] nilJSON=null emptyJSON=[]
```

## 8. Related Topics and Bibliographic References

- **Prerequisite:** [Arrays, Slices, Maps, and Pointers](../collections/README.en.md).
- **Next step:** [Pointers, Structs, and Embedding](../pointers-structs-embedding/README.en.md) and [Performance Experiments](../../06-performance/experiments/README.en.md).
- **Reference books ([catalog](../../references/books.en.md)):**
  - **Book 01 — *Learning Go***: Ch. 03 (*Slice length/capacity, `copy`, full slice expressions, memory behavior*).
  - **Book 06 — *100 Go Mistakes***: Ch. 02 (*#20 Not understanding slice length and capacity, #22 Nil vs empty slices, #23 Checking if a slice is empty, #24 Not making slice copies correctly, #25 Unexpected side effects using slice append, #26 Slices and memory leaks*).
