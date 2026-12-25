# gRPC and Protocol Buffers over `bufconn` (`grpc-protobuf`)

> 🌐 **Language / Idioma:** [Español](README.md) | **English**

## 1. Definition and Why It Exists

- **Protocol Buffers (Protobuf):** a language-neutral binary serialization format where every message is defined in a `.proto` contract ([hello.proto](hello.proto)) and every field is identified on the wire by its **numeric field tag**, not by its textual name.
- **gRPC:** a high-performance RPC framework over HTTP/2 that uses Protobuf as its Interface Definition Language (IDL) and default serializer, providing strongly typed client/server stubs, automatic deadline and cancellation propagation (`context.Context`), typed metadata, interceptors, and canonical status codes.

## 2. Mental Model and How It Works

In [hello.proto](hello.proto), [hellov1/hello.pb.go](hellov1/hello.pb.go), [hellov1/hello_grpc.pb.go](hellov1/hello_grpc.pb.go), and [main.go](main.go):
1. **Versioned contract and Go stubs checked into the repository:**
   - `hello.proto` declares `package hello.v1`, `HelloRequest`, `HelloResponse`, and `service Greeter`.
   - The generated Go package `hellov1` is **committed directly in the repository** so that any clean checkout can run `go build ./...` and `go test ./...` **without requiring external binaries such as `protoc` to be installed**.
2. **Deterministic local in-memory transport (`bufconn`):**
   - `startInMemoryGreeter()` uses `google.golang.org/grpc/test/bufconn.Listen(1<<20)` paired with `grpc.WithContextDialer`.
   - This runs **the entire real gRPC stack + HTTP/2 framing + Protobuf serialization + interceptors** over in-memory buffers without opening any OS TCP port or depending on local networking.
3. **Unary interceptor and canonical status codes (`greeterService` / `requestIDInterceptor`):**
   - The interceptor reads `x-request-id` from `metadata.FromIncomingContext(ctx)` (or assigns a default one) and echoes it back in the HTTP/2 response headers.
   - If `Name` is empty, the server returns `status.Error(codes.InvalidArgument, "name is required")` instead of a generic `errors.New` (which gRPC would translate into `codes.Unknown`).

## 3. Official Google Dependency Registry

This is the **only unit in the repository** that uses modules outside the standard library, all belonging to the official Google / Go Team ecosystem and pinned in [go.mod](../../go.mod) and [go.sum](../../go.sum):

| Module | Pinned Version | Verified Maintainer | Official URL | Rationale | Standard Library Alternative |
|---|---|---|---|---|---|
| `google.golang.org/protobuf` | `v1.36.12` | Google LLC | https://pkg.go.dev/google.golang.org/protobuf | Protocol Buffers binary wire-format serialization (`proto.Marshal`/`Unmarshal`) and `protoimpl` runtime for `.proto` contract types | `encoding/json` (textual, larger payload) or `encoding/gob` (Go-only, no `.proto` contract) |
| `google.golang.org/grpc` | `v1.86.0` | Google LLC / gRPC Authors | https://pkg.go.dev/google.golang.org/grpc | gRPC client/server over HTTP/2, interceptors, `status`/`codes`, `metadata`, and in-memory `test/bufconn` transport | `net/http` + JSON ([http-json](../http-json/README.en.md)) or `net/rpc` (frozen in stdlib, no HTTP/2 or Protobuf) |
| `google.golang.org/genproto/googleapis/rpc` *(indirect)* | `v0.0.0-20260921155816-b14227669459` | Google LLC | https://pkg.go.dev/google.golang.org/genproto/googleapis/rpc | Standard Protobuf RPC error status types (`google.rpc.Status`) required internally by `google.golang.org/grpc/status` | N/A (internal dependency of `grpc/status`) |
| `golang.org/x/net` *(indirect)* | `v0.65.0` | The Go Authors (Google) | https://pkg.go.dev/golang.org/x/net | Official `http2` framing and `trace` implementation used by `google.golang.org/grpc` transport | `net/http` (does not expose gRPC trailers-only framing without `x/net/http2`) |
| `golang.org/x/sys` *(indirect)* | `v0.51.0` | The Go Authors (Google) | https://pkg.go.dev/golang.org/x/sys | Low-level OS primitives required by `golang.org/x/net` | `syscall` |
| `golang.org/x/text` *(indirect)* | `v0.45.0` | The Go Authors (Google) | https://pkg.go.dev/golang.org/x/text | Unicode/IDNA tables required by `golang.org/x/net/http2` | `unicode/utf8` |

## 4. Real-World Use Cases

- **High-throughput polyglot binary contracts (`.proto` + numeric field tags):** internal RPCs linking payment, inventory, or telemetry-ingestion microservices across Go, Java, and Rust that demand compact wire payloads and safe schema evolution without breaking deployed callers.
- **Cross-cutting tracing and semantic error handling (`UnaryServerInterceptor` + `codes`):** propagating `x-request-id`, auth metadata, and `context.Context` deadlines across HTTP/2 headers while returning canonical status codes (`InvalidArgument` vs `Unavailable`) so gateways and clients distinguish non-retryable caller bugs from transient server faults.
- **Hermetic gRPC integration tests in CI (`bufconn` + checked-in stubs):** exercising the real HTTP/2 framing, Protobuf wire serialization, and interceptor pipeline entirely in memory without TCP port collisions (`:50051`) or requiring `protoc` on runner machines.

## 5. Architectural Thinking and Trade-offs

- **Protobuf/gRPC vs HTTP/JSON:** Protobuf drastically reduces wire bytes and parsing allocations while enforcing formal contracts with compatibility governed by field numbers; in return, it requires managing `.proto` schemas and is not human-readable as plain text without tooling.
- **Unbreakable `.proto` evolution rules:**
  1. **Never change or reuse the field number** of an existing attribute (`string name = 1;`).
  2. When retiring a field, block it with `reserved <tag>; reserved "<name>";`.
  3. Always embed `UnimplementedGreeterServer` in the server implementation so adding a new RPC method to `.proto` does not break compilation of existing servers (*forward compatibility*).

## 6. Bad vs Good

```go
// BAD 1: returning raw fmt.Errorf("name required") from a gRPC method
// (the client receives codes.Unknown and cannot tell a 4xx caller error from a 5xx server failure)
// or calling an RPC without a deadline on context.Context.

// BAD 2: hand-editing .pb.go files to add business logic.

// GOOD: return status.Error(codes.InvalidArgument, ...) and always set context.WithTimeout on the client.
```

### Common Mistakes
- Opening fixed TCP ports (`:50051`) in unit tests instead of using `bufconn.Listen`, causing flaky CI failures.
- Creating a new `grpc.ClientConn` on every RPC call instead of reusing a single concurrent multiplexed HTTP/2 connection.

## 7. When to Use / When to Avoid

- **Use it:** for internal microservice communication, strongly typed contracts, and high-frequency streaming flows.
- **Avoid it:** for simple public endpoints consumed directly by browsers without a gRPC-Web proxy, where [HTTP and JSON](../http-json/README.en.md) is simpler.

## 8. Running and Testing (No `protoc` Required)

From the repository root:

```powershell
go run ./10-networking-communication/grpc-protobuf
go test -v -cover ./10-networking-communication/grpc-protobuf/...
```

Expected output from `go run`:

```text
grpc response: Hello, Ada
```

*(If you modify `hello.proto` and want to regenerate stubs using the official external compiler: `protoc --go_out=hellov1 --go_opt=paths=source_relative --go-grpc_out=hellov1 --go-grpc_opt=paths=source_relative hello.proto`).*

## 9. Related Topics and Bibliographic References

- **Compare with:** [HTTP and JSON](../http-json/README.en.md), [Schema Evolution](../../07-data-models-storage/schema-evolution/README.en.md), and [TLS and mTLS](../tls/README.en.md).
- **Reference books ([catalog](../../references/books.en.md)):**
  - **Book 03 — *Distributed Services with Go***: Ch. 02 (*Data Serialization & Protocol Buffers*) and Ch. 04 (*gRPC service definitions, servers, clients & status codes*).
  - **Book 05 — *Designing Data-Intensive Applications***: Ch. 05 (*Protocol Buffers & RPC evolution*).
  - **Book 07 — *Cloud Native Go***: Ch. 8 (*Loose Coupling & gRPC*).
