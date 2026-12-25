# 12 — Security (`12-security`)

> 🌐 **Language / Idioma:** [Español](README.md) | **English**

## Pedagogical Goal

Implement backend cryptographic and access controls using exclusively audited packages from Go's standard library: slow password key derivation with PBKDF2, strict HMAC JWT issuance and verification, role-based access control (RBAC), CORS policies with *preflight*, per-IP rate limiting, and **account activation/password reset flows backed by single-use tokens stored as SHA-256 hashes**.

## Concepts and Recommended Order

| Order | Concept | Level | Status |
|---|---|---|---|
| 1 | [Protected API: PBKDF2, JWT, RBAC, CORS, and Rate Limit (`secure-api`)](secure-api/README.en.md) | Deep Dive | Implemented and tested |
| 2 | [Activation and Reset with Hashed Tokens (`token-activation-reset`)](token-activation-reset/README.en.md) | Deep Dive | Implemented and tested |
| 3 | [TLS, mTLS, and ACL Authorization](../10-networking-communication/mtls-acl-authz/README.en.md) | Advanced | Implemented in section `10` |
| 4 | [CSRF Protection in HTML Forms](../11-web-development/html-templates-forms-csrf/README.en.md) | Deep Dive | Implemented in section `11` |

## Prerequisites

- [10 — Networking and Communication](../10-networking-communication/README.en.md) and [11 — Web Development](../11-web-development/README.en.md).

## Real-World Use Cases

- **Breach-resilient password storage (`PBKDF2` + `subtle.ConstantTimeCompare`):** identity services deriving per-user salted keys with high iteration counts and verifying digests in constant time to defeat rainbow tables, offline GPU cracking, and timing side channels.
- **Stateless APIs with role-based access and edge throttling (`secure-api`):** backends serving cross-origin SPAs and mobile clients that layer short-lived `HMAC-SHA256` Bearer JWTs (strict `alg` validation), typed-context RBAC (`401` vs `403`), CORS *preflight* (`Vary: Origin`), and per-IP rate limiting (`429`).
- **SQL-leak-resistant single-use out-of-band flows (`token-activation-reset`):** 160-bit email activation and password-reset links stored solely as `SHA-256` digests, isolated by `TokenScope`, and purged immediately upon redemption.
- **Defense in depth across mTLS/ACLs and anti-CSRF (`10` and `11`):** pairing user-facing API controls with service-to-service X.509 ACLs ([10 — `mtls-acl-authz`](../10-networking-communication/mtls-acl-authz/README.en.md)) and browser form CSRF tokens ([11 — `html-templates-forms-csrf`](../11-web-development/html-templates-forms-csrf/README.en.md)).

## Architectural Thinking

- **Match the algorithm to input entropy:** human passwords (low entropy) demand a slow salted KDF (`PBKDF2`); random 160+ bit tokens generated via `crypto/rand` (high entropy) are stored as fast `SHA-256` hashes with strict purpose isolation (`TokenScope`).
- **Constant-time comparisons:** always use `subtle.ConstantTimeCompare` or `hmac.Equal` when verifying credentials, signatures, or CSRF tokens.

## Running and Testing

From the repository root:

```powershell
Copy-Item .env.example .env
go test -v -cover ./12-security/...
```

## External Dependencies and Fakes

- **External dependencies:** None (`crypto/pbkdf2`, `crypto/hmac`, `crypto/sha256`, `crypto/subtle`, `crypto/rand`).
- **Fakes used:** in-memory `outbox` paired with an injectable clock (`now func() time.Time`) in `token-activation-reset` to test token delivery and expiration deterministically without an SMTP server or `time.Sleep`.

## Related Sections and References

- Applied in: [Authentication Service](../projects/authentication-service/README.en.md) and [Cloud Native Key-Value Store](../projects/cloud-native-kv/README.en.md).
- **Bibliography:** [Book 08 — *Let's Go*](../references/books.en.md) (Ch. 9 and 10); [Book 09 — *Let's Go Further*](../references/books.en.md) (Ch. 8, 12, 13, 14, and 18); [Book 03 — *Distributed Services with Go*](../references/books.en.md) (Ch. 05).
