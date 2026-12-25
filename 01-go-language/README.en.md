# 01 — Go Language (`01-go-language`)

> 🌐 **Language / Idioma:** [Español](README.md) | **English**

## Learning Objective

Master Go's core language constructs to express clean control-flow rules without variable shadowing or unintended value copies in `for-range`, manipulate Unicode/UTF-8 text safely, and decouple behavior through implicit interfaces while avoiding typed-`nil` pointer traps.

## Concepts and Recommended Order

| Order | Concept | Level | Status |
|---|---|---|---|
| 1 | [Control Flow, Scope, and `for-range`](control-flow/README.en.md) | Foundations | Implemented and tested |
| 2 | [Strings, Runes, and UTF-8](strings-runes-utf8/README.en.md) | Foundations / Deep Dive | Implemented and tested |
| 3 | [Interfaces, Composition, and the `nil` Trap](interfaces/README.en.md) | Deep Dive | Implemented and tested |

## Prerequisites

- [00 — Foundations](../00-foundations/README.en.md).

## Real-World Use Cases

- **Flat control flow and safe batch mutation (`control-flow`):** business rule engines using expressionless `switch`, infrastructure client initialization free of `:=` variable shadowing, in-place batch updates via `for i := range`, and clean exits from `for-select` worker loops with loop labels.
- **Safe multilingual text handling (`strings-runes-utf8`):** enforcing Unicode character (`rune`) limits, truncating text on valid UTF-8 boundaries without corrupting accents or emoji, and detaching short IDs via `strings.Clone` without pinning multi-megabyte buffers on the heap.
- **Decoupling via minimal consumer contracts (`interfaces`):** defining narrow consumer-owned ports (HTTP handlers -> repositories/external gateways), probing optional capabilities (`http.Flusher`) safely with `comma-ok`, and preventing panics caused by typed-`nil` pointers in error returns.

## Architectural Thinking

In Go, interfaces are satisfied **implicitly**. This inverts traditional dependency design: the consumer package defines a small interface (1 to 3 methods) describing only what it needs, rather than depending on a wide interface exported by the provider (*interface pollution*). Combining small consumer-side contracts with explicit `nil` returns avoids unnecessary coupling and runtime panics.

## Running and Testing

From the repository root:

```powershell
go run ./01-go-language/control-flow
go run ./01-go-language/strings-runes-utf8
go run ./01-go-language/interfaces
go test -cover ./01-go-language/...
```

## External Dependencies and Fakes

- **External dependencies:** None.
- **Fakes required:** Not applicable (this section teaches the interface mechanics used to build deterministic fakes across the rest of the repository).

## Related Sections and References

- Related to: [02 — Data Structures and Memory](../02-data-structures-memory/README.en.md), [03 — Types, Functions, and Errors](../03-types-functions-errors/README.en.md), and [11 — Web Development](../11-web-development/README.en.md).
- **Bibliography:** [Book 01 — *Learning Go*](../references/books.en.md) (Ch. 02, 03, 04, and 07); [Book 06 — *100 Go Mistakes*](../references/books.en.md) (Ch. 01, 03, 04, and 06); [Book 07 — *Cloud Native Go*](../references/books.en.md) (Ch. 2 and 3).
