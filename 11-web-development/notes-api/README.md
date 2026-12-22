# API REST de notas con FakeDB (`notes-api`)

## 1. Definición y por qué existe

Construir una API REST mantenible requiere separar las responsabilidades del transporte HTTP (rutas, decodificación estricta de JSON, validación de entrada, códigos de estado y cierre ordenado) de la persistencia de datos. Esta unidad implementa un servicio CRUD completo con filtrado, ordenación y paginación sobre la interfaz `noteStore`, respaldada localmente por `fakeDB` en memoria para ejecutarse y probarse sin PostgreSQL ni Docker.

## 2. Modelo mental y cómo funciona

- **Frontera de almacenamiento ([api.go](api.go)):** `api` depende únicamente de la interfaz `noteStore` (`List`, `Get`, `Create`, `Update`, `Delete`), cuyos métodos reciben `context.Context` como primer parámetro.
- **Decodificación JSON endurecida (`decodeNoteInput`):**
  1. Acota el cuerpo a 1 MiB con `http.MaxBytesReader` (protección contra agotamiento de memoria).
  2. Activa `decoder.DisallowUnknownFields()` para detectar errores tipográficos del cliente en lugar de ignorarlos en silencio.
  3. Ejecuta un segundo `Decode` esperando `io.EOF` para rechazar payloads con múltiples objetos JSON concatenados.
- **Validación por runas UTF-8 y listas blancas de consulta:** valida longitud en caracteres reales (`utf8.RuneCountInString`) y restringe `sort` (`title`, `created_at`) y `order` (`asc`, `desc`) mediante listas blancas estrictas (práctica esencial para evitar inyección SQL cuando se conecta un adaptador relacional real, ya que `ORDER BY` no admite placeholders posicionales).
- **Fake controlado ([fake_db.go](fake_db.go)):** `fakeDB` protege el estado con `sync.RWMutex`, aplica desempate determinista por `ID`, respeta cancelación de `ctx.Err()` y permite simular fallos de almacenamiento (`setFailure`) en [api_test.go](api_test.go).
- **Graceful shutdown ([main.go](main.go)):** intercepta `SIGINT`/`SIGTERM` con `signal.NotifyContext` y drena solicitudes activas durante un máximo de 5 segundos con `server.Shutdown`.

## 3. Casos de uso

- Arquitectura base para APIs REST empresariales en Go estándar (`net/http` Go 1.22+).
- Desarrollo local y suites de pruebas de integración ultrarrápidas desacopladas del motor de base de datos.

## 4. Pensamiento arquitectónico, fake vs BD real y trade-offs

- **Traducción de errores sin fugas:** `writeStoreError` mapea `errNotFound` a `404 Not Found` y cualquier otro error del repositorio a un mensaje genérico `500 Internal Server Error`, garantizando que errores internos de infraestructura nunca filtren rutas, SQL o detalles sensibles al cliente.
- **Alcance de `fakeDB`:** reproduce el contrato observable de negocio (CRUD, filtros, ordenación, paginación, cancelación y errores), pero **no** persiste a disco ni verifica sintaxis SQL, constraints relacionales o contención de pool de conexiones PostgreSQL.

## 5. Incorrecto vs Correcto (*Bad vs Good*)

```go
// INCORRECTO: leer r.Body sin límite, aceptar campos basura y devolver err.Error() crudo en 500.
func createBad(w http.ResponseWriter, r *http.Request) {
    var in NoteInput
    _ = json.NewDecoder(r.Body).Decode(&in) // Vulnerable a payloads de varios GB y errores ignorados.
    note, err := store.Create(r.Context(), in)
    if err != nil {
        http.Error(w, err.Error(), 500) // Filtra errores internos de BD al exterior.
        return
    }
    _ = json.NewEncoder(w).Encode(note)
}

// CORRECTO: MaxBytesReader + DisallowUnknownFields + validación + traducción segura en writeStoreError.
```

### Errores frecuentes
- Validar longitud de texto con `len(s)` (cuenta bytes UTF-8) cuando la regla de negocio especifica caracteres/runas.
- Concatenar parámetros `sort` u `order` sin lista blanca al migrar a un repositorio SQL.
- Cerrar el proceso abruptamente sin `server.Shutdown`, cortando escrituras HTTP en vuelo.

## 6. Cuándo usarlo / Cuándo evitarlo

- **Usarlo:** como plantilla estándar para recursos CRUD HTTP en Go sin routers ni frameworks externos.
- **Evitar:** exponer directamente entidades internas de base de datos como payload de entrada sin separar `Note` (lectura) de `NoteInput` (mutación permitida).

## 7. Ejecución, rutas y pruebas

Desde la raíz del repositorio:

```powershell
Copy-Item .env.example .env
go test -v -cover ./11-web-development/notes-api
go run ./11-web-development/notes-api
```

El servidor escucha en `HTTP_ADDR` (por defecto `:8080`).

| Método | Ruta | Acción |
|---|---|---|
| `GET` | `/notes` | Lista notas con `q`, `sort` (`title`\|`created_at`), `order` (`asc`\|`desc`), `limit` (`1..100`) y `offset` |
| `POST` | `/notes` | Crea una nota (`title` <= 200 runas obligatorio, `body` <= 10 000 runas) |
| `GET` | `/notes/{id}` | Obtiene una nota por ID entero positivo |
| `PUT` | `/notes/{id}` | Reemplaza título y cuerpo de una nota |
| `DELETE` | `/notes/{id}` | Elimina una nota (`204 No Content`) |

Prueba manual en PowerShell:

```powershell
curl.exe -X POST http://localhost:8080/notes -H "Content-Type: application/json" -d '{"title":"Primera nota","body":"Contenido"}'
curl.exe "http://localhost:8080/notes?q=Primera&sort=title&order=asc&limit=10&offset=0"
```

## 8. Relacionado y referencias bibliográficas

- **Relacionado con:** [Interfaces](../../01-go-language/interfaces/README.md), [Sesiones con cookie HTTP](../session-cookie/README.md) y [Movies REST API](../../projects/movies-api/README.md).
- **Libros de referencia ([catálogo](../../references/books.md)):**
  - **Libro 09 — *Let's Go Further***: Cap. 1 (*REST API Fundamentals*), Cap. 2 (*JSON decoding & input restrictions*), Cap. 5 (*CRUD*), Cap. 6 (*Filtering, Sorting & Pagination*) y Cap. 9 (*Graceful Shutdown*).
  - **Libro 08 — *Let's Go***: Cap. 2 (*Dependency injection*), Cap. 5 (*Middleware*) y Cap. 13 (*Mocking/faking dependencies*).
  - **Libro 06 — *100 Go Mistakes***: Cap. 04 (*Runes and UTF-8*) y Cap. 09 (*HTTP server configuration*).
