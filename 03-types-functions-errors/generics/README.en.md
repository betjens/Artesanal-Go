# Generics, Constraints, and Type Sets (`generics`)

> 🌐 **Language / Idioma:** [Español](README.md) | **English**

## 1. Definition and Why It Exists

Prior to Go 1.18, reusing a data structure (such as a set, stack, or cache) or a collection algorithm (`Filter`, `Min`, `Sum`) forced a choice among three poor options: duplicating code for every concrete type, falling back to `any` and losing compile-time type safety (plus boxing overhead and type assertions), or resorting to slow `reflect` calls. **Type parameters (*Generics*)** allow functions and types to be parameterized and statically verified through **type constraint interfaces**.

## 2. Mental Model and How It Works

In [main.go](main.go):
1. **Type sets and the `~T` underlying-type operator (`Number` and `SumNumbers`):**
   - A constraint interface `type Number interface { ~int | ~int64 | ~float64 }` defines a **type set** supporting the `+` operator.
   - The `~` tilde prefix includes every defined type whose underlying representation matches that primitive type, allowing `[]Cents` (`type Cents int64`) to be passed directly to `SumNumbers(prices)` with **automatic type inference** (without writing `SumNumbers[Cents](prices)`).
2. **Predeclared constraints `any` and `comparable`:**
   - `Filter[T any]` works for every type because it neither compares nor operates directly on `T`, delegating instead to `predicate func(T) bool`.
   - `Set[T comparable]` requires `comparable` because Go `map[T]struct{}` keys must support `==` and `!=`.

## 3. Real-World Use Cases

- **Numeric aggregations using `~T` underlying-type sets (`~int64 | ~float64`):** billing, quota, and telemetry calculators summing or comparing strongly typed domain units (`Cents`, `BasisPoints`, `Milliseconds`) directly without boilerplate casts or per-primitive code duplication.
- **Type-safe `comparable` containers (`Set[T]`, `Cache[K, V]`):** in-memory deduplication of `OrderID`s, tenant keys, or RBAC permission tags verified at compile time, avoiding `any` boxing overhead and panic-prone type assertions.
- **Typed slice pipelines and batching (`Filter[T any]`):** filtering, chunking, and paginated envelope wrapping across typed DTO or event slices while preserving the exact concrete element type on return.

## 4. Architectural Thinking and Trade-offs

- **Behavioral interfaces vs Generics:**
  - If you only need to invoke a **method** on an argument (e.g., `Read([]byte)` on an `io.Reader`), **use an ordinary interface, NOT a generic type parameter** (`func readAll(r io.Reader)` is simpler, clearer, and avoids extra stenciled code compared to `func readAll[R io.Reader](r R)`).
  - Use Generics for **container data structures**, functions applying built-in operators (`+`, `<`, `==`) across primitive/defined types, or signatures linking the exact input type to the return type (`Filter([]T) []T`).
- **Performance (*Efficient Go Ch. 02*):** Go implements generics via *GCShape stenciling* with runtime dictionaries: it eliminates `reflect` overhead, though instantiating generics with interface or pointer shapes can still incur dynamic indirection, so latency-critical paths should always be measured with benchmarks.

## 5. Bad vs Good

```go
// BAD 1: parameterizing with generics when a plain interface already suffices ("generic pollution").
func ReadHeaderBad[R io.Reader](r R) ([]byte, error) // Unnecessary complexity over `r io.Reader`.

// BAD 2: omitting `~` in numeric constraints (`int | int64`), rejecting domain types like `Cents` or `Age`.

// GOOD: plain interface for method polymorphism; `~` in type sets for families of value types.
type Number interface {
    ~int | ~int64 | ~float64
}
```

### Common Mistakes
- Introducing type parameters before having at least two or three concrete use cases (*premature abstraction*).
- Attempting to declare new type parameters on a method that are not declared on the receiver struct (`func (s *Service) Run[T any]()` is disallowed in Go; write a package-level function `func Run[T any](s *Service)` instead).

## 6. When to Use / When to Avoid

- **Use it:** for in-memory data containers, slice/map/channel utilities, and numeric algorithms shared across defined domain types.
- **Avoid it:** as a replacement for domain interfaces (`noteStore`, `emailSender`) or to build Java/C++-style abstract type hierarchies.

## 7. Running and Testing

From the repository root:

```powershell
go run ./03-types-functions-errors/generics
go test -v -cover ./03-types-functions-errors/generics
```

Expected output:

```text
total=900 expensive=[250 500] unique-tags=2
```

## 8. Related Topics and Bibliographic References

- **Prerequisite:** [Interfaces](../../01-go-language/interfaces/README.en.md) and [Defined Types and Errors](../typed-errors/README.en.md).
- **Next step:** [Reflection, `unsafe`, and `cgo` Notes](../reflection-unsafe-notes/README.en.md).
- **Reference books ([catalog](../../references/books.en.md)):**
  - **Book 01 — *Learning Go***: Ch. 08 (*Generics: type parameters, constraints, type sets, `~` type terms, `comparable`, idiomatic generics*).
  - **Book 06 — *100 Go Mistakes***: Ch. 01 (*#9 Being confused about when to use generics*).
  - **Book 04 — *Efficient Go***: Ch. 02 (*Generics and performance*).
