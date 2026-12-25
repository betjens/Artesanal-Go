# Defined Types, Error Wrapping, and Structured Errors (`typed-errors`)

> 🌐 **Language / Idioma:** [Español](README.md) | **English**

## 1. Definition and Why It Exists

Treating errors as explicit values makes it possible to build rich diagnostic chains without losing programmatic identity of the root cause. Go structures error design around three complementary building blocks:
- **Sentinel errors (`errors.New`):** package-level value constants signaling a specific condition (`ErrInvalidAge`, `ErrEmptyName`).
- **Custom error types (`*ValidationError`):** structs attaching structured metadata (`Field`) while implementing `Unwrap() error`.
- **Single and multi-error wrapping (`fmt.Errorf("%w")` and `errors.Join`):** wrap one or multiple causes into an error tree inspectable via **`errors.Is`** and **`errors.As`**.

## 2. Mental Model and How It Works

In [main.go](main.go):
1. `NewAge(-1)` returns `&ValidationError{Field: "age", Err: ErrInvalidAge}`. Thanks to `Unwrap()`, callers can both check `errors.Is(err, ErrInvalidAge)` and extract the exact offending field via `var v *ValidationError; errors.As(err, &v)`.
2. `NewProfile` aggregates all input validation failures with `errors.Join(errs...)` and adds operation context via `fmt.Errorf("create profile: %w", ...)`: a single call reports every invalid field to the caller while preserving `errors.Is` compatibility across all joined branches.
3. `exportProfile` uses a **named return value `(err error)`** combined with `defer func() { err = errors.Join(err, wc.Close()) }()` to guarantee that a buffer-flush error during `Close()` is never silently discarded.

## 3. Real-World Use Cases

- **Defined domain types against primitive obsession (`Age`, `AccountID`, `Cents`):** compile-time safe domain signatures preventing callers from accidentally swapping a `userID` with an `orderID` or mixing cents with floating-point dollars.
- **Sentinel errors inspected via `errors.Is`:** deterministic transport mapping (`ErrNotFound` -> HTTP `404`, `ErrConflict` -> HTTP `409`) even after intermediate service layers wrap causes with `fmt.Errorf("repo: %w", err)`.
- **Structured custom errors inspected via `errors.As` (`*ValidationError`):** extracting the exact offending field name, domain reason code, or `Retry-After` duration to render RFC 7807 (*Problem Details*) responses in REST/gRPC gateways.
- **Multi-error aggregation (`errors.Join`) and verified deferred `Close()`:** reporting every invalid payload field in a single API round-trip, and joining write errors with `wc.Close()` in file/object-store exporters so buffer-flush failures are never lost silently.

## 4. Architectural Thinking and Trade-offs

- **`%w` (wrap) vs `%v` (opaque format):** use `%w` when the underlying cause is part of the contract your caller is entitled to inspect; use `%v` when you want to **hide implementation details** (e.g., preventing callers from coupling to internal database driver error types).
- **Handle an error once:** either log and handle an error at your layer, or wrap it with context and return it upward; doing `log.Printf(err)` **and also** `return err` at every layer floods logs with noisy duplicate entries for a single failure.

## 5. Bad vs Good

```go
// BAD 1: comparing errors with `==` or a direct type assertion `err.(*ValidationError)`
// (both break as soon as any intermediate layer adds context with fmt.Errorf("%w", err)).
if err == ErrInvalidAge {} // False once wrapped!

// BAD 2: `defer wc.Close()` silently discarding close errors after writing data.

// GOOD: always inspect the error tree with errors.Is / errors.As, and join Close() errors.
var valErr *ValidationError
if errors.As(err, &valErr) {
    // Safe access to valErr.Field even across multiple wrapping levels.
}
```

### Common Mistakes
- Returning `var err *ValidationError` (a typed `nil`) as an `error`: always return an explicit untyped `nil` when no failure occurred.
- Logging and re-returning the same error across three consecutive layers (*double error handling*).

## 6. When to Use / When to Avoid

- **Use sentinel errors + `errors.Is`:** when callers need to branch control flow on a fixed condition (e.g., `errNotFound` -> HTTP `404`).
- **Use custom structs + `errors.As`:** when callers need dynamic failure metadata (invalid field name, retry-after duration, corrupted byte offset).

## 7. Running and Testing

From the repository root:

```powershell
go run ./03-types-functions-errors/typed-errors
go test -v -cover ./03-types-functions-errors/typed-errors
```

Expected output:

```text
profile=Ada adult=true
```

## 8. Related Topics and Bibliographic References

- **Prerequisite:** [Interfaces](../../01-go-language/interfaces/README.en.md).
- **Next step:** [Functions, Closures, and `defer`](../functions-closures-defer/README.en.md) and [Generics](../generics/README.en.md).
- **Reference books ([catalog](../../references/books.en.md)):**
  - **Book 01 — *Learning Go***: Ch. 09 (*Sentinel errors, Custom errors, Error wrapping, Multiple error wrapping, `errors.Is`, `errors.As`, Error handling with `defer`*).
  - **Book 06 — *100 Go Mistakes***: Ch. 06 (*#49 Wrapping errors, #50 Checking an error type inaccurately, #51 Checking an error value inaccurately, #52 Handling an error twice, #54 Not handling defer errors*).
