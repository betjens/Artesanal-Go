# HTTP y JSON (`http-json`)

> 🌐 **Idioma / Language:** **Español** | [English](README.en.md)

## 1. Definición y por qué existe

JSON sobre HTTP es el protocolo ubicuo de integración en la web y servicios REST: HTTP aporta semántica uniforme de transporte (métodos, rutas, cabeceras y códigos de estado) mientras que `encoding/json` serializa estructuras tipadas de Go de forma legible e interoperable con cualquier cliente.

## 2. Modelo mental y cómo funciona

En [main.go](main.go):
- **Contrato tipado con struct tags:** `HelloResponse` define `Message string` con `` `json:"message"` ``, desacoplando la convención `PascalCase` exportada de Go del formato ` lowercase` del payload JSON.
- **Validación en frontera de red:** el handler verifica método (`GET`) y presencia de `name` en la query string antes de ejecutar lógica o serializar, devolviendo códigos explícitos (`405 Method Not Allowed`, `400 Bad Request`).
- **Cabeceras antes del cuerpo:** establece `w.Header().Set("Content-Type", "application/json")` **antes** de que `json.NewEncoder(w).Encode(...)` dispare implícitamente `200 OK`.
- **Servidor con tiempos límite:** `main()` configura `ReadHeaderTimeout`, `ReadTimeout`, `WriteTimeout` e `IdleTimeout` para proteger recursos ante conexiones colgadas.

## 3. Casos de uso

- **Contratos JSON tipados en APIs públicas, webhooks y BFFs (`struct tags` + `Content-Type`):** endpoints consumidos por aplicaciones web/móviles o socios externos que requieren payloads JSON predecibles y cabeceras `application/json` fijadas estrictamente antes de escribir el cuerpo.
- **Validación defensiva en frontera HTTP (`405` / `400`):** rechazo temprano de verbos HTTP no soportados y parámetros obligatorios ausentes en el borde de red antes de tocar bases de datos o lógica de dominio.
- **Protección contra agotamiento de conexiones (`http.Server` y `http.Client` con timeouts):** servicios expuestos a internet o llamadas salientes a terceros donde `ReadHeaderTimeout`, `ReadTimeout`, `WriteTimeout`, `IdleTimeout` y `defer resp.Body.Close()` evitan ataques *Slowloris*, goroutines bloqueadas y fuga de descriptores TCP *keep-alive*.

## 4. Pensamiento arquitectónico y trade-offs

- **Ventajas:** cero herramientas de compilación de esquemas, depuración inmediata con `curl` o navegador y soporte universal.
- **Trade-offs frente a Protobuf/gRPC:** mayor tamaño en bytes, parseo textual más costoso en CPU y ausencia de validación automática de esquema si no se codifica explícitamente en el servidor (ver decodificación estricta en [notes-api](../../11-web-development/notes-api/README.md)).

## 5. Incorrecto vs Correcto (*Bad vs Good*)

```go
// INCORRECTO 1 (Servidor): campos no exportados en el struct o fijar Header después de WriteHeader/Encode.
type badResp struct {
    message string `json:"message"` // encoding/json ignora campos en minúscula: produce `{}` vacío.
}

// INCORRECTO 2 (Cliente HTTP): no cerrar resp.Body o usar http.DefaultClient sin Timeout.
resp, err := http.Get(url) // Sin timeout: puede bloquear la goroutine indefinidamente.
// Si err == nil y falta `defer resp.Body.Close()`, fuga descriptores TCP e impide reutilizar keep-alive.

// CORRECTO: campos exportados, Content-Type previo a Encode y cliente con Timeout + defer Body.Close().
```

### Errores frecuentes
- Devolver `200 OK` con `{"error":"..."}` en lugar de usar un código de estado HTTP `4xx` o `5xx` coherente.
- Olvidar `defer resp.Body.Close()` en clientes HTTP (cubierto en [main_test.go](main_test.go)).

## 6. Cuándo usarlo / Cuándo evitarlo

- **Usarlo:** como opción por defecto en APIs web, BFFs (*Backend For Frontend*) e integraciones externas.
- **Evitarlo:** en enlaces internos de ultra-alta frecuencia donde la serialización textual JSON sea un cuello de botella medido.

## 7. Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
go test -v -cover ./10-networking-communication/http-json
go run ./10-networking-communication/http-json
```

Con el servidor activo (por defecto en `:8089`, configurable mediante `HTTP_JSON_ADDR`), consulta `http://localhost:8089/hello?name=Ada`; la respuesta esperada es:

```json
{"message":"Hello, Ada"}
```

## 8. Relacionado y referencias bibliográficas

- **Prerrequisito:** [Pruebas HTTP en memoria](../../05-testing-quality/http-testing/README.md).
- **Siguiente paso:** [TLS y mTLS](../tls/README.md), [gRPC y Protocol Buffers](../grpc-protobuf/README.md) y [API REST de notas](../../11-web-development/notes-api/README.md).
- **Libros de referencia ([catálogo](../../references/books.md)):**
  - **Libro 01 — *Learning Go***: Cap. 13 (`encoding/json`, struct tags, `net/http`).
  - **Libro 03 — *Distributed Services with Go***: Cap. 01 y Cap. 04 (*JSON over HTTP services*).
  - **Libro 06 — *100 Go Mistakes***: Cap. 09 (*JSON serialization pitfalls, HTTP response/server/client configuration*).
  - **Libro 09 — *Let's Go Further***: Cap. 1 y Cap. 2 (*JSON encoding & formatting*).
