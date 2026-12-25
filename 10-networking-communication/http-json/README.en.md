# HTTP and JSON (`http-json`)

> 🌐 **Language / Idioma:** [Español](README.md) | **English**

## 1. Definition and Why It Exists

JSON over HTTP is the ubiquitous integration protocol across the web and REST services: HTTP provides uniform transport semantics (methods, paths, headers, and status codes) while `encoding/json` serializes typed Go structs in a human-readable format interoperable with any client.

## 2. Mental Model and How It Works

In [main.go](main.go):
- **Typed contract with struct tags:** `HelloResponse` defines `Message string` with `` `json:"message"` ``, decoupling Go's exported `PascalCase` convention from the lowercase JSON payload format.
- **Validation at the network boundary:** the handler checks the HTTP method (`GET`) and the presence of `name` in the query string before executing domain logic or serializing, returning explicit status codes (`405 Method Not Allowed`, `400 Bad Request`).
- **Headers before body:** sets `w.Header().Set("Content-Type", "application/json")` **before** `json.NewEncoder(w).Encode(...)` implicitly triggers `200 OK`.
- **Timeouts on the server:** `main()` configures `ReadHeaderTimeout`, `ReadTimeout`, `WriteTimeout`, and `IdleTimeout` to protect server resources against stalled connections.

## 3. Real-World Use Cases

- **Typed JSON contracts for public APIs, webhooks, and BFFs (`struct tags` + `Content-Type`):** endpoints consumed by browser/mobile apps or external partners requiring predictable JSON field names and `application/json` headers set strictly prior to streaming the response body.
- **Defensive HTTP boundary validation (`405` / `400`):** early rejection of unsupported HTTP verbs and missing required parameters at the network edge before invoking database queries or domain logic.
- **Protection against socket and goroutine exhaustion (`http.Server` & `http.Client` timeouts):** internet-facing services and outbound partner integrations where `ReadHeaderTimeout`, `ReadTimeout`, `WriteTimeout`, `IdleTimeout`, and `defer resp.Body.Close()` prevent *Slowloris* stalls, hung goroutines, and leaked TCP *keep-alive* descriptors.

## 4. Architectural Thinking and Trade-offs

- **Advantages:** zero schema-compilation tooling, immediate debugging with `curl` or a browser, and universal client support.
- **Trade-offs vs Protobuf/gRPC:** larger wire size in bytes, higher CPU cost for textual parsing, and no automatic schema validation unless explicitly coded on the server (see strict decoding in [notes-api](../../11-web-development/notes-api/README.en.md)).

## 5. Bad vs Good

```go
// BAD 1 (Server): unexported struct fields or setting headers after WriteHeader/Encode.
type badResp struct {
    message string `json:"message"` // encoding/json ignores unexported fields: produces empty `{}`.
}

// BAD 2 (HTTP Client): failing to close resp.Body or using http.DefaultClient without a Timeout.
resp, err := http.Get(url) // No timeout: can block the goroutine indefinitely.
// If err == nil and `defer resp.Body.Close()` is missing, it leaks TCP descriptors and prevents keep-alive reuse.

// GOOD: exported fields, Content-Type set prior to Encode, and an HTTP client with Timeout + defer Body.Close().
```

### Common Mistakes
- Returning `200 OK` with `{"error":"..."}` instead of using a coherent `4xx` or `5xx` HTTP status code.
- Forgetting `defer resp.Body.Close()` in HTTP clients (covered in [main_test.go](main_test.go)).

## 6. When to Use / When to Avoid

- **Use it:** as the default choice for web APIs, BFFs (*Backend For Frontend*), and external integrations.
- **Avoid it:** on ultra-high-frequency internal links where textual JSON serialization is a measured bottleneck.

## 7. Running and Testing

From the repository root:

```powershell
go test -v -cover ./10-networking-communication/http-json
go run ./10-networking-communication/http-json
```

With the server running (defaults to `:8089`, configurable via `HTTP_JSON_ADDR`), query `http://localhost:8089/hello?name=Ada`; the expected response is:

```json
{"message":"Hello, Ada"}
```

## 8. Related Topics and Bibliographic References

- **Prerequisite:** [In-Memory HTTP Testing](../../05-testing-quality/http-testing/README.en.md).
- **Next steps:** [TLS and mTLS](../tls/README.en.md), [gRPC and Protocol Buffers](../grpc-protobuf/README.en.md), and [Notes REST API](../../11-web-development/notes-api/README.en.md).
- **Reference books ([catalog](../../references/books.en.md)):**
  - **Book 01 — *Learning Go***: Ch. 13 (`encoding/json`, struct tags, `net/http`).
  - **Book 03 — *Distributed Services with Go***: Ch. 01 and Ch. 04 (*JSON over HTTP services*).
  - **Book 06 — *100 Go Mistakes***: Ch. 09 (*JSON serialization pitfalls, HTTP response/server/client configuration*).
  - **Book 09 — *Let's Go Further***: Ch. 1 and Ch. 2 (*JSON encoding & formatting*).
