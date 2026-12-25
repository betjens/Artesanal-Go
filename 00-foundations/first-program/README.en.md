# First Go Program (`first-program`)

> 🌐 **Language / Idioma:** [Español](README.md) | **English**

## 1. Definition and Why It Exists

Every executable binary in Go begins in a package declared as `package main` containing a `func main()` function with no arguments and no return values. This single entry point removes ambiguity about where a process starts and allows `go build` / `go run` to produce a self-contained native binary within a module (`go.mod`).

## 2. Mental Model and How It Works

- **`package main` vs library packages:** any package name other than `main` compiles as a reusable library; only `package main` produces an executable binary.
- **Separating bootstrap from logic:** in [main.go](main.go), the `greeting()` function encapsulates the verifiable rule while `main()` simply writes to standard output (`fmt.Println`), allowing `go test` to verify logic without spawning subprocesses.
- **Process termination:** when `main()` returns, the process exits immediately (without waiting for unsynchronized background goroutines).

## 3. Real-World Use Cases

- **Multi-binary entry points (`package main`):** structuring `cmd/api/main.go`, `cmd/worker/main.go`, and `cmd/migrator/main.go` inside a single Go module that shares domain packages under `internal/`.
- **Separating bootstrap I/O from testable execution:** delegating from `main()` to pure functions or a `run(ctx, stdout, env) error` entry helper so `go test` verifies startup behavior in memory without spawning subprocesses.
- **Clean process exit without premature `os.Exit`:** returning normally from `main()` after draining HTTP connections or log buffers so every registered `defer` cleanup runs before process termination.

## 4. Architectural Thinking and Trade-offs

`main` is the **Composition Root**: it knows about concrete implementations (flags, environment variables, ports, repositories), while no other package in the system depends on `main`. Keeping `main` thin prevents coupling domain rules to `os.Stdout`, `os.Exit`, or environment variables.

## 5. Bad vs Good

```go
// BAD: coupling the rule directly to main() and os.Exit prevents testing it in memory.
func main() {
    fmt.Println("Hola, Go")
    os.Exit(0) // Furthermore, os.Exit prevents registered defer functions from running.
}

// GOOD: extract pure functions or a testable run() error function callable from tests.
func greeting() string { return "Hola, Go" }
func main()            { fmt.Println(greeting()) }
```

### Common Mistakes
- Naming the file `main.go` while declaring `package app`: `go run` will refuse to execute it because the package name—not the filename—determines whether it builds an executable.
- Calling `os.Exit` or `log.Fatal` inside business logic instead of returning an `error` up to `main`.

## 6. When to Use / When to Avoid

- **Use it:** for every deployable binary or self-contained runnable example.
- **Avoid it:** for code shared across services; shared code belongs in importable packages (or under `internal/` when it must not be exposed outside the module).

## 7. Running and Testing

From the repository root:

```powershell
go run ./00-foundations/first-program
go test -v ./00-foundations/first-program
```

Expected `go run` output:

```text
Hola, Go
```

## 8. Related Topics and Bibliographic References

- **Next step:** [Control Flow](../../01-go-language/control-flow/README.en.md) and [Testing and Quality Workflow](../../05-testing-quality/quality-workflow/README.en.md).
- **Reference books ([catalog](../../references/books.en.md)):**
  - **Book 01 — *Learning Go***: Ch. 01 (*Go Environment & Tooling*) and Ch. 10 (*Modules, Packages & Dependencies*).
  - **Book 06 — *100 Go Mistakes***: Ch. 01 (*Project organization*).
