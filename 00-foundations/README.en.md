# 00 — Foundations (`00-foundations`)

> 🌐 **Language / Idioma:** [Español](README.md) | **English**

## Learning Objective

Understand how a Go module is organized, how a reproducible `main` package is compiled and executed, how to embed static assets with `embed.FS`, how to isolate build variants with *build tags*, and how to inspect binary metadata at runtime.

## Concepts and Recommended Order

| Order | Concept | Level | Status |
|---|---|---|---|
| 1 | [First Go Program](first-program/README.en.md) | Foundations | Implemented and tested |
| 2 | [Tooling, `embed.FS`, and Build Tags](tooling-embed-tags/README.en.md) | Deep Dive | Implemented and tested |

## Prerequisites

- Go `1.27` installed and verified with `go version`.
- Initial reading of the [root README](../README.en.md).

## Real-World Use Cases

- **Composition root (`package main`):** entry points under `cmd/<service>/main.go` for HTTP daemons, CLI tools, and queue workers that wire configuration and dependencies without mixing in domain logic.
- **Static asset bundling (`embed.FS` + `io/fs.FS`):** shipping `.sql` migrations, HTML templates, and OpenAPI schemas inside a single immutable binary deployable in `FROM scratch` or `distroless` containers.
- **Build variants (`//go:build`):** isolating OS-specific adapters (Linux vs Windows), stripped-down editions (`-tags=minimal`), or heavy integration test suites without polluting the default binary.
- **Runtime build metadata (`runtime/debug.ReadBuildInfo`):** automatically surfacing the Go toolchain version, module path, and VCS commit hash in `/version` endpoints or startup telemetry attributes.

## Architectural Thinking

The `main` package should act strictly as a **Composition Root**: it reads environment configuration, instantiates concrete adapters (such as an `embed.FS` passed behind the `io/fs.FS` interface), injects dependencies into internal packages, and handles shutdown signals. Placing business logic directly inside `main` or opening files through fragile relative paths makes both code reuse and in-memory testing with `testing/fstest.MapFS` significantly harder.

## Running and Testing

From the repository root:

```powershell
go run ./00-foundations/first-program
go run ./00-foundations/tooling-embed-tags
go run -tags minimal ./00-foundations/tooling-embed-tags
go test -cover ./00-foundations/...
go test -tags minimal ./00-foundations/tooling-embed-tags
```

## External Dependencies and Fakes

- **External dependencies:** None (100% standard library).
- **Fakes used:** `testing/fstest.MapFS` in `tooling-embed-tags` to test file reads and missing-file paths in memory without touching disk.

## Related Sections and References

- Next step: [01 — Go Language](../01-go-language/README.en.md) and [05 — Testing and Quality](../05-testing-quality/README.en.md).
- **Bibliography:** [Book 01 — *Learning Go*](../references/books.en.md) (Ch. 01, 10, 11, and 15); [Book 06 — *100 Go Mistakes*](../references/books.en.md) (Ch. 01 and Ch. 10); [Book 08 — *Let's Go*](../references/books.en.md) (Ch. 12).
