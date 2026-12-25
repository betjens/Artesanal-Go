# Movies REST API

> 🌐 **Language / Idioma:** [Español](README.md) | **English**

## Scope

CRUD REST API for movies featuring filtering, total-count pagination, partial updates (`PATCH`), and per-record integer **Optimistic Concurrency Control (OCC)**. Built exclusively with the Go 1.27 standard library and a concurrent in-memory store.

## Architecture

The HTTP handler in [api.go](api.go) validates routes, strict single-object JSON (`DisallowUnknownFields`), and query parameters. `memoryStore` in [store.go](store.go) protects the collection and ID sequence with `sync.RWMutex`. The handler depends on the `movieStore` interface so the entire API can be tested without network sockets or external databases.

## Design Decisions

- **Versioning and Optimistic Concurrency Control:** every movie starts at `version: 1` and increments on every successful `PUT` or `PATCH`. On `PATCH /movies/{id}`, clients may supply `"expected_version"`; if it differs from the stored version, the store aborts atomically under the mutex and returns `409 Conflict` to prevent lost updates.
- **Pointer-based partial updates:** `MoviePatchInput` uses pointers (`*string`, `*int`, `*float64`) to distinguish omitted fields from zero values and validates the merged entity before saving.
- **Pagination metadata in headers:** `GET /movies` computes total matching records (`q`, `year`) first and exposes `X-Total-Count` before slicing the page via `offset` and `limit`.

## Real-World Use Cases

- **Collaborative back-office and catalog editors (`409 Conflict` OCC):** preventing two operators from silently overwriting each other's edits on the same record via `expected_version`.
- **Bandwidth-conscious web and mobile forms (pointer-based `PATCH`):** updating only modified fields (e.g., `rating`) while cleanly distinguishing omitted JSON keys (`nil`) from explicit zero values (`0.0`).
- **Paginated UI data tables (`X-Total-Count`):** powering search (`q`, `year`), allowlisted column sorting, and exact page-count rendering in frontend clients.

## Running Locally

From the repository root:

```powershell
go run ./projects/movies-api
```

Listens on `:8086` (configurable via `MOVIES_ADDR`) with `ReadHeaderTimeout: 5s`. State starts empty and resets when the process stops.

| Method | Path | Action |
| --- | --- | --- |
| `GET` | `/movies` | List with optional `q`, `year`, `sort`, `order`, `limit`, and `offset`; sets `X-Total-Count` header |
| `POST` | `/movies` | Create a movie (`version = 1`) |
| `GET` | `/movies/{id}` | Fetch a movie by ID |
| `PUT` | `/movies/{id}` | Replace a movie and increment `version` |
| `PATCH` | `/movies/{id}` | Partially update fields with optional OCC (`expected_version`) and increment `version` |
| `DELETE` | `/movies/{id}` | Delete a movie |
| `GET` | `/healthz` | Health probe |

`sort` accepts `title` or `year`; `order` accepts `asc` or `desc`; `limit` ranges from 1 to 100 (default 20). Allowed year range is 1888–2100 and rating range is 0–10.

```powershell
curl.exe -X POST http://localhost:8086/movies -H "Content-Type: application/json" -d '{"title":"Arrival","director":"Denis Villeneuve","year":2016,"rating":8.0}'
curl.exe -X PATCH http://localhost:8086/movies/1 -H "Content-Type: application/json" -d '{"rating":8.6,"expected_version":1}'
curl.exe -i "http://localhost:8086/movies?q=arrival&sort=year&order=desc&limit=10&offset=0"
```

## Tests

```powershell
go test -v -cover ./projects/movies-api
```

Tests cover full CRUD, partial `PATCH`, `409 Conflict` rejection on stale version, validation, filtering, sorting, pagination with `X-Total-Count`, and missing IDs.

## Limitations

Data is not persisted to disk, and authentication or full-text search indexes are omitted. Optimistic concurrency control operates within a single in-memory process and does not replace distributed SQL transactions.

## Related Concepts and Bibliography

- [HTTP and JSON API](../../10-networking-communication/http-json/README.en.md)
- [HTTP Testing](../../05-testing-quality/http-testing/README.en.md)
- [Notes REST API](../../11-web-development/notes-api/README.en.md)
- [MVCC, Isolation, and Anomalies](../../08-data-systems/mvcc-isolation-anomalies/README.en.md)
- **Reference Books ([catalog](../../references/books.en.md)):** Book 09 (*Let's Go Further*, Ch. 1, 2, 5, 6, 8 & 9).
