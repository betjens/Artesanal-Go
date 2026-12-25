# In-Memory HTTP Testing (`http-testing`)

> 🌐 **Language / Idioma:** [Español](README.md) | **English**

## 1. Definition and Why It Exists

Binding real TCP ports inside unit tests introduces slowness, port-collision flakes, and OS firewall friction. Go's standard `net/http/httptest` package lets you construct synthetic requests (`httptest.NewRequest`) and capture responses (`httptest.NewRecorder`) by invoking `ServeHTTP` directly in memory, verifying the full HTTP contract in microseconds.

## 2. Mental Model and How It Works

- **Decoupling domain rule from transport:** in [main.go](main.go), `greet(name string) string` expresses the pure domain rule; `newHandler() http.Handler` wires an isolated `http.ServeMux`, validates the HTTP method (`GET`) and query parameter (`name`), and maps failures to `405` or `400` status codes.
- **Zero-network invocation:** [main_test.go](main_test.go) calls `newHandler().ServeHTTP(recorder, request)`, exercising router matching, status codes, headers, and response body together.
- **Hardened production server:** `main()` wraps the handler inside an `&http.Server` configured with explicit `ReadHeaderTimeout`, `ReadTimeout`, `WriteTimeout`, and `IdleTimeout` budgets.

## 3. Real-World Use Cases

- **In-memory REST contract verification (`httptest.NewRequest` + `NewRecorder`):** microsecond testing of URL routing, HTTP method enforcement (`405 Method Not Allowed`), query/body validation (`400 Bad Request`), and `Content-Type` headers without TCP port collisions across parallel CI jobs.
- **Isolated router factories (`newHandler()`):** spinning up a fresh `http.ServeMux` wired to deterministic in-memory fakes per test case, eliminating global state pollution from `http.DefaultServeMux`.
- **Middleware pipeline verification:** asserting Bearer token rejection, `X-Request-ID` propagation, panic recovery, and status-code capture end-to-end without network flakiness.
- **Hardened production `&http.Server` configuration:** pairing verified handlers with explicit `ReadHeaderTimeout`, `ReadTimeout`, `WriteTimeout`, and `IdleTimeout` budgets to defend live deployments against slow-client (*Slowloris*) socket exhaustion.

## 4. Architectural Thinking and Trade-offs

- **`httptest.NewRecorder` vs `httptest.NewServer`:** `NewRecorder` runs purely in memory with zero TCP sockets (ideal for 95% of handler and middleware tests). `NewServer` binds a real local loopback listener and is reserved for testing full HTTP clients or TLS/mTLS handshakes (as in [10-networking-communication/tls](../../10-networking-communication/tls/README.en.md)).
- Always expose a constructor `newHandler(...) http.Handler` rather than registering routes on the package-global `http.DefaultServeMux`, preventing shared-state contamination across parallel tests.

## 5. Bad vs Good

```go
// BAD: registering routes on global DefaultServeMux and calling ListenAndServe with zero timeouts.
func mainBad() {
    http.HandleFunc("/hello", helloHandler) // Global mutable state shared across tests.
    log.Fatal(http.ListenAndServe(":8090", nil)) // No timeouts: vulnerable to slow-client (Slowloris) exhaustion.
}

// GOOD: isolated mux returned by newHandler(), served via http.Server with explicit timeouts.
server := &http.Server{
    Addr:              ":8090",
    Handler:           newHandler(),
    ReadHeaderTimeout: 5 * time.Second,
    IdleTimeout:       60 * time.Second,
}
```

### Common Mistakes
- Testing only `greet("Ada")` in isolation and assuming routing, HTTP method checks, and error status codes work properly.
- Forgetting to `return` immediately after calling `http.Error(w, ...)`, causing the handler to keep executing and append a success payload underneath the error body.

## 6. When to Use / When to Avoid

- **Use it:** for every HTTP handler and middleware across the repository.
- **Avoid it:** it does not replace real socket timeout or TLS handshake tests when the unit under test is the client's TCP/TLS transport stack itself.

## 7. Running and Testing

From the repository root:

```powershell
go test -v -cover ./05-testing-quality/http-testing
go run ./05-testing-quality/http-testing
```

While the server is running (default `:8090`, overridable via `HTTP_TEST_ADDR`), request `http://localhost:8090/hello?name=Ada`; the expected response body is `Hello, Ada`.

## 8. Related Topics and Bibliographic References

- **Prerequisite:** [Testing and Quality Workflow](../quality-workflow/README.en.md).
- **Next step:** [HTTP and JSON](../../10-networking-communication/http-json/README.en.md) and [Notes REST API](../../11-web-development/notes-api/README.en.md).
- **Reference books ([catalog](../../references/books.en.md)):**
  - **Book 01 — *Learning Go***: Ch. 13 (`net/http`) and Ch. 15 (*HTTP testing with `httptest`*).
  - **Book 06 — *100 Go Mistakes***: Ch. 09 (*HTTP server configuration / default mux*) and Ch. 10 (`httptest`).
  - **Book 08 — *Let's Go***: Ch. 1 and Ch. 13 (*Testing HTTP handlers and middleware*).
