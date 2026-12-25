# Authentication Service

> 🌐 **Language / Idioma:** [Español](README.md) | **English**

## Scope

Authentication service providing user signup, **account activation via single-use SHA-256 hashed tokens**, an inspectable in-memory fake outbox, login, revocable opaque sessions, and an identity endpoint. Built using `crypto/pbkdf2`, `crypto/sha256`, and `crypto/rand` from the Go 1.27 standard library with zero external dependencies.

## Architecture

The HTTP handler in [api.go](api.go) validates strict JSON payloads and delegates state to `authStore` in [auth.go](auth.go). Passwords are stored as a per-user random salt plus `PBKDF2-HMAC-SHA256` derived key. Upon signup, a 256-bit random activation token valid for 24 hours is issued: the plaintext token is returned locally and recorded in the fake `outbox` for deterministic tests, while `authStore` stores **only its `[32]byte` SHA-256 digest**. Each authenticated session receives an independent opaque token expiring after 30 minutes.

```text
POST /users       -> PBKDF2 hash + SHA-256 activation digest (24h) + fake outbox
POST /activations -> verifies SHA-256, sets activated=true, burns token
POST /sessions    -> random opaque session token (30m)
GET /me           -> {"username":"...", "activated":true/false}
DELETE /sessions  -> immediate revocation
```

## Design Decisions

- **Cryptographic separation between passwords and high-entropy tokens:** human passwords (low entropy) require `PBKDF2` with 100,000 iterations and per-user salt; 32-byte `crypto/rand` activation tokens carry uniform entropy and can be indexed directly by `sha256.Sum256` (`[32]byte`) without ever storing plaintext tokens in the activations table.
- **Single-use consumption and injectable clock (`store.now`):** `POST /activations` deletes the token hash immediately upon lookup; reuse or expiration (> 24h) returns `401 Unauthorized`. The injectable clock tests expiration deterministically without `time.Sleep`.
- **Session lifecycle compatibility:** newly registered users can log in and query `GET /me`, observing `"activated": false` until `POST /activations` succeeds.

## Real-World Use Cases

- **SaaS onboarding with email verification (`POST /users` → `POST /activations`):** issuing single-use activation links while storing only their `SHA-256` digest so a read-only database leak cannot hijack unactivated accounts.
- **Human password storage (`PBKDF2-HMAC-SHA256`):** defending against offline dictionary and rainbow-table attacks via per-user cryptographic salts and high iteration counts.
- **Instantly revocable opaque sessions (`DELETE /sessions`):** immediate server-side logout for financial or admin consoles where waiting for stateless JWT expiration is unacceptable.

## Running Locally

From the repository root:

```powershell
go run ./projects/authentication-service
```

Listens on `:8087` (configurable via `AUTH_ADDR`) with `ReadHeaderTimeout: 5s`. Manual walkthrough:

```powershell
$reg = Invoke-RestMethod -Method Post -Uri http://localhost:8087/users -ContentType 'application/json' -Body '{"username":"ana","password":"correct-horse-42"}'
$session = Invoke-RestMethod -Method Post -Uri http://localhost:8087/sessions -ContentType 'application/json' -Body '{"username":"ana","password":"correct-horse-42"}'
Invoke-RestMethod -Uri http://localhost:8087/me -Headers @{ Authorization = "Bearer $($session.token)" }
Invoke-RestMethod -Method Post -Uri http://localhost:8087/activations -ContentType 'application/json' -Body (@{ token = $reg.activation_token } | ConvertTo-Json)
Invoke-RestMethod -Uri http://localhost:8087/me -Headers @{ Authorization = "Bearer $($session.token)" }
```

## Tests

```powershell
go test -v -cover ./projects/authentication-service
```

Tests verify duplicate registration rejection, invalid credentials, `outbox` delivery and SHA-256 digest indexing, account activation, single-use replay rejection, deterministic 24h token expiration, and session expiration/revocation.

## Limitations

Users, activation hashes, `outbox`, and sessions live in memory and reset on restart. In production, `POST /users` would never return `activation_token` in the HTTP response body, delivering it solely out-of-band via an email adapter; here it is exposed alongside the in-memory `outbox` for local verification without an SMTP server. Password reset, MFA, per-IP rate limiting, and TLS are omitted.

## Related Concepts and Bibliography

- [Account Activation and Hashed Tokens](../../12-security/token-activation-reset/README.en.md)
- [Signed-Token Protected API](../../12-security/secure-api/README.en.md)
- [HTTP Cookie Sessions](../../11-web-development/session-cookie/README.en.md)
- [Cloud Native Key-Value Store](../cloud-native-kv/README.en.md)
- **Reference Books ([catalog](../../references/books.en.md)):** Book 08 (*Let's Go*, Ch. 10) and Book 09 (*Let's Go Further*, Ch. 10, 12, 13 & 14).
