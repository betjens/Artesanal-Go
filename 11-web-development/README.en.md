# 11 — Web Development (`11-web-development`)

> 🌐 **Language / Idioma:** [Español](README.md) | **English**

## Pedagogical Goal

Build both server-side rendered (SSR) web applications and production-grade REST APIs using exclusively Go's standard library (`net/http`, `html/template`, `embed.FS`): XSS-safe templates with two-stage buffering, validated forms with anti-CSRF protection, hardened cookie sessions, CRUD + pointer-based partial `PATCH` updates, **Optimistic Concurrency Control (`409 Conflict`)**, embedded versioned SQL migrations, and **graceful shutdown**.

## Concepts and Recommended Order

| Order | Concept | Level | Status |
|---|---|---|---|
| 1 | [HTTP Cookie Sessions (`session-cookie`)](session-cookie/README.en.md) | Foundations / Deep Dive | Implemented and tested |
| 2 | [`html/template` Templates, Static Assets, Forms, and CSRF (`html-templates-forms-csrf`)](html-templates-forms-csrf/README.en.md) | Deep Dive | Implemented and tested |
| 3 | [Notes REST API: CRUD, `PATCH`, OCC, and SQL Migrations (`notes-api`)](notes-api/README.en.md) | Deep Dive / Advanced | Implemented and tested |

## Prerequisites

- [00 — `embed.FS`](../00-foundations/tooling-embed-tags/README.en.md), [01 — Interfaces](../01-go-language/interfaces/README.en.md), [05 — HTTP Testing](../05-testing-quality/http-testing/README.en.md), and [10 — HTTP and JSON](../10-networking-communication/http-json/README.en.md).

## Real-World Use Cases

- **Browser session management with instant server-side revocation (`session-cookie`):** B2B/B2C web portals issuing 256-bit (`crypto/rand`) opaque session IDs inside `HttpOnly` + `SameSite=Lax` + `Secure` cookies while supporting immediate server-side session termination on logout or incident response.
- **Single-binary server-side rendered web applications (`html-templates-forms-csrf`):** admin consoles, OAuth login/consent screens, and internal portals combining startup-cached templates, two-stage `bytes.Buffer` rendering, automatic XSS escaping, Post/Redirect/Get forms (`422` / `303`), constant-time CSRF tokens, and CSP headers.
- **Collaborative REST APIs and reproducible schema evolution (`notes-api`):** CRUD backends for SPAs and mobile clients using pointer-based partial `PATCH`, optimistic concurrency control (`expected_version` -> `409 Conflict`) to prevent *lost updates*, `X-Total-Count` pagination, embedded SQL migrations, and graceful shutdown.

## Architectural Thinking

An HTTP handler should limit itself to **translating transport concerns**: bounding request body sizes (`http.MaxBytesReader`), validating inputs and CSRF tokens/credentials, delegating to domain/storage ports while propagating `r.Context()`, and mapping semantic errors (`errNotFound` -> `404`, `errEditConflict` -> `409`) without leaking internal stack traces to clients.

## Running and Testing

From the repository root:

```powershell
go test -v -cover ./11-web-development/...
```

- `notes-api`: `:8080` (`HTTP_ADDR`)
- `session-cookie`: `:8081`
- `html-templates-forms-csrf`: `:8091`

## External Dependencies and Fakes

- **External dependencies:** None (100% standard library).
- **Available fakes:** `fakeDB` (concurrent `noteStore` implementation with version tracking, cancellation, and failure injection) and `fakeSQLMigrationTarget` (local verifier for ordering, idempotency, and rollback of `.up.sql`/`.down.sql` migrations without PostgreSQL).

## Related Sections and References

- Related to: [12 — Security](../12-security/README.en.md), [Movies REST API](../projects/movies-api/README.en.md), and [Authentication Service](../projects/authentication-service/README.en.md).
- **Bibliography:** [Book 08 — *Let's Go*](../references/books.en.md) (Ch. 1–13 complete); [Book 09 — *Let's Go Further*](../references/books.en.md) (Ch. 1–9); [Book 06 — *100 Go Mistakes*](../references/books.en.md) (Ch. 04 and Ch. 09).
