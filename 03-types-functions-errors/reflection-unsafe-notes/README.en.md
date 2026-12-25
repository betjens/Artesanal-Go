# Advanced: Reflection, `unsafe` (Alignment), and `cgo` Notes (`reflection-unsafe-notes`)

> 🌐 **Language / Idioma:** [Español](README.md) | **English**

> **Pedagogical Warning:** `reflect`, `unsafe`, and `cgo` are mechanisms of last resort. They trade away compile-time verification, runtime performance, or Go's memory-safety and portability guarantees. In business applications, concrete types, interfaces, code generation, or [Generics](../generics/README.en.md) should almost always be preferred.

## 1. Definition and Why They Exist

- **`reflect`:** enables inspecting and manipulating types, *kinds*, struct fields, and *struct tags* dynamically at runtime when concrete shapes cannot be known at compile time (as `encoding/json` does internally).
- **`unsafe`:** allows querying exact memory sizes and field offsets (`Sizeof`, `Alignof`, `Offsetof`)—as well as performing type-system-bypassing pointer conversions—to interface with the OS or audit memory layouts.
- **`cgo`:** Foreign Function Interface (FFI) bridge for linking C libraries from Go *(documented conceptually here without enabling `import "C"` so the repository preserves pure `CGO_ENABLED=0` builds)*.

## 2. Mental Model and How It Works

In [main.go](main.go):
1. **Struct alignment and padding (`PaddedRecord` vs `CompactRecord`):**
   - Modern CPUs read memory in word-sized multiples (8 bytes on 64-bit architectures). An `int64` field must start at a memory address divisible by 8.
   - In `PaddedRecord{bool, int64, bool}`, the compiler inserts **7 bytes of padding** after each `bool`, consuming **24 bytes**.
   - Ordering fields from largest to smallest in `CompactRecord{int64, bool, bool}` packs both `bool` fields into the second 8-byte word, shrinking the struct to **16 bytes** (-33% RAM across millions of instances) without changing a single line of business logic or touching `unsafe.Pointer`.
2. **Defensive inspection with `reflect` (`validateRequiredTags`):**
   - Many `reflect.Value` methods (such as `.Elem()`, `.NumField()`, or `.String()`) **panic** when invoked on the wrong `Kind`. Every reflection helper must therefore check `rv.Kind()` and `rv.IsNil()` explicitly before traversing struct fields.

## 3. Why `cgo` Is Kept Out of the Main Path

Following **Book 01 (Ch. 16)** and **Book 07 (Ch. 2)**:
- **Call overhead and scheduler friction:** crossing the Go <-> C boundary costs orders of magnitude more than an ordinary Go function call and pins OS threads outside the lightweight goroutine scheduler; moreover, C stacks cannot grow or shrink dynamically under the Go runtime.
- **Lost portability and minimal containers:** enabling `cgo` requires `gcc`/`clang` toolchains and C headers for every target platform, complicates cross-compilation (`GOOS`/`GOARCH`), and prevents deploying static binaries directly onto `FROM scratch` images without careful static C linking.
- **Memory safety:** a single buffer overflow in C corrupts the entire Go process outside the protection of Go's bounds checks and Garbage Collector.

## Real-World Use Cases

- **Defensive *struct tag* inspection (`reflect`):** generic environment-variable config binders, structured-log PII redactors (`log:"redact"`), and boundary codecs that guard `Kind()` and `IsNil()` before traversing struct fields.
- **RAM footprint compaction via struct alignment (`unsafe.Sizeof` / `Offsetof`):** auditing and reordering fields (largest to smallest alignment) in in-memory index nodes, routing tables, or multi-million-entry caches to cut heap usage by 25–35% without `unsafe.Pointer` casts.
- **Isolating `cgo` FFI boundaries (behind interfaces and build tags):** wrapping unavoidable native C dependencies (such as PKCS#11 HSM modules, legacy C drivers, or specialized codecs) while keeping core microservices `CGO_ENABLED=0` for cross-compilation and `FROM scratch` deployments.

## 4. Bad vs Good

```go
// BAD 1: calling reflect.ValueOf(x).NumField() without checking Kind() -> panics if passed a pointer or int!
// BAD 2: using unsafe.Pointer to cast incompatible structs or mutate unexported third-party fields,
// breaking upgrade guarantees across Go releases (the Go 1 Compatibility Promise does NOT cover unsafe).

// GOOD: use typed domain validators (as in notes-api); when writing a generic boundary helper with reflect,
// always guard Kind() and IsNil(), and restrict `unsafe` to safe layout diagnostics (`Sizeof` / `Offsetof`).
```

### Common Mistakes
- Using `reflect` to write polymorphic helpers over slices or numbers that are solved statically and 10× faster today with [Generics](../generics/README.en.md).
- Obsessively reordering fields on one-off configuration structs instantiated once at startup (alignment optimization only matters for structs instantiated hundreds of thousands or millions of times in slices or caches).

## 5. When to Use / When to Avoid

- **`reflect`:** reserve for serializers, codecs, or *struct tag* readers at infrastructure boundaries; avoid in domain logic.
- **`unsafe.Sizeof` / alignment:** use to audit the memory footprint of tree nodes, indexes, or massive in-RAM caches.
- **`unsafe.Pointer` and `cgo`:** avoid unless no pure-Go implementation exists for an indispensable syscall or native library, and isolate behind a pure-Go interface guarded by build tags.

## 6. Running and Testing

From the repository root:

```powershell
go run ./03-types-functions-errors/reflection-unsafe-notes
go test -v -cover ./03-types-functions-errors/reflection-unsafe-notes
```

Expected output (on 64-bit architectures):

```text
padded=24B compact=16B missing=[Target]
```

## 7. Related Topics and Bibliographic References

- **Compare with:** [Generics](../generics/README.en.md) and [Performance Experiments](../../06-performance/experiments/README.en.md).
- **Reference books ([catalog](../../references/books.en.md)):**
  - **Book 01 — *Learning Go***: Ch. 16 (*Advanced Go: Reflection, `unsafe` & `cgo` — reflection limitations, memory size and offsets, `cgo` trade-offs*).
  - **Book 06 — *100 Go Mistakes***: Ch. 11 (*#94 Not being aware of data alignment*).
