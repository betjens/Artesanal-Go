# Movies REST API

## Alcance

API REST CRUD para películas con filtros y paginación. Usa únicamente la biblioteca estándar de Go y un almacén concurrente en memoria.

## Arquitectura

El handler HTTP valida rutas, JSON y parámetros. `memoryStore` protege el mapa y la secuencia de IDs con un mutex. El handler depende de una interfaz para poder probar la API sin levantar infraestructura.

## Ejecución

Desde la raíz del repositorio:

```powershell
go run ./projects/movies-api
```

Escucha en `:8086`. La colección inicia vacía y los datos se pierden al detener el proceso.

| Método | Ruta | Acción |
| --- | --- | --- |
| `GET` | `/movies` | Lista con `q`, `year`, `sort`, `order`, `limit` y `offset` opcionales |
| `POST` | `/movies` | Crea una película |
| `GET` | `/movies/{id}` | Lee una película |
| `PUT` | `/movies/{id}` | Reemplaza una película |
| `DELETE` | `/movies/{id}` | Elimina una película |
| `GET` | `/healthz` | Comprueba disponibilidad |

`sort` admite `title` o `year`; `order`, `asc` o `desc`; `limit` va de 1 a 100 y su valor predeterminado es 20. El año permitido va de 1888 a 2100 y la puntuación de 0 a 10.

```powershell
curl.exe -X POST http://localhost:8086/movies -H "Content-Type: application/json" -d '{"title":"Arrival","director":"Denis Villeneuve","year":2016,"rating":8.0}'
curl.exe "http://localhost:8086/movies?q=arrival&sort=year&order=desc&limit=10&offset=0"
```

## Pruebas

```powershell
go test ./projects/movies-api
```

Las pruebas cubren CRUD HTTP, validación, filtros, orden, paginación y ausencia de IDs.

## Límites

No persiste datos en disco, no incluye autenticación ni implementa recomendaciones. Está pensado para estudiar diseño HTTP y pruebas; no es una base de datos de producción.

## Conceptos relacionados y bibliografía

- [API HTTP y JSON](../../10-networking-communication/http-json/README.md)
- [Pruebas HTTP](../../05-testing-quality/http-testing/README.md)
- [API REST de notas](../../11-web-development/notes-api/README.md)
- **Libros de referencia ([catálogo](../../references/books.md)):** Libro 09 (*Let's Go Further*, Cap. 1, 2, 5 y 6).
