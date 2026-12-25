# HTTP Cookie Sessions (`session-cookie`)

> 🌐 **Language / Idioma:** [Español](README.md) | **English**

## 1. Definition and Why It Exists

HTTP is a *stateless* protocol: each request is independent of previous ones. To remember a user's identity across requests in browser-facing applications without trusting mutable state on the client, the server generates an **opaque, cryptographically random session identifier**, stores the associated state server-side, and hands the client only that identifier inside a **hardened HTTP cookie**.

## 2. Mental Model and How It Works

In [main.go](main.go):
- **Cryptographic entropy (`crypto/rand`):** `store.create` generates 32 random bytes (256 bits) encoded as URL-safe Base64, making active sessions infeasible to guess or enumerate.
- **Cookie security attributes (`artesanal_session`):**
  - `HttpOnly: true`: prevents JavaScript (`document.cookie`) from reading the token in the event of an XSS flaw.
  - `SameSite: http.SameSiteLaxMode`: mitigates automatic cookie transmission on third-party cross-site requests.
  - `Secure: store.secure`: controlled via `COOKIE_SECURE` (`false` only on `http://localhost`; mandatory `true` over HTTPS in production).
  - `Expires`: explicit 30-minute expiration enforced and lazily purged server-side (`store.get`).
- **Dual invalidation (`store.delete`):** removes the entry from the server-side map **and** sends `MaxAge: -1` instructing the browser to discard the cookie.

## 3. Real-World Use Cases

- **Stateful browser authentication for same-site web portals (256-bit `crypto/rand`):** banking portals, SaaS dashboards, and internal back-offices where browsers hold only an unguessable opaque identifier while privileges and user state stay exclusively server-side.
- **Browser session-theft mitigation (`HttpOnly` + `SameSite=Lax` + `Secure`):** shielding session tokens from injected JavaScript (`document.cookie`), blocking automatic cross-site cookie attachment, and preventing plaintext transmission under production HTTPS (`COOKIE_SECURE=true`).
- **Immediate server-side revocation and dual logout cleanup (`DELETE /session` + `MaxAge: -1`):** terminating active sessions instantly upon logout, password rotation, or employee offboarding by purging server state and instructing the browser to drop the cookie in one step.

## 4. Architectural Thinking, Boundaries, and Trade-offs

- **Opaque server-side sessions vs stateless signed tokens (JWT in [secure-api](../../12-security/secure-api/README.en.md)):**
  - Opaque sessions support **immediate revocation** (`DELETE /session`) without complex deny-lists, at the cost of requiring shared storage or sticky routing across multiple server replicas.
  - Cookies automatically attached by browsers require an anti-**CSRF** strategy (`SameSite`, origin verification, or CSRF tokens) on state-mutating operations.
- **Scope of this example:** `POST /session` isolates the cookie transport and lifecycle mechanics assuming an already-verified identity; full credential validation with PBKDF2 is integrated in [Authentication Service](../../projects/authentication-service/README.en.md).

## 5. Bad vs Good

```go
// BAD: generating sequential or math/rand session IDs, omitting HttpOnly, and not deleting server state on logout.
tokenBad := strconv.Itoa(nextID) // Predictable: enables trivial Session Hijacking of other users' accounts.

// GOOD: 256 bits from crypto/rand + HttpOnly + SameSite + server-side expiration enforcement.
var tokenBytes [32]byte
_, err := rand.Read(tokenBytes[:])
```

### Common Mistakes
- Trusting the browser to stop sending an expired cookie without checking `time.Now().After(session.expiresAt)` on the server (an attacker using `curl` can replay any cookie indefinitely).
- Deploying over HTTPS while forgetting `Secure: true`, exposing the cookie if the client makes an accidental `http://` request.

## 6. When to Use / When to Avoid

- **Use it:** in same-site browser web applications where instant revocation and `HttpOnly` protection are priorities.
- **Avoid it:** in CLI clients, SDKs, or machine-to-machine integrations, where explicit `Authorization: Bearer` tokens are cleaner.

## 7. Running and Testing

From the repository root:

```powershell
Copy-Item .env.example .env
go test -v -cover ./11-web-development/session-cookie
go run ./11-web-development/session-cookie
```

Listens on `:8081` (`POST /session` with `{"user":"ana"}`, `GET /session`, and `DELETE /session`).

## 8. Related Topics and Bibliographic References

- **Compare with:** [Protected API with Bearer JWT](../../12-security/secure-api/README.en.md) and [Authentication Service](../../projects/authentication-service/README.en.md).
- **Reference books ([catalog](../../references/books.en.md)):**
  - **Book 08 — *Let's Go***: Ch. 8 (*Sessions & Stateful HTTP*) and Ch. 10 (*Authentication, Logout & session security*).
