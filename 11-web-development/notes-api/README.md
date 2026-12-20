# API REST de notas

API CRUD en Go que usa `fakeDB` en memoria. La demo completa funciona sin PostgreSQL, Docker ni dependencias externas. Los datos se pierden al detener el proceso.

## Inicio

Desde la raíz del repositorio:

```powershell
Copy-Item .env.example .env
go run ./11-web-development/notes-api
```

El servidor escucha en `HTTP_ADDR` (por defecto `:8080`).

## Rutas

| Método | Ruta | Acción |
| --- | --- | --- |
| `GET` | `/notes` | Lista notas; acepta `q`, `sort`, `order`, `limit` y `offset` |
| `POST` | `/notes` | Crea una nota con `title` y `body` |
| `GET` | `/notes/{id}` | Lee una nota |
| `PUT` | `/notes/{id}` | Reemplaza el título y el cuerpo |
| `DELETE` | `/notes/{id}` | Elimina una nota |

`sort` admite `title` o `created_at`; `order`, `asc` o `desc`; `limit` va de 1 a 100 y su valor predeterminado es 20. El título es obligatorio y admite hasta 200 caracteres; el cuerpo admite hasta 10 000. Las respuestas de error usan JSON.

Ejemplo en PowerShell:

```powershell
curl.exe -X POST http://localhost:8080/notes -H "Content-Type: application/json" -d '{"title":"Primera nota","body":"Contenido"}'
curl.exe "http://localhost:8080/notes?q=Primera&sort=title&order=asc&limit=10&offset=0"
```
