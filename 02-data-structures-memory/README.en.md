# 02 — Data Structures and Memory (`02-data-structures-memory`)

> 🌐 **Language / Idioma:** [Español](README.md) | **English**

## Learning Objective

Understand precisely how Go represents and passes values in memory: full array copies versus shared backing storage in slices and maps, capacity bounding with three-index slice expressions (`s[a:b:c]`), preventing Garbage Collector memory leaks, `nil` receivers, safe `iota` enumerations, and composition via *struct embedding*.

## Concepts and Recommended Order

| Order | Concept | Level | Status |
|---|---|---|---|
| 1 | [Arrays, Slices, Maps, and Pointers](collections/README.en.md) | Foundations | Implemented and tested |
| 2 | [Slice Capacity, Aliasing, and Memory Leaks](slice-internals-leaks/README.en.md) | Deep Dive | Implemented and tested |
| 3 | [Pointers, Receivers, `iota`, and Struct Embedding](pointers-structs-embedding/README.en.md) | Deep Dive | Implemented and tested |

## Prerequisites

- [01 — Go Language](../01-go-language/README.en.md).

## Use Cases

- Network buffers, parsers, and pointer queues in long-running services that cannot afford memory leaks caused by retained capacity.
- Domain entity design with clean encapsulation of internal synchronization primitives (such as `sync.Mutex`) and enumerations resilient to uninitialized zero values.

## Architectural Thinking

Go passes **everything by value**, including slice headers (`ptr`, `len`, `cap`) and `map` descriptors. Whenever a package accepts or returns a slice or embeds a struct, it establishes an ownership contract and public API surface: using defensive copies (`copy` / `clear`), capping capacity with `s[a:b:b]`, and reserving *struct embedding* strictly for genuinely public behavior prevents unintended cross-package side effects.

## Running and Testing

From the repository root:

```powershell
go run ./02-data-structures-memory/collections
go run ./02-data-structures-memory/slice-internals-leaks
go run ./02-data-structures-memory/pointers-structs-embedding
go test -cover ./02-data-structures-memory/...
```

## External Dependencies and Fakes

- **External dependencies:** None.
- **Fakes required:** Not applicable.

## Related Sections and References

- Related to: [03 — Types, Functions, and Errors](../03-types-functions-errors/README.en.md), [04 — Concurrency](../04-concurrency/README.en.md), and [06 — Performance](../06-performance/README.en.md).
- **Bibliography:** [Book 01 — *Learning Go*](../references/books.en.md) (Ch. 03, 06, and 07); [Book 04 — *Efficient Go*](../references/books.en.md) (Ch. 04); [Book 06 — *100 Go Mistakes*](../references/books.en.md) (Ch. 01, 02, and 05).
