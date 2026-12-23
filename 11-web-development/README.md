# 11 — Desarrollo web (`11-web-development`)

> 🌐 **Idioma / Language:** **Español** | [English](README.en.md)

## Objetivo pedagógico

Construir tanto aplicaciones web renderizadas en servidor (SSR) como APIs REST de producción utilizando exclusivamente la biblioteca estándar de Go (`net/http`, `html/template`, `embed.FS`): plantillas seguras contra XSS con buffer en dos pasos, formularios validados con protección anti-CSRF, sesiones con cookies endurecidas, operaciones CRUD + `PATCH` parcial con punteros, **Optimistic Concurrency Control (`409 Conflict`)**, migraciones SQL versionadas embebidas y apagado ordenado (*graceful shutdown*).

## Conceptos y orden recomendado

| Orden | Concepto | Nivel | Estado |
|---|---|---|---|
| 1 | [Sesiones con cookie HTTP (`session-cookie`)](session-cookie/README.md) | Fundamentos / Profundización | Implementado y probado |
| 2 | [Plantillas `html/template`, estáticos, formularios y CSRF (`html-templates-forms-csrf`)](html-templates-forms-csrf/README.md) | Profundización | Implementado y probado |
| 3 | [API REST de notas: CRUD, `PATCH`, OCC y Migraciones SQL (`notes-api`)](notes-api/README.md) | Profundización / Avanzado | Implementado y probado |

## Prerrequisitos

- [00 — `embed.FS`](../00-foundations/tooling-embed-tags/README.md), [01 — Interfaces](../01-go-language/interfaces/README.md), [05 — Pruebas HTTP](../05-testing-quality/http-testing/README.md) y [10 — HTTP y JSON](../10-networking-communication/http-json/README.md).

## Casos de uso

- Aplicaciones web SSR con layouts cacheados, activos CSS/JS incrustados en el binario, cabeceras CSP/seguridad y defensa CSRF.
- APIs REST colaborativas que previenen *lost updates* mediante `expected_version` y versionan sus migraciones SQL junto al código.

## Pensamiento de arquitectura

Un handler HTTP debe limitarse a **traducir transporte**: acotar el tamaño del cuerpo (`http.MaxBytesReader`), validar entradas y tokens CSRF/credenciales, delegar en puertos del dominio/almacenamiento propagando `r.Context()` y mapear errores semánticos (`errNotFound` -> `404`, `errEditConflict` -> `409`) sin filtrar trazas internas al cliente.

## Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
go test -v -cover ./11-web-development/...
```

- `notes-api`: `:8080` (`HTTP_ADDR`)
- `session-cookie`: `:8081`
- `html-templates-forms-csrf`: `:8091`

## Dependencias externas y fakes

- **Dependencias externas:** Ninguna (100 % biblioteca estándar).
- **Fakes disponibles:** `fakeDB` (implementación concurrente de `noteStore` con control de versiones, cancelación e inyección de fallos) y `fakeSQLMigrationTarget` (verificador local de orden, idempotencia y *rollback* de migraciones `.up.sql`/`.down.sql` sin PostgreSQL).

## Secciones relacionadas y referencias

- Relacionado con: [12 — Seguridad](../12-security/README.md), [Movies REST API](../projects/movies-api/README.md) y [Authentication Service](../projects/authentication-service/README.md).
- **Bibliografía:** [Libro 08 — *Let's Go*](../references/books.md) (Cap. 1–13 completo); [Libro 09 — *Let's Go Further*](../references/books.md) (Cap. 1–9); [Libro 06 — *100 Go Mistakes*](../references/books.md) (Cap. 04 y Cap. 09).
