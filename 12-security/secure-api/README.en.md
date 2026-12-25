# Protected API (`secure-api`)

> 🌐 **Language / Idioma:** [Español](README.md) | **English**

## 1. Definition and Why It Exists

Exposing an API requires complementary layers of defense (*defense in depth*). This unit implements five core backend security controls with **zero external dependencies**: **PBKDF2 password key derivation**, **signed JWT authentication (HMAC-SHA256)**, **role-based authorization (RBAC)**, **cross-origin resource sharing (CORS with preflight)**, and **per-IP request rate limiting**.

## 2. Mental Model and How It Works

In [main.go](main.go):
1. **Secure password storage (`newAccount` / `matches`):** generates a 16-byte random `salt` via `crypto/rand`, derives a 32-byte key via `pbkdf2.Key(sha256.New, ..., 100000, 32)`, and verifies matches in constant time with `subtle.ConstantTimeCompare`.
2. **Strict JWT issuance and verification (`signToken` / `verifyToken`):**
   - Signs `header.payload` with `HMAC-SHA256` using `TOKEN_SECRET` (>= 32 bytes).
   - On verification, checks 3-segment structure, cryptographic integrity via `hmac.Equal`, that `alg == "HS256"` and `typ == "JWT"` (preventing `alg: "none"` algorithm-confusion attacks), and expiration `result.Expires > now.Unix()`.
3. **Authentication vs Authorization separation:** the `authenticate` middleware validates the Bearer token and injects `claims` into `r.Context()` under a private typed key (`type claimsContextKey struct{}`); the `GET /admin` handler subsequently checks whether `value.Role == "admin"` (`401` vs `403`).
4. **CORS + Preflight and Rate Limiting:** validates `Origin` against `allowedOrigin`, sets `Vary: Origin`, handles `OPTIONS` preflight requests, and enforces a windowed per-IP rate limit (`429 Too Many Requests`).

## 3. Real-World Use Cases

- **Offline- and timing-attack-resistant login endpoints (`PBKDF2` + `ConstantTimeCompare`):** SaaS `/login` handlers storing credentials with a unique 128-bit cryptographic salt and 100,000 SHA-256 iterations while preventing timing side-channel leaks.
- **Stateless Bearer authentication for SPAs, mobile apps, and CLIs (`HMAC-SHA256 JWT`):** short-lived (15-minute) tokens enforcing strict header checks (`alg == "HS256"`, `typ == "JWT"`) and `hmac.Equal` signature verification to avoid per-request session-store lookups and defeat `alg: "none"` exploits.
- **Role-based authorization via typed request context (`authenticate` + RBAC):** privileged endpoints (`GET /admin`) where middleware injects verified claims under a private `claimsContextKey` type and handlers cleanly separate unauthenticated callers (`401`) from insufficient privileges (`403`).
- **Controlled cross-origin access and brute-force throttling (`CORS` + *Rate Limiting*):** APIs called from a separate frontend origin (`https://app.example.com` -> `https://api.example.com`) serving `OPTIONS` preflights with `Vary: Origin` while blocking per-IP credential-stuffing bursts with `429 Too Many Requests`.

## 4. Architectural Thinking, Boundaries, and Trade-offs

- **Stateless JWT vs opaque sessions ([session-cookie](../../11-web-development/session-cookie/README.en.md)):** a valid JWT avoids querying a database on every request, yet **cannot be revoked individually before expiration** without introducing a shared revocation list; therefore its lifetime must remain short (15 minutes here).
- **CORS is not authentication:** CORS merely instructs honest browsers which origins are allowed to read responses; non-browser attackers ignore CORS completely.
- **Rate limiter boundary around `r.RemoteAddr`:** when deployed behind a reverse proxy ([15 — Nginx](../../15-configuration-deployment/README.en.md)), `RemoteAddr` reflects the proxy's IP unless `X-Forwarded-For` is extracted reliably from trusted proxies only.

## 5. Bad vs Good

```go
// BAD: storing unsalted fast SHA-256 hashes, comparing hashes with `==`, using string Context keys,
// or trusting the JWT `alg` header before verifying it matches "HS256".
if string(computedHash) == string(storedHash) {} // Leaks timing side-channel information.

// GOOD: PBKDF2 with unique salt + ConstantTimeCompare + hmac.Equal + private context key type.
type claimsContextKey struct{}
```

### Common Mistakes
- Returning `Access-Control-Allow-Origin: *` on credentialed routes or omitting `Vary: Origin` (causing intermediate cache poisoning).
- Hardcoding signing secrets in source code instead of injecting them from the environment and enforcing a minimum length (`len(secret) >= 32`).

## 6. When to Use / When to Avoid

- **Use short-lived Bearer JWTs:** in architectures with multiple verifying services or non-cookie clients.
- **Avoid:** placing sensitive secrets inside a JWT payload (it is Base64-encoded — **signed, not encrypted**: anyone holding the token can decode its claims).

## 7. Running and Testing

From the repository root:

```powershell
Copy-Item .env.example .env
go test -v -cover ./12-security/secure-api
go run ./12-security/secure-api
```

Listens on `:8082` (local demo account: `admin` / `demo`):

```powershell
$login = Invoke-RestMethod -Method Post -Uri http://localhost:8082/login -ContentType 'application/json' -Body '{"username":"admin","password":"demo"}'
Invoke-RestMethod -Uri http://localhost:8082/admin -Headers @{ Authorization = "Bearer $($login.token)" }
```

## 8. Related Topics and Bibliographic References

- **Related to:** [TLS and mTLS](../../10-networking-communication/tls/README.en.md), [HTTP Cookie Sessions](../../11-web-development/session-cookie/README.en.md), and [Authentication Service](../../projects/authentication-service/README.en.md).
- **Reference books ([catalog](../../references/books.en.md)):**
  - **Book 09 — *Let's Go Further***: Ch. 8 (*Rate Limiting*), Ch. 13 (*Authentication vs Authorization*), Ch. 14 (*CORS & Preflight requests*), and Ch. 18 (*Authentication with JWT*).
  - **Book 08 — *Let's Go***: Ch. 10 (*Password encryption*) and Ch. 11 (*Request Context for auth*).
  - **Book 01 — *Learning Go***: Ch. 14 (*Typed context keys*).
