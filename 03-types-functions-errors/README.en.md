# 03 — Types, Functions, and Errors (`03-types-functions-errors`)

> 🌐 **Language / Idioma:** [Español](README.md) | **English**

## Learning Objective

Model domain invariants and expressive APIs in Go through defined types, rich error trees (`%w`, `errors.Join`, `errors.Is`, `errors.As`), higher-order functions, *Functional Options*, exact `defer`/`recover` semantics, generic programming with type constraints, and disciplined engineering judgment around reflection, `unsafe` struct alignment, and `cgo` isolation.

## Concepts and Recommended Order

| Order | Concept | Level | Status |
|---|---|---|---|
| 1 | [Defined Types, Error Wrapping, and Structured Errors](typed-errors/README.en.md) | Foundations / Deep Dive | Implemented and tested |
| 2 | [Functions, Closures, Functional Options, and `defer`/`recover`](functions-closures-defer/README.en.md) | Deep Dive | Implemented and tested |
| 3 | [Generics, Constraints, and Type Sets](generics/README.en.md) | Deep Dive | Implemented and tested |
| 4 | [Advanced: Reflection, `unsafe` (Alignment), and `cgo` Notes](reflection-unsafe-notes/README.en.md) | Advanced | Implemented and tested |

## Prerequisites

- [01 — Go Language](../01-go-language/README.en.md) and [02 — Data Structures and Memory](../02-data-structures-memory/README.en.md).

## Real-World Use Cases

- **Rich error trees and domain types (`typed-errors`):** aggregated REST payload validation via `errors.Join`, clean HTTP/gRPC status translation using `errors.Is` / `errors.As`, and lossless capture of deferred `Close()` flush errors.
- **Extensible constructors and resource lifecycles (`functions-closures-defer`):** SDK clients configured via *Functional Options*, per-item function-scoped `defer` cleanup in batch file processors, and `recover()` crash bulkheads at HTTP/worker boundaries.
- **Compile-time verified containers and algorithms (`generics`):** `Set[T comparable]` collections, typed in-memory caches, and numeric aggregators operating directly on defined domain types (`~int64`, `Cents`) with zero `reflect` overhead.
- **Memory layout audits and low-level boundaries (`reflection-unsafe-notes`):** defensive *struct tag* inspection in infrastructure codecs, RAM compaction of multi-million-record caches via struct alignment (`unsafe.Sizeof`), and strict `cgo` isolation.

## Architectural Thinking

Go's type system prioritizes **explicit clarity and compile-time verification**:
1. Use concrete types and small interfaces to model domain rules and subsystem boundaries.
2. Wrap errors with `%w` / `errors.Join` whenever callers need programmatic inspection of causes; use `recover` solely as a crash bulkhead at subsystem boundaries.
3. Adopt *Generics* when they eliminate genuine duplication in typed containers or algorithms, and treat `reflect`, `unsafe`, and `cgo` as exceptional infrastructure tools accompanied by explicit trade-off warnings.

## Running and Testing

From the repository root:

```powershell
go run ./03-types-functions-errors/typed-errors
go run ./03-types-functions-errors/functions-closures-defer
go run ./03-types-functions-errors/generics
go run ./03-types-functions-errors/reflection-unsafe-notes
go test -cover ./03-types-functions-errors/...
```

## External Dependencies and Fakes

- **External dependencies:** None.
- **Fakes used:** `failingWriteCloser` in `typed-errors` to simulate deterministic failures during a deferred `Close()`.

## Related Sections and References

- Related to: [01 — Interfaces](../01-go-language/interfaces/README.en.md), [06 — Performance](../06-performance/README.en.md), and [11 — Notes REST API](../11-web-development/notes-api/README.en.md).
- **Bibliography:** [Book 01 — *Learning Go*](../references/books.en.md) (Ch. 05, 07, 08, 09, and 16); [Book 04 — *Efficient Go*](../references/books.en.md) (Ch. 02); [Book 06 — *100 Go Mistakes*](../references/books.en.md) (Ch. 01, 03, 05, 06, and 11).
