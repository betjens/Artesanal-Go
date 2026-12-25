# Interfaces, Composition, and the `nil` Trap (`interfaces`)

> 🌐 **Language / Idioma:** [Español](README.md) | **English**

## 1. Definition and Why It Exists

An interface in Go describes a method set satisfied through **implicit structural typing**. Beyond decoupling consumer packages from concrete implementations, Go lets you compose small interfaces into larger contracts (`NamedShape`) and inspect optional capabilities at runtime using safe comma-ok type assertions (`value, ok := x.(T)`).

## 2. Mental Model and How It Works

Internally, every interface value consists of **two runtime words**: `(itab / concrete type, data pointer)`.
- **An interface value is `== nil` if and only if BOTH fields (`type` and `data`) are `nil`.**
- In [main.go](main.go), `makeShapeTypedNilBad(false)` returns `var rect *Rectangle = nil` converted to `Measurable`. The resulting interface holds `(type = *Rectangle, data = nil)`, so **`bad == nil` evaluates to `false`**—and if the caller relies on `if shape != nil { shape.Area() }`, calling `Area()` panics when dereferencing the `nil` pointer.
- `makeShape(false)` returns an explicit untyped `nil` (`(nil, nil)`), which properly satisfies `good == nil`.
- `describe(shape)` uses the safe two-value form `named, ok := shape.(Named)` to probe for optional capabilities without risking a panic.

## 3. Real-World Use Cases

- **Minimal consumer-defined ports:** HTTP handlers or application services declaring a local 1–2 method interface (`noteStore`, `paymentAuthorizer`) to swap seamlessly between live Postgres/gateway adapters in production and deterministic in-memory fakes under `go test`.
- **Granular contract composition:** combining single-purpose interfaces (`io.Reader` + `io.Closer` -> `io.ReadCloser`, or `Measurable` + `Named` -> `NamedShape`) so every function requests only the exact method subset it invokes.
- **Safe optional capability probing (`comma-ok`):** HTTP middlewares and I/O pipelines checking `flusher, ok := w.(http.Flusher)` or `writerTo, ok := r.(io.WriterTo)` to enable SSE streaming or zero-copy transfers without panicking on wrapped decorators.
- **Avoiding the typed-`nil` trap:** validators and domain gateways returning an explicit untyped `nil` rather than a `nil` `*ValidationError` pointer, preventing upstream error middlewares from treating successful calls as `err != nil` failures.

## 4. Architectural Thinking and Trade-offs

- **Composition over monolithic interfaces:** assembling contracts from single-method building blocks (`Measurable` + `Named` -> `NamedShape`) allows each function to request the smallest subset of behavior it actually uses.
- **Never return a potentially `nil` concrete error or entity pointer stored in a typed variable that implicitly converts to an interface (`error` or a domain interface):** always return a literal `nil` explicitly.

## 5. Bad vs Good

```go
// BAD 1: returning a typed nil pointer wrapped in an interface (e.g., `error` or `Measurable`).
func makeShapeTypedNilBad(valid bool) Measurable {
    var rect *Rectangle
    if valid {
        rect = &Rectangle{Width: 2, Height: 2}
    }
    return rect // When !valid, returns (*Rectangle, nil) != nil -> fatal trap for callers.
}

// BAD 2: single-value type assertion `n := shape.(Named)` -> panics if shape does not implement Named.

// GOOD: return literal `nil` explicitly and always use `named, ok := shape.(Named)`.
```

### Common Mistakes
- Defining huge interfaces in the producer package before any real consumer exists (*interface pollution*).
- Returning `var customErr *MyError` at the end of a function returning `error`: even when no failure occurred, callers will see `err != nil` evaluate to `true`.

## 6. When to Use / When to Avoid

- **Use it:** at subsystem boundaries, I/O seams, and extension points with more than one implementation (production + fake).
- **Avoid it:** do not overuse `any` (`interface{}`) and sacrifice static type safety when a concrete type or a constrained generic function ([Generics](../../03-types-functions-errors/generics/README.en.md)) expresses the contract better.

## 7. Running and Testing

From the repository root:

```powershell
go run ./01-go-language/interfaces
go test -v -cover ./01-go-language/interfaces
```

Expected output:

```text
area: 12
describe: rectangle=12
```

## 8. Related Topics and Bibliographic References

- **Prerequisite:** [Control Flow](../control-flow/README.en.md).
- **Next step:** [Pointers, Structs, and Embedding](../../02-data-structures-memory/pointers-structs-embedding/README.en.md) and [Generics](../../03-types-functions-errors/generics/README.en.md).
- **Reference books ([catalog](../../references/books.en.md)):**
  - **Book 01 — *Learning Go***: Ch. 07 (*Implicit interfaces, Interface composition, Interfaces and nil, Type assertions*).
  - **Book 06 — *100 Go Mistakes***: Ch. 01 (*#5 Interface pollution, #6 Interface on the producer side, #7 Returning interfaces*) and Ch. 06 (*Returning a typed nil error*).
