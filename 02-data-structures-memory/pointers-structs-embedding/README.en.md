# Pointers, Receivers, `iota`, and Struct Embedding (`pointers-structs-embedding`)

> 🌐 **Language / Idioma:** [Español](README.md) | **English**

## 1. Definition and Why It Exists

Go replaces class inheritance with **methods on explicit receivers (value or pointer)**, **lightweight `iota` enumerations**, and **composition via *struct embedding***. Understanding exact method-promotion rules and `nil`-receiver behavior lets you design expressive types without leaking internal implementation details into your public API.

## 2. Mental Model and How It Works

In [main.go](main.go):
1. **Value vs pointer receivers and `nil` receivers (`*IntNode.Sum`):**
   - In Go, a method is simply a function whose implicit first argument is the receiver: `(*IntNode).Sum(node)`.
   - Unlike languages that throw a `NullPointerException` before entering the method body, Go **allows invoking a pointer-receiver method on a `nil` pointer**, passing `nil` as the receiver argument. That makes recursive structures like `IntNode` remarkably clean (`if node == nil { return 0 }`).
2. **Zero-value-safe `iota` enumerations (`Role`):** reserving `0` (initial `iota`) for a sentinel `RoleUnknown` state ensures an uninitialized struct (`var user struct{ Role Role }`) **never accidentally defaults to a privileged role like `RoleAdmin`** due to Go's zero value.
3. **Intentional Composition vs the Embedding Trap (`SafeVault`):**
   - By embedding `AuditMeta` anonymously (without a field name), its fields and methods (`vault.Attribution()`) are automatically promoted onto `SafeVault`.
   - Conversely, `mu sync.Mutex` is declared as a **named unexported field**, never embedded. Embedding an anonymous `sync.Mutex` inside `SafeVault` would promote `vault.Lock()` and `vault.Unlock()` straight into the package's exported public API.

## 3. Real-World Use Cases

- **`nil`-tolerant pointer receivers:** AST filter/expression trees or optional policy pointers (`*QuotaPolicy`) whose read methods return safe defaults on a `nil` receiver, eliminating repetitive `if policy != nil` guards across callers.
- **Zero-value-safe `iota` enumerations (`Unknown = 0`):** modeling authorization roles (`RoleUnknown`, `RoleReader`, `RoleAdmin`) or payment states so partially populated JSON/Protobuf structs never accidentally default to admin privileges or approved charges.
- **Composition and interface decoration via *struct embedding*:** promoting shared audit fields (`AuditMeta`) across domain entities or wrapping `http.ResponseWriter` inside a `statusWriter` decorator to capture HTTP status codes in middleware (as in [observable-api](../../14-observability/observable-api/README.en.md)).
- **Private field encapsulation over accidental embedding:** keeping `mu sync.Mutex` or `*sql.DB` handles as unexported named fields inside thread-safe caches and vaults so external callers cannot invoke `.Lock()` and deadlock the service.

## 4. Architectural Thinking and Trade-offs

- **Receiver consistency:** if **any** method on a type requires a pointer receiver (`*T`, because it mutates state or the struct holds a `sync.Mutex`), the idiomatic convention is to use `*T` receivers across all methods of that type so its *method set* stays consistent when satisfying interfaces (remember: `*T`'s method set includes methods on both `T` and `*T`, whereas a value `T` does not satisfy interfaces requiring `*T` methods).
- **Embedding is neither inheritance nor subtype polymorphism:** even though `SafeVault` embeds `AuditMeta`, a function `func f(m AuditMeta)` **does not accept** a `SafeVault`; it does accept any interface satisfied by `AuditMeta` via promoted methods.

## 5. Bad vs Good

```go
// BAD 1: starting iota directly with RoleAdmin = 0 (every zero-initialized struct becomes Admin!)
const (
    RoleAdminBad Role = iota // Danger: Role(0) == RoleAdminBad.
    RoleReaderBad
)

// BAD 2: embedding sync.Mutex in an exported type, exposing Lock()/Unlock() to callers.
type BadVault struct {
    sync.Mutex // Promotes BadVault.Lock() publicly, leaking locking details and inviting external deadlocks.
}

// GOOD: `RoleUnknown = iota` at 0 and `mu sync.Mutex` as a private named field.
```

### Common Mistakes
- Embedding internal structs inside types serialized with `encoding/json` without realizing `encoding/json` flattens exported embedded fields (and if the embedded struct implements `json.Marshaler`, it hijacks JSON serialization for the entire outer struct!).
- Failing to document whether a method on `*T` supports a `nil` receiver or requires an initialized instance.

## 6. When to Use / When to Avoid

- **Use *struct embedding*:** to delegate an interface (decorators such as `ResponseWriter`) or promote metadata that genuinely belongs in the outer type's public contract.
- **Avoid *struct embedding*:** whenever you merely want to use an internal dependency or synchronization primitive; always declare a private named field instead.

## 7. Running and Testing

From the repository root:

```powershell
go run ./02-data-structures-memory/pointers-structs-embedding
go test -v -cover ./02-data-structures-memory/pointers-structs-embedding
```

Expected output:

```text
tree-sum=15 role=admin attribution=by:ada
```

## 8. Related Topics and Bibliographic References

- **Prerequisite:** [Interfaces](../../01-go-language/interfaces/README.en.md) and [Slice Capacity and Memory Leaks](../slice-internals-leaks/README.en.md).
- **Next step:** [Functions, Closures, and `defer`](../../03-types-functions-errors/functions-closures-defer/README.en.md).
- **Reference books ([catalog](../../references/books.en.md)):**
  - **Book 01 — *Learning Go***: Ch. 06 (*Pointers*) and Ch. 07 (*Value vs Pointer receivers, Nil receivers, Enumerations with `iota`, Composition & Embedding*).
  - **Book 06 — *100 Go Mistakes***: Ch. 01 (*#10 Not being aware of the possible problems with type embedding*), Ch. 02 (*Unknown zero enum value*), and Ch. 05 (*#42 Not knowing which type of receiver to use*).
