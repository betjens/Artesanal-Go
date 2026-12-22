# 11 — Desarrollo web (`11-web-development`)

## Objetivo pedagógico

Construir aplicaciones y APIs HTTP robustas con `net/http` de la biblioteca estándar: enrutamiento por método y parámetros, inyección de dependencias mediante interfaces, decodificación y validación estricta de JSON, filtrado/paginación, estado por cookies de sesión y apagado ordenado (*graceful shutdown*).

## Conceptos y orden recomendado

| Orden | Concepto | Nivel | Estado |
|---|---|---|---|
| 1 | [Sesiones con cookie HTTP](session-cookie/README.md) | Fundamentos / Profundización | Implementado y probado |
| 2 | [API REST de notas con FakeDB](notes-api/README.md) | Profundización | Implementado y probado |
| 3 | Plantillas `html/template`, formularios + CSRF, migraciones SQL fake, `PATCH` y Optimistic Concurrency Control | Profundización / Avanzado | Planificado (Hito 7) |

## Prerrequisitos

- [01 — Interfaces](../01-go-language/interfaces/README.md), [05 — Pruebas HTTP](../05-testing-quality/http-testing/README.md) y [10 — HTTP y JSON](../10-networking-communication/http-json/README.md).

## Casos de uso

- Backends REST CRUD desacoplados del motor SQL mediante puertos de repositorio.
- Aplicaciones web orientadas a navegador que mantienen estado de sesión en servidor con cookies seguras (`HttpOnly`, `SameSite`).

## Pensamiento de arquitectura

Un handler HTTP debe limitarse a **traducir transporte**: acotar tamaño del cuerpo (`http.MaxBytesReader`), rechazar campos desconocidos, validar parámetros, invocar la interfaz de almacenamiento/dominio propagando `r.Context()` y mapear errores de dominio (`errNotFound`) a estados HTTP (`404` vs `500`) sin exponer detalles internos. Además, `net/http` de Go 1.22+ resuelve rutas con método y comodines (`GET /notes/{id}`), haciendo innecesario añadir routers de terceros para APIs estándar.

## Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
go test -cover ./11-web-development/...
go run ./11-web-development/notes-api
go run ./11-web-development/session-cookie
```

- `notes-api` escucha en `:8080` (`HTTP_ADDR`).
- `session-cookie` escucha en `:8081`.

## Dependencias externas y fakes

- **Dependencias externas:** Ninguna.
- **Fakes disponibles:** `fakeDB` ([notes-api/fake_db.go](notes-api/fake_db.go)) implementa la interfaz `noteStore` en memoria con soporte concurrente (`sync.RWMutex`), filtrado, ordenación, paginación, respeto a cancelación de `context.Context` e inyección controlada de fallos, permitiendo ejecutar y probar toda la API sin PostgreSQL ni Docker.

## Secciones relacionadas y referencias

- Relacionado con: [12 — Seguridad](../12-security/README.md), [Movies REST API](../projects/movies-api/README.md) y [Authentication Service](../projects/authentication-service/README.md).
- **Bibliografía:** [Libro 08 — *Let's Go*](../references/books.md) (Cap. 1–13); [Libro 09 — *Let's Go Further*](../references/books.md) (Cap. 1–9); [Libro 06 — *100 Go Mistakes*](../references/books.md) (Cap. 09: HTTP y recursos).
