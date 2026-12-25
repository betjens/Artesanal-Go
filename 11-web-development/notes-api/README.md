# API REST de notas: CRUD, `PATCH`, Concurrencia Optimista y Migraciones SQL (`notes-api`)

> 🌐 **Idioma / Language:** **Español** | [English](README.en.md)

## 1. Definición y por qué existe

Siguiendo **Libro 09 (*Let's Go Further*, Cap. 1–6 y Cap. 9)**, una API REST de producción en Go va más allá de crear y leer JSON: requiere **actualizaciones parciales (`PATCH`)** que distingan campos omitidos de cadenas vacías, **control de concurrencia optimista (`Version` -> `409 Conflict`)** para impedir *lost updates* entre clientes, **metadatos de paginación (`X-Total-Count`)**, **migraciones SQL versionadas embebidas** y **apagado ordenado (*graceful shutdown*)** — todo desacoplado tras interfaces para ejecutarse y probarse localmente en memoria sin PostgreSQL ni Docker.

## 2. Modelo mental y cómo funciona

- **Frontera de almacenamiento ([api.go](api.go) / [fake_db.go](fake_db.go)):** `api` consume `noteStore`. `fakeDB` mantiene `Version` inicializada en `1` e incrementada en cada `Update` o `Patch`, respeta `ctx.Err()` y permite inyectar fallos (`setFailure`).
- **Actualizaciones parciales con punteros (`NotePatchInput`):**
  - En Go un campo `Body string` decodificado desde `{}` vale `""`, haciendo imposible saber si el usuario omitió `"body"` o quiso borrar el cuerpo de la nota.
  - Declarar `Title *string` y `Body *string` resuelve la ambigüedad: `nil` significa *"no enviado, conserva el valor actual"*, mientras `&""` significa *"enviado explícitamente vacío"*.
- **Optimistic Concurrency Control (`ExpectedVersion`):**
  - En SQL real la consulta es `UPDATE notes SET ..., version = version + 1 WHERE id = $1 AND version = $2`. Si dos usuarios leyeron `version = 1`, el primero incrementa a `2` y el segundo no encuentra ninguna fila con `version = 1`, devolviendo `errEditConflict` -> **`409 Conflict`**.
- **Migraciones SQL embebidas ([migrations.go](migrations.go) y `migrations/*.sql`):**
  - `//go:embed migrations/*.sql` empaqueta `0001_create_notes` y `0002_add_notes_version` (`up` y `down`).
  - `MigrateUp` y `MigrateDownLast` operan contra la interfaz `sqlMigrationExecutor`, verificando orden lexicográfico, idempotencia y *rollback* contra `fakeSQLMigrationTarget` sin exigir un servidor SQL externo.

## 3. Casos de uso

- **Edición parcial sin ambigüedad en APIs de perfiles, tickets o documentos (`PATCH` con `*string`):** endpoints consumidos por SPAs y apps móviles que permiten actualizar solo el título (`{"title":"Nuevo"}`) o vaciar explícitamente un campo opcional (`{"body":""}`) sin sobrescribir el resto del recurso.
- **Edición colaborativa sin pérdida de cambios (*Optimistic Concurrency Control* -> `409 Conflict`):** gestores de inventario, wikis o CRMs donde dos operadores editan el mismo registro simultáneamente y `expected_version` impide que el segundo sobrescriba en silencio los cambios guardados por el primero.
- **Listados filtrados, ordenados por lista blanca y paginados (`X-Total-Count`):** tablas de datos en interfaces web que consultan lotes acotados (`q`, `sort`, `order`, `limit`, `offset`) sin riesgo de inyección SQL en cláusulas `ORDER BY`.
- **Evolución de esquema SQL empaquetada con el binario y apagado limpio (`//go:embed` + *graceful shutdown*):** despliegues automatizados en contenedores que aplican o revierten migraciones versionadas (`0001`, `0002`) de forma idempotente y drenan peticiones HTTP en vuelo al recibir `SIGINT`/`SIGTERM`.

## 4. Pensamiento arquitectónico, fake vs PostgreSQL real y trade-offs

- **Concurrencia optimista vs Bloqueo pesimista:** en HTTP sin estado no puedes dejar una transacción `SELECT ... FOR UPDATE` abierta en el servidor mientras el usuario piensa 3 minutos frente al navegador. Enviar `version` en el JSON traslada la detección de conflicto al instante exacto del `PATCH` con coste cero de bloqueo.
- **Límites explícitos de los fakes:** `fakeDB` y `fakeSQLMigrationTarget` verifican contratos HTTP, concurrencia en memoria y flujo de versiones de migración, pero no validan el dialecto SQL de PostgreSQL ni restricciones `CHECK`/`FOREIGN KEY` reales.

## 5. Incorrecto vs Correcto (*Bad vs Good*)

```go
// INCORRECTO 1: usar `string` normal en un payload PATCH (`if input.Body != "" { note.Body = input.Body }`):
// impide al usuario vaciar intencionalmente el cuerpo de una nota (`{"body": ""}`).

// INCORRECTO 2: hacer `SELECT` y luego `UPDATE notes WHERE id = $1` sin `AND version = $2` (Lost Update garantizado!).

// CORRECTO: punteros `*string` en `NotePatchInput` + verificación atómica de `ExpectedVersion` -> HTTP 409 Conflict.
```

### Errores frecuentes
- Concatenar `sort` u `order` directamente en SQL sin validarlos contra una lista blanca estricta (`title`, `created_at`, `asc`, `desc`).
- Modificar un archivo `.up.sql` ya aplicado en producción en lugar de añadir una nueva migración numerada (`0003_...`).

## 6. Ejecución, rutas y pruebas

Desde la raíz del repositorio:

```powershell
Copy-Item .env.example .env
go test -v -cover ./11-web-development/notes-api
go run ./11-web-development/notes-api
```

El servidor escucha en `HTTP_ADDR` (por defecto `:8080`):

| Método | Ruta | Acción |
|---|---|---|
| `GET` | `/notes` | Lista notas (`q`, `sort`, `order`, `limit`, `offset`) + cabecera `X-Total-Count` |
| `POST` | `/notes` | Crea nota (`Version = 1`) |
| `GET` | `/notes/{id}` | Obtiene una nota |
| `PUT` | `/notes/{id}` | Reemplaza título y cuerpo |
| `PATCH` | `/notes/{id}` | Actualización parcial (`title`, `body`, `expected_version` -> `409` si es obsoleta) |
| `DELETE` | `/notes/{id}` | Elimina nota (`204 No Content`) |

## 7. Relacionado y referencias bibliográficas

- **Relacionado con:** [Plantillas HTML, Formularios y CSRF](../html-templates-forms-csrf/README.md), [Aislamiento MVCC](../../08-data-systems/mvcc-isolation-anomalies/README.md) y [Movies REST API](../../projects/movies-api/README.md).
- **Libros de referencia ([catálogo](../../references/books.md)):**
  - **Libro 09 — *Let's Go Further***: Cap. 2 (*Strict JSON decoding*), Cap. 4 (*SQL Migrations*), Cap. 5 (*Partial updates with pointers & Optimistic concurrency control*), Cap. 6 (*Filtering, Sorting, Pagination & totals*) y Cap. 9 (*Graceful Shutdown*).
