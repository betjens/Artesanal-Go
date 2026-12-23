# 05 — Testing and Quality (`05-testing-quality`)

> 🌐 **Language / Idioma:** [Español](README.md) | **English**

## Learning Objective

Build a fast, deterministic verification safety net using solely Go's standard `testing` and `net/http/httptest` packages: table-driven unit tests, subtests, in-memory HTTP handler tests, property-based fuzzing, microbenchmarks, and static analysis.

## Concepts and Recommended Order

| Order | Concept | Level | Status |
|---|---|---|---|
| 1 | [Testing and Quality Workflow](quality-workflow/README.en.md) | Foundations / Deep Dive | Implemented and tested |
| 2 | [In-Memory HTTP Testing](http-testing/README.en.md) | Deep Dive | Implemented and tested |

## Prerequisites

- [01 — Go Language](../01-go-language/README.en.md) and [03 — Types, Functions, and Errors](../03-types-functions-errors/README.en.md).

## Use Cases

- Exhaustive validation of parsers, normalizers, and domain rules through edge-case tables and coverage-guided fuzzing.
- Fast integration checks of HTTP routing, middleware chains, status codes, and payload serialization without binding real TCP ports or depending on OS networking.

## Architectural Thinking

Testability is a direct indicator of architectural decoupling. Separating pure domain rules from HTTP transport adapters and relying on small consumer-defined interfaces lets you verify 95% of behaviors in milliseconds using `httptest.NewRecorder` and deterministic fakes, reserving full-process tests for final wiring validation.

## Running and Testing

From the repository root:

```powershell
go test -cover ./05-testing-quality/...
go test -run '^$' -fuzz FuzzNormalizeLabel -fuzztime 2s ./05-testing-quality/quality-workflow
go test -run '^$' -bench . -benchmem ./05-testing-quality/quality-workflow
```

## External Dependencies and Fakes

- **External dependencies:** None (uses standard library `testing` and `net/http/httptest`).
- **Fakes required:** `httptest.ResponseRecorder` acts as a controlled in-memory HTTP response sink.

## Related Sections and References

- Related to: [06 — Performance](../06-performance/README.en.md), [11 — Web Development](../11-web-development/README.en.md), and [15 — Configuration and Deployment](../15-configuration-deployment/README.en.md).
- **Bibliography:** [Book 01 — *Learning Go*](../references/books.en.md) (Ch. 11 and 15); [Book 04 — *Efficient Go*](../references/books.en.md) (Ch. 06 and 07); [Book 06 — *100 Go Mistakes*](../references/books.en.md) (Ch. 10); [Book 08 — *Let's Go*](../references/books.en.md) (Ch. 13).
