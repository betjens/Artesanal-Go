# Tooling, `embed.FS`, and Build Tags (`tooling-embed-tags`)

> 🌐 **Language / Idioma:** [Español](README.md) | **English**

## 1. Definition and Why It Exists

Shipping a Go application alongside loose folders of templates, SQL migrations, or static assets introduces operational failures whenever the binary is started from a different working directory. Go solves this directly in the compiler toolchain through:
- **`//go:embed` (`embed.FS`):** bundles static files into the binary at compile time and exposes them behind the standard `io/fs.FS` interface.
- **Build tags (`//go:build`):** select which `.go` files participate in compilation based on OS, CPU architecture, or custom tags (`-tags=minimal`).
- **`runtime/debug.ReadBuildInfo`:** allows inspecting at runtime the Go toolchain version, module path, and build settings baked into the binary.

## 2. Mental Model and How It Works

In [main.go](main.go), [edition_standard.go](edition_standard.go), and [edition_minimal.go](edition_minimal.go):
1. `//go:embed assets/banner.txt` populates `embeddedAssets` during `go build` (read-only, stored inside the executable image).
2. `loadBanner(filesystem fs.FS)` accepts the `fs.FS` abstraction rather than a concrete `embed.FS`, making it trivial to inject `testing/fstest.MapFS` in [main_test.go](main_test.go) to simulate missing files or alternate content without touching disk.
3. `//go:build !minimal` and `//go:build minimal` are mutually exclusive: exactly one implementation of `editionName()` compiles into each binary.

## 3. Real-World Use Cases

- **Embedded assets decoupled via `io/fs.FS` (`//go:embed`):** bundling `.sql` migrations, `html/template` views, or OpenAPI specs inside a single `FROM scratch` binary while injecting `testing/fstest.MapFS` in unit tests to simulate missing or malformed files without disk I/O.
- **Compile-time variant selection (`//go:build`):** isolating OS-specific kernel adapters (Linux vs Windows syscalls), lightweight binary editions (`-tags=minimal` for edge/CLI builds), or `-tags=integration` test suites requiring live infrastructure.
- **Production binary provenance (`debug.ReadBuildInfo`):** surfacing the exact Go toolchain version, build flags, and VCS revision in diagnostic endpoints (`/healthz`, `/version`) and startup observability metadata.

## 4. Architectural Thinking and Trade-offs

- **`embed.FS` increases binary size and is immutable:** ideal for templates, internal CA public certificates, or small SQL schemas; unsuitable for multi-hundred-megabyte media blobs or secret configuration (never embed `.env` files or private keys with `//go:embed`!).
- **Restraint with Build Tags:** overusing conditional build tags multiplies build permutations that go uncompiled during normal development. Keep `//go:build` file surfaces minimal and verify all supported tag combinations in CI.

## 5. Bad vs Good

```go
// BAD 1: opening relative paths against the current working directory, or leaving a space in `// go:embed`.
// (A space between `//` and `go:embed` turns the directive into a silently ignored comment; `go vet` warns about it).
raw, err := os.ReadFile("assets/banner.txt") // Fails whenever the binary is invoked from another directory.

// BAD 2: coupling the function signature to concrete `embed.FS` instead of `fs.FS`.
func loadBad(e embed.FS) (string, error) // Prevents testing error paths with fstest.MapFS.

// GOOD: `//go:embed` directive with no space, and a consumer accepting `fs.FS`.
func loadBanner(filesystem fs.FS) (string, error)
```

### Common Mistakes
- Forgetting the mandatory blank line after `//go:build ...` (without an empty line before `package`, the directive is parsed as a package doc comment).
- Trying to embed paths containing `..` outside the Go package directory (disallowed by the compiler for security).

## 6. When to Use / When to Avoid

- **Use `embed.FS`:** for static assets versioned alongside code whose lifecycle matches the binary's lifecycle.
- **Use `//go:build`:** for OS-level isolation or opt-in external integration suites.
- **Avoid:** using build tags for business feature flags that must be toggled dynamically per environment (see [14 — Observable Service](../../14-observability/observable-api/README.en.md)).

## 7. Running and Testing

From the repository root:

```powershell
go run ./00-foundations/tooling-embed-tags
go run -tags minimal ./00-foundations/tooling-embed-tags
go test -v -cover ./00-foundations/tooling-embed-tags
go test -tags minimal ./00-foundations/tooling-embed-tags
```

Representative output:

```text
banner: Artesanal Go — recurso embebido en tiempo de compilacion | edition: standard | toolchain: go1.27.5
```

## 8. Related Topics and Bibliographic References

- **Prerequisite:** [First Go Program](../first-program/README.en.md).
- **Next step:** [15 — Configuration and Deployment](../../15-configuration-deployment/README.en.md).
- **Reference books ([catalog](../../references/books.en.md)):**
  - **Book 01 — *Learning Go***: Ch. 01 (*Build tags, Embedding files with `embed`*), Ch. 11 (*Build information*), and Ch. 15 (*Build tags in tests*).
  - **Book 06 — *100 Go Mistakes***: Ch. 10 (*Test categorization & Build tags*).
  - **Book 08 — *Let's Go***: Ch. 12 (*Embedded files*).
