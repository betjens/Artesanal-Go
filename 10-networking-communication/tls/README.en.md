# TLS and Mutual Authentication mTLS (`tls`)

> 🌐 **Language / Idioma:** [Español](README.md) | **English**

## 1. Definition and Why It Exists

Plaintext HTTP exposes credentials and payloads to eavesdropping or tampering in transit. **TLS (*Transport Layer Security*)** encrypts the channel, guarantees integrity, and cryptographically authenticates the server to the client. **mTLS (*Mutual TLS*)** adds verification in the reverse direction: the server also demands and validates a client X.509 certificate signed by a trusted Certificate Authority (CA), establishing strong bilateral identity for service-to-service communication.

## 2. Mental Model and How It Works

In [main_test.go](main_test.go), the entire PKI flow is built **in memory with `crypto/ecdsa`, `crypto/x509`, and `crypto/tls`** without relying on `openssl` or writing private keys to disk:
1. **Ephemeral test CA:** generates an ECDSA P-256 key pair and a self-signed root certificate with `IsCA: true` and `KeyUsageCertSign`.
2. **Purpose-scoped certificates (*ExtKeyUsage*):**
   - Server certificate: signed by the CA with `ExtKeyUsageServerAuth` and SAN `DNSNames: ["localhost"]`.
   - Client certificate: signed by the CA with `ExtKeyUsageClientAuth`.
3. **Server mTLS policy:** `ClientAuth: tls.RequireAndVerifyClientCert`, `ClientCAs: trustedCA`, and `MinVersion: tls.VersionTLS12`.
4. **Strict client policy:** `RootCAs: trustedCA`, `Certificates: [clientCertificate]`, and `ServerName: "localhost"`.

## 3. Real-World Use Cases

- **Machine-to-machine mutual authentication (*mTLS* with `RequireAndVerifyClientCert`):** internal links connecting payment microservices, remote telemetry agents, and control planes where both peers cryptographically validate certificates against explicit `RootCAs`/`ClientCAs` pools.
- **Purpose-scoped X.509 certificates and SAN validation (`ExtKeyUsage` + `DNSNames`):** corporate PKI setups issuing distinct server (`ExtKeyUsageServerAuth`) and client (`ExtKeyUsageClientAuth`) leaf certificates so a compromised client certificate can never impersonate a TLS server.
- **Ephemeral in-memory PKI for hermetic CI tests (`crypto/ecdsa` + `crypto/x509`):** integration test suites exercising real TLS 1.2+/1.3 handshakes and untrusted-client rejections without shelling out to `openssl`, committing `.key` files to Git, or suffering from expired static fixtures.

## 4. Architectural Thinking and Trade-offs

- **Ephemeral test certificates vs production PKI:** generating certificates in memory inside `TestMutualTLS` keeps tests hermetic, fast, immune to expired static fixtures, and free of private keys in Git. In production, private keys are managed outside the repository with automated rotation (e.g., ACME, Vault, SPIFFE/cert-manager).
- **Authentication != Authorization:** mTLS proves that the client holds an identity signed by the CA, but restricting *which actions* each service may perform requires complementary authorization rules (RBAC or ACLs over the certificate `Subject` / SAN, as in [mtls-acl-authz](../mtls-acl-authz/README.en.md)).

## 5. Bad vs Good

```go
// BAD: disabling verification with InsecureSkipVerify or using RequireAnyClientCert.
badClientTLS := &tls.Config{
    InsecureSkipVerify: true, // Vulnerable to Man-in-the-Middle (MITM) attacks: accepts any attacker.
}
badServerTLS := &tls.Config{
    ClientAuth: tls.RequireAnyClientCert, // Requests a certificate, yet does NOT verify which CA signed it!
}

// GOOD: verify against an explicit pool of trusted CAs on both ends.
goodServerTLS := &tls.Config{
    MinVersion: tls.VersionTLS12,
    ClientAuth: tls.RequireAndVerifyClientCert,
    ClientCAs:  trustedCA,
}
```

### Common Mistakes
- Enabling `InsecureSkipVerify: true` "temporarily" to make a local test pass and leaking it into production.
- Committing `.key` or `.pem` files containing private keys to version control.
- Issuing certificates without *Subject Alternative Names* (`DNSNames` / `IPAddresses`), which modern Go and TLS versions reject.

## 6. When to Use / When to Avoid

- **Use standard TLS:** on every HTTP edge exposed to users or untrusted networks.
- **Use mTLS:** for internal service-to-service communication where both endpoints are controlled processes capable of presenting and rotating X.509 certificates.
- **Avoid mTLS toward end-user browsers**, where cookie sessions or OAuth/Bearer tokens are far easier to operate.

## 7. Running and Testing

From the repository root:

```powershell
go test -v ./10-networking-communication/tls
```

## 8. Related Topics and Bibliographic References

- **Related to:** [HTTP and JSON](../http-json/README.en.md), [ACL Authorization over mTLS](../mtls-acl-authz/README.en.md), and [Protected API (`12-security`)](../../12-security/secure-api/README.en.md).
- **Reference books ([catalog](../../references/books.en.md)):**
  - **Book 03 — *Distributed Services with Go***: Ch. 05 (*Security & Access Control: TLS, server/client authentication, mTLS*).
  - **Book 07 — *Cloud Native Go***: Ch. 5 (*Transport Layer Security, certificates & HTTPS*).
  - **Book 08 — *Let's Go***: Ch. 9 (*HTTP Security & TLS*).
