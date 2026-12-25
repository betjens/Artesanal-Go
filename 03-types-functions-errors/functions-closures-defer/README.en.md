# Functions, Closures, Functional Options, and `defer`/`recover` (`functions-closures-defer`)

> 🌐 **Language / Idioma:** [Español](README.md) | **English**

## 1. Definition and Why It Exists

Functions in Go are **first-class values**: they can be passed as parameters, returned from other functions, capture variables from their lexical environment (**closures**), and accept variadic arguments (`...T`). Combined with **`defer`** (deterministic cleanup on function exit) and **`recover`** (confining a `panic` at subsystem boundaries), they enable extensible APIs and robust resource lifecycle management.

## 2. Mental Model and How It Works

In [main.go](main.go):
1. ***Functional Options* pattern (`NewClientConfig`, `WithTimeout`, `WithMaxRetries`):**
   - Go has neither optional parameters nor constructor overloading. Returning closures of `type Option func(*ClientConfig) error` lets you provide **safe defaults** (`NewClientConfig()`), add new options later without breaking existing call sites, and **validate every option** at construction time.
2. **Exact `defer` evaluation rules (`traceStatusBad` vs `traceStatus`):**
   - Calls registered with `defer` run in **LIFO** order (last-in, first-out).
   - **Arguments passed directly to the deferred function are evaluated eagerly on the `defer` line**, not when the enclosing function returns (`traceStatusBad` captures `"started"`). Wrapping the call in a zero-argument closure `defer func() { ... }()` reads the variable by reference upon exit (`"completed"`).
3. **Avoiding direct `defer` inside loops (`processBatchWithScopedDefer`):** a `defer` executes only when **the enclosing function** returns, not when a `for` loop iteration `{}` ends. Opening 10,000 files in a `for` loop with a direct `defer f.Close()` keeps all 10,000 file descriptors open simultaneously until the outer function exits. Extracting a per-item helper function guarantees immediate release on every iteration.
4. **Confining `panic` with `recover` (`runSafely`):** `recover()` only works when called directly inside a deferred function (`defer func()`) and prevents an accidental `panic` inside a handler or callback from crashing the entire server process, translating it into an `error` at the boundary.

## 3. Real-World Use Cases

- **Evolvable constructors with *Functional Options* (`WithTimeout`, `WithMaxRetries`):** internal HTTP/gRPC SDK clients, worker pools, and servers providing safe defaults, validating invariants at startup, and adding new knobs without breaking existing callers.
- **Deferred closures for telemetry and transactions (`defer func() { ... }()`):** recording final request outcome and elapsed latency upon function exit, or conditionally running `tx.Rollback()` by inspecting the final named `err` rather than eagerly capturing initial values.
- **Helper-scoped `defer` inside batch loops:** batch importers opening thousands of local files or `http.Response.Body` streams, releasing each descriptor immediately per item instead of exhausting OS `ulimit` file-descriptor quotas.
- **`recover()` crash bulkheads at transport and worker edges:** HTTP `recoverPanic` middlewares and queue consumers translating an unexpected `panic` inside a single faulty request or job into a logged `500` failure without crashing the entire pod.

## 4. Architectural Thinking and Trade-offs

- **Functional Options vs Config Struct:** for simple internal types with 2 or 3 fields and no tricky zero-value invariants, a plain `Config` struct is simpler and easier to read. Reserve *Functional Options* for reusable public APIs where distinguishing "unspecified" from "intentionally zero" (e.g., `WithMaxRetries(0)`) and preserving backward compatibility matter.
- **`panic`/`recover` is NOT `try/catch`:** never use `panic` for normal control flow across package boundaries; `recover` exists strictly as a defensive bulkhead at goroutine or transport edges (just as `net/http` isolates per-connection panics).

## 5. Bad vs Good

```go
// BAD 1: opening resources inside a loop while registering `defer` on the outer function.
for _, path := range thousandFiles {
    f, _ := os.Open(path)
    defer f.Close() // No file is closed until the entire enclosing function returns!
}

// BAD 2: assuming `defer log(status)` will evaluate `status` when the function finishes.

// GOOD: wrap each loop iteration in its own helper function, and use a closure `defer func() { ... }()`.
```

### Common Mistakes
- Calling `recover()` outside a `defer` function (it always returns `nil` and does not stop the unwinding `panic`).
- Failing to guard against `Option == nil` when callers conditionally pass nil option values.

## 6. When to Use / When to Avoid

- **Use `defer`:** immediately after successfully acquiring any resource (`Mutex.Lock`, `os.Open`, `sql.Tx`, `resp.Body`).
- **Avoid:** deeply nested closures when a small struct with explicit fields and methods makes captured state clearer.

## 7. Running and Testing

From the repository root:

```powershell
go run ./03-types-functions-errors/functions-closures-defer
go test -v -cover ./03-types-functions-errors/functions-closures-defer
```

Expected output:

```text
timeout=2s retries=3 final-status=completed
```

## 8. Related Topics and Bibliographic References

- **Prerequisite:** [Defined Types and Error Wrapping](../typed-errors/README.en.md).
- **Next step:** [Generics](../generics/README.en.md) and [Reflection and `unsafe`](../reflection-unsafe-notes/README.en.md).
- **Reference books ([catalog](../../references/books.en.md)):**
  - **Book 01 — *Learning Go***: Ch. 05 (*Variadic functions, Closures, Simulating optional parameters, `defer`*) and Ch. 09 (*Panic and Recover*).
  - **Book 06 — *100 Go Mistakes***: Ch. 01 (*#11 Not using the functional options pattern*), Ch. 03 (*#35 Using `defer` inside a loop*), Ch. 05 (*#47 Ignoring how `defer` arguments and receivers are evaluated*), and Ch. 06 (*#48 Panicking*).
