# Account Activation and Password Reset with Hashed Tokens (`token-activation-reset`)

> 🌐 **Language / Idioma:** [Español](README.md) | **English**

## 1. Definition and Why It Exists

Email verification and password recovery flows issue temporary high-privilege credentials. If an application stores those tokens in plaintext inside a `tokens` table, any read-only SQL leak (an exposed backup or SQL injection in an unrelated table) lets an attacker immediately hijack user accounts. Following **Book 09 (*Let's Go Further*, Ch. 12 and 18)**, the server generates a high-entropy random token, **delivers the plaintext exclusively to the user (via an email adapter), and persists only its `SHA-256` hash** bound to a strict purpose (`scope`) and expiration timestamp.

## 2. Mental Model and How It Works

In [main.go](main.go):
1. **High-entropy generation (`IssueToken`):** reads 20 bytes (160 bits) from `crypto/rand` and encodes them in unpadded `Base32` (easy to copy/paste in email links without ambiguous URL characters).
2. **Why fast `SHA-256` here vs slow `PBKDF2` for passwords?**
   - Human-chosen passwords have **low entropy** and are vulnerable to dictionary and GPU brute-force attacks: they demand slow salted KDFs (`PBKDF2`, `Argon2`, `bcrypt`).
   - A token generated from 160 bits of `crypto/rand` spans $2^{160}$ uniform combinations (**infeasible to brute-force**): a single fast `SHA-256` digest completely protects the stored secret without spending 100 ms of CPU per authenticated request.
3. **Isolation by `TokenScope` and single-use consumption (`consumeLocked`):**
   - Each record binds `(hash, userID, scope, expiresAt)`. A token issued with `ScopeActivation` fails with `ErrInvalidOrExpiredToken` if someone attempts to redeem it against `ResetPassword`.
   - As soon as a token is validly consumed, every pending token for that `(userID, scope)` is deleted, guaranteeing strict **single-use** semantics.

## 3. Real-World Use Cases

- **SQL-dump-resilient password reset and *magic links* (160-bit `crypto/rand` + `SHA-256`):** `tokens` tables persisting only the SHA-256 digest so an attacker who obtains a read-only database backup or replica snapshot cannot redeem live account-recovery links.
- **Strict purpose isolation across credential flows (`TokenScope`):** identity services issuing separate tokens for signup verification (`ScopeActivation`), password recovery (`ScopePasswordReset`), and email changes so a welcome link can never be replayed on a password-reset endpoint.
- **Atomic single-use invalidation and SMTP-free CI testing (`consumeLocked` + fake `outbox`):** transactional redemption that purges every pending token for `(userID, scope)` on first valid use, verified deterministically via an injectable clock (`now`) without real mail servers or `time.Sleep`.

## 4. Architectural Thinking: Stateful Tokens vs Stateless JWT for Reset Flows

- **Avoid stateless JWTs for password resets:** a JWT valid for 30 minutes could be replayed 5 times within that window unless you maintain server-side state to invalidate it after first use. Storing a 32-byte `SHA-256` hash in the database produces shorter URLs, supports instant revocation, and guarantees single-use redemption.

## 5. Bad vs Good

```go
// BAD 1: storing `plaintextToken` in the SQL `tokens.token` column
// or failing to separate `scope` (allowing a welcome activation link to reset a password!).

// BAD 2: generating predictable UUIDv4 values with `math/rand` or failing to delete the token upon redemption.

// GOOD: 160+ bits from `crypto/rand` + store only `sha256.Sum256([]byte(plaintext))` + `Scope` + immediate purge.
```

### Common Mistakes
- Revealing on the *"Forgot your password?"* endpoint whether an email address exists in the database (enables user enumeration; always return the exact same generic `202 Accepted` response).
- Logging the full recovery URL containing the plaintext token in production logs.

## 6. When to Use / When to Avoid

- **Use it:** for every opaque out-of-band token (email links, SMS codes, show-once API keys).
- **Avoid:** applying raw `SHA-256` to human-chosen passwords or short PINs (always use PBKDF2 / Argon2id as in [secure-api](../secure-api/README.en.md)).

## 7. Running and Testing

From the repository root:

```powershell
go run ./12-security/token-activation-reset
go test -v -cover ./12-security/token-activation-reset
```

Expected output:

```text
user=ana@example.com activated=true outbox-count=1
```

## 8. Related Topics and Bibliographic References

- **Related to:** [Protected API (PBKDF2 and JWT)](../secure-api/README.en.md), [Authentication Service](../../projects/authentication-service/README.en.md), and [Background Email Worker](../../projects/background-email-worker/README.en.md).
- **Reference books ([catalog](../../references/books.en.md)):**
  - **Book 09 — *Let's Go Further***: Ch. 12 (*User Activation & Secure Tokens: hashing tokens with SHA-256, scopes & cleanup*) and Ch. 18 (*Password resets*).
