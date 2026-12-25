# Notes REST API: CRUD, `PATCH`, Optimistic Concurrency, and SQL Migrations (`notes-api`)

> 🌐 **Language / Idioma:** [Español](README.md) | **English**

## 1. Definition and Why It Exists

Following **Book 09 (*Let's Go Further*, Ch. 1–6 and Ch. 9)**, a production REST API in Go goes well beyond creating and reading JSON: it requires **partial updates (`PATCH`)** that distinguish omitted fields from empty strings, **optimistic concurrency control (`Version` -> `409 Conflict`)** to prevent *lost updates* across concurrent clients, **pagination metadata (`X-Total-Count`)**, **embedded versioned SQL migrations**, and **graceful shutdown** — all decoupled behind interfaces so everything runs and tests locally in memory without PostgreSQL or Docker.

## 2. Mental Model and How It Works

- **Storage boundary ([api.go](api.go) / [fake_db.go](fake_db.go)):** `api` consumes `noteStore`. `fakeDB` tracks `Version` initialized to `1` and incremented on every `Update` or `Patch`, honors `ctx.Err()`, and supports failure injection (`setFailure`).
- **Pointer-based partial updates (`NotePatchInput`):**
  - In Go, a `Body string` field decoded from `{}` evaluates to `""`, making it impossible to tell whether the caller omitted `"body"` or intentionally cleared the note's body.
  - Declaring `Title *string` and `Body *string` removes the ambiguity: `nil` means *"not sent — keep current value"*, whereas `&""` means *"explicitly sent as empty"*.
- **Optimistic Concurrency Control (`ExpectedVersion`):**
  - In real SQL the statement is `UPDATE notes SET ..., version = version + 1 WHERE id = $1 AND version = $2`. If two users read `version = 1`, the first increments it to `2` and the second matches zero rows for `version = 1`, returning `errEditConflict` -> **`409 Conflict`**.
- **Embedded SQL migrations ([migrations.go](migrations.go) and `migrations/*.sql`):**
  - `//go:embed migrations/*.sql` bundles `0001_create_notes` and `0002_add_notes_version` (`up` and `down`).
  - `MigrateUp` and `MigrateDownLast` operate against the `sqlMigrationExecutor` interface, verifying lexicographical order, idempotency, and rollback against `fakeSQLMigrationTarget` without requiring an external SQL server.

## 3. Real-World Use Cases

- **Unambiguous partial updates in profile, ticket, or document APIs (`PATCH` with `*string`):** SPA and mobile endpoints allowing callers to modify just one field (`{"title":"Updated"}`) or intentionally clear an optional field (`{"body":""}`) without clobbering untouched attributes.
- **Collaborative editing immune to *lost updates* (*Optimistic Concurrency Control* -> `409 Conflict`):** inventory back-offices, wikis, or CRMs where concurrent operators edit the same record and `expected_version` blocks stale writes from silently overwriting a teammate's save.
- **Filtered, allowlist-sorted, and paginated listings (`X-Total-Count`):** data-grid endpoints serving bounded pages (`q`, `sort`, `order`, `limit`, `offset`) while preventing SQL injection in dynamic `ORDER BY` clauses.
- **Binary-embedded SQL schema migrations and zero-downtime restarts (`//go:embed` + *graceful shutdown*):** containerized rollouts that apply or roll back numbered SQL migrations (`0001`, `0002`) idempotently and drain in-flight HTTP requests cleanly upon `SIGINT`/`SIGTERM`.

## 4. Architectural Thinking, Fake vs Real PostgreSQL, and Trade-offs

- **Optimistic concurrency vs pessimistic locking:** in stateless HTTP you cannot hold an open `SELECT ... FOR UPDATE` database transaction while a user spends 3 minutes editing in a browser. Passing `version` in the JSON payload defers conflict detection to the exact instant of the `PATCH` with zero lock contention.
- **Explicit limits of the fakes:** `fakeDB` and `fakeSQLMigrationTarget` verify HTTP contracts, in-memory concurrency, and migration version flows, but they do not validate PostgreSQL SQL dialect syntax or real `CHECK`/`FOREIGN KEY` constraints.

## 5. Bad vs Good

```go
// BAD 1: using a plain `string` in a PATCH payload (`if input.Body != "" { note.Body = input.Body }`):
// prevents callers from intentionally clearing a note's body (`{"body": ""}`).

// BAD 2: running `SELECT` followed by `UPDATE notes WHERE id = $1` without `AND version = $2` (guaranteed Lost Update!).

// GOOD: `*string` pointers on `NotePatchInput` + atomic `ExpectedVersion` check -> HTTP 409 Conflict.
```

### Common Mistakes
- Concatenating `sort` or `order` query parameters directly into SQL instead of validating them against a strict allowlist (`title`, `created_at`, `asc`, `desc`).
- Editing an `.up.sql` migration file that has already been applied in production instead of adding a new numbered migration (`0003_...`).

## 6. Running, Routes, and Testing

From the repository root:

```powershell
Copy-Item .env.example .env
go test -v -cover ./11-web-development/notes-api
go run ./11-web-development/notes-api
```

The server listens on `HTTP_ADDR` (defaults to `:8080`):

| Method | Route | Action |
|---|---|---|
| `GET` | `/notes` | List notes (`q`, `sort`, `order`, `limit`, `offset`) + `X-Total-Count` header |
| `POST` | `/notes` | Create note (`Version = 1`) |
| `GET` | `/notes/{id}` | Fetch a single note |
| `PUT` | `/notes/{id}` | Replace title and body |
| `PATCH` | `/notes/{id}` | Partial update (`title`, `body`, `expected_version` -> `409` if stale) |
| `DELETE` | `/notes/{id}` | Delete note (`204 No Content`) |

## 7. Related Topics and Bibliographic References

- **Related to:** [HTML Templates, Forms, and CSRF](../html-templates-forms-csrf/README.en.md), [MVCC Isolation](../../08-data-systems/mvcc-isolation-anomalies/README.en.md), and [Movies REST API](../../projects/movies-api/README.en.md).
- **Reference books ([catalog](../../references/books.en.md)):**
  - **Book 09 — *Let's Go Further***: Ch. 2 (*Strict JSON decoding*), Ch. 4 (*SQL Migrations*), Ch. 5 (*Partial updates with pointers & Optimistic concurrency control*), Ch. 6 (*Filtering, Sorting, Pagination & totals*), and Ch. 9 (*Graceful Shutdown*).
