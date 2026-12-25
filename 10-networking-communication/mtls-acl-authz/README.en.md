# ACL Authorization over mTLS Identity (`mtls-acl-authz`)

> 🌐 **Language / Idioma:** [Español](README.md) | **English**

## 1. Definition and Why It Exists

In [tls](../tls/README.en.md), we cryptographically verified that both client and server hold certificates signed by the same CA (**mutual authentication**). However, in a cluster with 30 microservices authenticated by the same internal CA, allowing any valid certificate to execute any operation would violate the **principle of least privilege**. Following **Book 03 (*Distributed Services with Go*, Ch. 05)**, the server extracts the verified identity from the peer's X.509 certificate and evaluates an **Access Control List (*ACL*)** per action (`log:produce` vs `log:consume`).

## 2. Mental Model and How It Works

In [main.go](main.go) and [main_test.go](main_test.go):
1. **Identity anchored to the TLS handshake (`VerifiedPeerCommonName`):**
   - When `tls.Config` enforces `tls.RequireAndVerifyClientCert`, `r.TLS.PeerCertificates[0]` contains the client's leaf certificate **already validated against `ClientCAs`**.
   - Identity is never read from a spoofable HTTP header (`X-Client-Name`), but directly from `PeerCertificates[0].Subject.CommonName` (or a SPIFFE URI in `SubjectAltName`).
2. **Deny-by-Default policy (`ACLAuthorizer`):**
   - Any identity or action not explicitly registered via `Grant` returns `false` (`403 Forbidden`).
   - In the test suite, both `writer-svc` and `reader-svc` pass the mTLS handshake, yet when attempting `POST /records`, `writer-svc` receives `201 Created` whereas `reader-svc` receives `403 Forbidden`.

## 3. Real-World Use Cases

- **Strict producer vs consumer separation in distributed brokers and commit logs (`log:produce` vs `log:consume`):** event pipelines or audit stores where both `writer-svc` and `reader-svc` hold valid internal-CA certificates, yet the ACL blocks write attempts from read-only services with `403 Forbidden`.
- **Certificate-anchored *Zero Trust* service identity (`PeerCertificates[0]`):** service-mesh architectures (SPIFFE/Istio style) extracting verified peer identity directly from the mTLS handshake rather than spoofable HTTP headers (`X-Service-Identity`) to enforce *deny-by-default* policies.
- **Forensic audit trails separating authentication (`401`/TLS rejection) from authorization (`403`):** internal financial or multi-tenant RPC APIs issuing a distinct leaf certificate per microservice so security logs pinpoint exactly which caller attempted an out-of-scope action.

## 4. Architectural Thinking and Trade-offs

- **Authentication (`401` / TLS rejection) vs Authorization (`403`):** keeping both concepts separate allows auditing exact records of *which* service attempted an unauthorized action without sharing symmetric secrets across services.
- **Static ACL vs RBAC/ABAC:** a direct `(principal, action)` ACL table is ideal for a small set of well-known internal services; when managing hundreds of dynamic identities, grouping permissions into roles (RBAC) lowers operational overhead.

## 5. Bad vs Good

```go
// BAD 1: assuming "passed mTLS with our internal CA" equals full administrator privileges.
// BAD 2: trusting `r.Header.Get("X-Service-Identity")` instead of `r.TLS.PeerCertificates[0]`.

// GOOD: extract identity from the TLS-verified X.509 certificate and evaluate a deny-by-default ACL.
```

### Common Mistakes
- Using `tls.VerifyClientCertIfGiven` while forgetting to reject anonymous requests when `len(r.TLS.PeerCertificates) == 0`.
- Sharing a single `client.pem` certificate across every microservice in the cluster, defeating both audit traceability and ACL granularity.

## 6. When to Use / When to Avoid

- **Use it:** in any multi-tenant internal API or RPC service, or whenever writers and readers must be separated.
- **Avoid:** hardcoding scattered `if cn == "svc-a"` checks throughout handlers; centralize rules inside a declarative, testable authorizer.

## 7. Running and Testing

From the repository root:

```powershell
go run ./10-networking-communication/mtls-acl-authz
go test -v -cover ./10-networking-communication/mtls-acl-authz
```

Expected output from `go run`:

```text
writer-produce=true reader-produce=false reader-consume=true
```

## 8. Related Topics and Bibliographic References

- **Prerequisite:** [TLS and mTLS](../tls/README.en.md).
- **Related to:** [Protected API with JWT RBAC](../../12-security/secure-api/README.en.md).
- **Reference books ([catalog](../../references/books.en.md)):**
  - **Book 03 — *Distributed Services with Go***: Ch. 05 (*Security & Access Control: Authentication vs Authorization, Access Control Lists over mTLS*).
