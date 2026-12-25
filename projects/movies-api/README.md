# Movies REST API

> 🌐 **Idioma / Language:** **Español** | [English](README.en.md)

## Alcance

API REST CRUD para películas con filtros, paginación con conteo total, actualización parcial (`PATCH`) y **Optimistic Concurrency Control (OCC)** mediante versión entera por registro. Usa únicamente la biblioteca estándar de Go y un almacén concurrente en memoria.

## Arquitectura

El handler HTTP en [api.go](api.go) valida rutas, JSON estricto (`DisallowUnknownFields` y objeto único) y parámetros de consulta. `memoryStore` en [store.go](store.go) protege la colección y la secuencia de IDs con `sync.RWMutex`. El handler depende de la interfaz `movieStore` para probar toda la API sin levantar red ni infraestructura externa.

## Decisiones

- **Versionado y Optimistic Concurrency Control:** cada película nace con `version: 1` y la incrementa en cada `PUT` o `PATCH` exitoso. En `PATCH /movies/{id}`, el cliente puede enviar `"expected_version"`; si no coincide con la versión actual almacenada, el store aborta atómicamente bajo el mutex devolviendo `409 Conflict` para evitar actualizaciones perdidas (*lost updates*).
- **Actualización parcial con punteros:** `MoviePatchInput` usa punteros (`*string`, `*int`, `*float64`) para distinguir campos omitidos de valores cero y valida la entidad resultante antes de persistir el cambio.
- **Metadatos de paginación en cabeceras:** `GET /movies` calcula primero el total de coincidencias del filtro (`q`, `year`) y lo expone en la cabecera `X-Total-Count` antes de recortar la página con `offset` y `limit`.

## Casos de uso

- **Paneles administrativos y catálogos colaborativos (OCC `409 Conflict`):** evitar que dos operadores sobrescriban silenciosamente los cambios del otro al editar la misma ficha simultáneamente (`expected_version`).
- **Formularios móviles y clientes web con ancho de banda reducido (`PATCH` con punteros):** actualizar únicamente el campo modificado (p. ej. `rating`) distinguiendo entre "campo no enviado" (`nil`) y "valor cero explícito" (`0.0`).
- **Listados paginados con tablas UI (`X-Total-Count`):** alimentar grillas con búsqueda (`q`, `year`), ordenación segura por lista blanca y cálculo exacto del número total de páginas.

## Ejecución

Desde la raíz del repositorio:

```powershell
go run ./projects/movies-api
```

Escucha en `:8086` (configurable con `MOVIES_ADDR`) con `ReadHeaderTimeout: 5s`. La colección inicia vacía y los datos se pierden al detener el proceso.

| Método | Ruta | Acción |
| --- | --- | --- |
| `GET` | `/movies` | Lista con `q`, `year`, `sort`, `order`, `limit` y `offset` opcionales; incluye cabecera `X-Total-Count` |
| `POST` | `/movies` | Crea una película (`version = 1`) |
| `GET` | `/movies/{id}` | Lee una película |
| `PUT` | `/movies/{id}` | Reemplaza una película completa e incrementa `version` |
| `PATCH` | `/movies/{id}` | Actualiza campos parciales con OCC opcional (`expected_version`) e incrementa `version` |
| `DELETE` | `/movies/{id}` | Elimina una película |
| `GET` | `/healthz` | Comprueba disponibilidad |

`sort` admite `title` o `year`; `order`, `asc` o `desc`; `limit` va de 1 a 100 y su valor predeterminado es 20. El año permitido va de 1888 a 2100 y la puntuación de 0 a 10.

```powershell
curl.exe -X POST http://localhost:8086/movies -H "Content-Type: application/json" -d '{"title":"Arrival","director":"Denis Villeneuve","year":2016,"rating":8.0}'
curl.exe -X PATCH http://localhost:8086/movies/1 -H "Content-Type: application/json" -d '{"rating":8.6,"expected_version":1}'
curl.exe -i "http://localhost:8086/movies?q=arrival&sort=year&order=desc&limit=10&offset=0"
```

## Pruebas

```powershell
go test -v -cover ./projects/movies-api
```

Las pruebas cubren CRUD completo, actualización parcial con `PATCH`, rechazo `409 Conflict` ante versión desactualizada, validación, filtros, orden, paginación con `X-Total-Count` y ausencia de IDs.

## Límites

No persiste datos en disco, no incluye autenticación ni índices de búsqueda de texto completo (*full-text search*). El control de concurrencia optimista opera dentro de un único proceso en memoria; no sustituye transacciones SQL distribuidas.

## Conceptos relacionados y bibliografía

- [API HTTP y JSON](../../10-networking-communication/http-json/README.md)
- [Pruebas HTTP](../../05-testing-quality/http-testing/README.md)
- [API REST de notas](../../11-web-development/notes-api/README.md)
- [MVCC, aislamiento y anomalías](../../08-data-systems/mvcc-isolation-anomalies/README.md)
- **Libros de referencia ([catálogo](../../references/books.md)):** Libro 09 (*Let's Go Further*, Cap. 1, 2, 5, 6, 8 y 9).
