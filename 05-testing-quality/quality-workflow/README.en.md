# Testing and Quality Workflow (`quality-workflow`)

> 🌐 **Language / Idioma:** [Español](README.md) | **English**

## 1. Definition and Why It Exists

Go's standard toolchain bundles into a single native workflow (`go test` / `go vet`) capabilities that require multiple third-party frameworks in other ecosystems: **table-driven unit tests with subtests**, **coverage-guided fuzzing**, and **allocation-tracking microbenchmarks**. This unit demonstrates the complete quality workflow around a deterministic function (`normalizeLabel`).

## 2. Mental Model and How It Works

In [main.go](main.go) and [main_test.go](main_test.go):
- **Table-driven tests + `t.Run`:** each table row declares `name`, `input`, and `want`. Running each case inside `t.Run(test.name, ...)` isolates failures, produces clear hierarchical diagnostics, and lets developers target a single scenario via `go test -run TestNormalizeLabel/empty`.
- **Property-based fuzzing (`FuzzNormalizeLabel`):** instead of guessing every odd UTF-8 sequence or whitespace combination by hand, the fuzz engine mutates seed inputs (`f.Add`) guided by code-coverage instrumentation and asserts a **mathematical invariant**: idempotence (`normalizeLabel(normalizeLabel(x)) == normalizeLabel(x)`).
- **Benchmark (`BenchmarkNormalizeLabel`):** the testing runtime dynamically scales `b.N` until timing stabilizes and reports `ns/op`, `B/op`, and `allocs/op`.

## 3. Real-World Use Cases

- **Decision tables with isolated subtests (`t.Run`):** systematic verification of slug/label normalizers, pricing calculators, and state transitions with single-case targeting via `go test -run TestX/case`.
- **Invariant fuzzing on untrusted inputs (`f.Fuzz`):** asserting idempotence and crash-freedom across user-text sanitizers, HTTP header parsers, and binary wire decoders exposed to public traffic.
- **Allocation budgets via microbenchmarks (`-benchmem`):** tracking `ns/op`, `B/op`, and `allocs/op` on hot library helpers to catch unintended heap escapes before merging pull requests.
- **Automated CI quality gates (`gofmt`, `go vet`, `go test -race -cover`):** blocking formatting drift, suspicious constructs, and concurrent data races automatically on every continuous-integration run.

## 4. Architectural Thinking and Trade-offs

- **Coverage != Correctness:** `100%` statement coverage only proves which lines executed—not that every edge input or concurrent interleaving is safe. Combining table tests (known cases), fuzzing (unexpected inputs), and `-race` (concurrent interleavings) closes that gap.
- **Isolation enables measurability:** pure functions free of global side effects can be fuzzed and benchmarked millions of times per second without brittle fixture setup.

## 5. Bad vs Good

```go
// BAD: fuzz target with no verifiable property (only checks it doesn't panic,
// letting semantically broken outputs slip through) or table test without t.Run.
f.Fuzz(func(t *testing.T, input string) {
    _ = normalizeLabel(input)
})

// GOOD: assert domain properties and invariants (e.g., idempotence).
f.Fuzz(func(t *testing.T, input string) {
    got := normalizeLabel(input)
    if normalizeLabel(got) != got {
        t.Fatalf("normalizeLabel(%q) is not idempotent", got)
    }
})
```

### Common Mistakes
- Treating a high `-cover` percentage as proof of zero bugs.
- Comparing single-run benchmark numbers across different machines or thermal states without multiple repetitions (`-count`).
- Forgetting that `go test -race` requires `CGO_ENABLED=1` and a C compiler toolchain (covered automatically in [GitHub Actions CI](../../.github/workflows/ci.yml)).

## 6. When to Use / When to Avoid

- **Table-driven tests:** use when multiple scenarios share identical setup and assertion logic; avoid forcing unrelated flows into a single table full of conditional `if/switch` branches inside the test body.
- **Fuzzing:** use on parsers, normalizers, codecs, and validators; avoid on slow tests performing heavy external I/O.
- **Benchmarks:** write them when answering a concrete latency or allocation question.

## 7. Running and Testing

From the repository root:

```powershell
go run ./05-testing-quality/quality-workflow
go test -v -cover ./05-testing-quality/quality-workflow
go test -run '^$' -fuzz FuzzNormalizeLabel -fuzztime 2s ./05-testing-quality/quality-workflow
go test -run '^$' -bench . -benchmem ./05-testing-quality/quality-workflow
```

Expected `go run` output:

```text
artesanal go
```

## 8. Related Topics and Bibliographic References

- **Next step:** [In-Memory HTTP Testing](../http-testing/README.en.md) and [Performance Experiments](../../06-performance/experiments/README.en.md).
- **Reference books ([catalog](../../references/books.en.md)):**
  - **Book 01 — *Learning Go***: Ch. 11 (*Static analysis*) and Ch. 15 (*Table-driven tests, Code coverage, Fuzz testing, Benchmarks, Race detector*).
  - **Book 04 — *Efficient Go***: Ch. 06 and Ch. 07 (*Functional testing vs performance testing, Microbenchmarks*).
  - **Book 06 — *100 Go Mistakes***: Ch. 10 (*Table-driven tests, Race detector, Benchmark correctness, Code coverage*).
