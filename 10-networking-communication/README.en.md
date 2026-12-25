# 10 — Networking and Communication (`10-networking-communication`)

> 🌐 **Language / Idioma:** [Español](README.md) | **English**

## Pedagogical Goal

Implement and secure service-to-service communication channels in Go: JSON-over-HTTP APIs hardened with timeouts, typed binary contracts using **Protocol Buffers and gRPC executed locally in memory over `bufconn`**, encryption and mutual authentication via **TLS/mTLS** with an ephemeral CA, and fine-grained **Access Control List (ACL)** authorization anchored to the peer's X.509 identity.

## Concepts and Recommended Order

| Order | Concept | Level | Status |
|---|---|---|---|
| 1 | [HTTP and JSON (`http-json`)](http-json/README.en.md) | Foundations | Implemented and tested |
| 2 | [gRPC and Protocol Buffers over `bufconn` (`grpc-protobuf`)](grpc-protobuf/README.en.md) | Deep Dive | Implemented and tested |
| 3 | [TLS and Mutual Authentication mTLS (`tls`)](tls/README.en.md) | Deep Dive | Implemented and tested |
| 4 | [ACL Authorization over mTLS Identity (`mtls-acl-authz`)](mtls-acl-authz/README.en.md) | Advanced | Implemented and tested |

## Prerequisites

- [05 — HTTP Testing](../05-testing-quality/http-testing/README.en.md) and [07 — Schema Evolution](../07-data-models-storage/schema-evolution/README.en.md).

## Real-World Use Cases

- **Hardened JSON REST APIs (`http-json`):** public endpoints, webhook receivers, and BFFs (*Backend For Frontend*) combining boundary validation, human-readable JSON contracts, and `http.Server` timeouts against socket exhaustion.
- **Binary RPC contracts and in-memory integration testing (`grpc-protobuf`):** low-latency internal microservice calls over HTTP/2 featuring `x-request-id` propagation via unary interceptors, canonical status codes (`InvalidArgument`, `Unimplemented`), and zero-port deterministic tests over `bufconn`.
- **Encryption in transit and mutual authentication (`tls`):** service-to-service channels authenticated at both ends using X.509 certificates issued by a private corporate CA or service mesh (TLS 1.3 + modern SANs).
- **Certificate-bound *Zero Trust* authorization (`mtls-acl-authz`):** least-privilege access control in message brokers, secret vaults, or financial APIs where mTLS cryptographically proves *who* is calling (`Subject.CommonName`/SAN) and an ACL enforces *which action* (`produce` vs `consume`) is permitted.

## Architectural Thinking

Network communication requires explicit contracts across three layers:
1. **Schema and serialization:** JSON prioritizes ubiquity; Protobuf prioritizes binary compactness and safe schema evolution via numeric field tags.
2. **Transport and timeouts:** every client and server must enforce `context.WithTimeout` or timeouts on `http.Server` to prevent goroutine and socket exhaustion.
3. **Identity and least privilege:** never disable certificate verification (`InsecureSkipVerify`) and never assume that being authenticated by the internal CA grants unrestricted authorization across all routes.

## Running and Testing

From the repository root:

```powershell
go test -v -cover ./10-networking-communication/...
go run ./10-networking-communication/grpc-protobuf
go run ./10-networking-communication/http-json
```

## External Dependencies and Fakes

- **`http-json`, `tls`, and `mtls-acl-authz`:** 100% standard library (`net/http`, `crypto/tls`, `crypto/x509`, `net/http/httptest`), generating ephemeral CA and X.509 certificates in memory.
- **`grpc-protobuf`:** exclusively uses Google's official modules `google.golang.org/protobuf` (`v1.36.12`) and `google.golang.org/grpc` (`v1.86.0`), following the guide's policy of prioritizing the standard library and limiting external dependencies to strictly justified cases. The generated Go stubs (`hellov1`) are checked into the repository, and tests run in memory over `google.golang.org/grpc/test/bufconn` without requiring `protoc` or opening TCP ports.

## Related Sections and References

- Related to: [09 — Client-Side Load Balancing](../09-distributed-systems/client-load-balancer/README.en.md), [11 — Web Development](../11-web-development/README.en.md), and [12 — Security](../12-security/README.en.md).
- **Bibliography:** [Book 03 — *Distributed Services with Go*](../references/books.en.md) (Ch. 01, 02, 04, and 05); [Book 05 — *Designing Data-Intensive Applications*](../references/books.en.md) (Ch. 05); [Book 07 — *Cloud Native Go*](../references/books.en.md) (Ch. 5 and 8); [Book 08 — *Let's Go*](../references/books.en.md) (Ch. 9); [Book 09 — *Let's Go Further*](../references/books.en.md) (Ch. 1 and 2).
