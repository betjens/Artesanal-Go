# Pruebas HTTP en memoria (`http-testing`)

> 🌐 **Idioma / Language:** **Español** | [English](README.en.md)

## 1. Definición y por qué existe

Abrir puertos TCP reales en pruebas unitarias introduce lentitud, conflictos de puertos ocupados y fragilidad de red. El paquete estándar `net/http/httptest` permite construir solicitudes (`httptest.NewRequest`) y capturar respuestas (`httptest.NewRecorder`) invocando directamente `ServeHTTP` en memoria, verificando el contrato HTTP completo en microsegundos.

## 2. Modelo mental y cómo funciona

- **Desacoplamiento regla vs transporte:** en [main.go](main.go), `greet(name string) string` expresa la regla pura; `newHandler() http.Handler` ensambla el `http.ServeMux`, valida método (`GET`) y query parameter (`name`), y traduce errores a códigos `405` o `400`.
- **Inyección sin red:** [main_test.go](main_test.go) ejecuta `newHandler().ServeHTTP(recorder, request)` comprobando tanto la integración del enrutador como los códigos HTTP y el cuerpo devuelto.
- **Servidor endurecido en producción:** `main()` envuelve el handler en un `&http.Server` con `ReadHeaderTimeout`, `ReadTimeout`, `WriteTimeout` e `IdleTimeout` explícitos.

## 3. Casos de uso

- **Verificación de contratos REST en memoria (`httptest.NewRequest` + `NewRecorder`):** validación en microsegundos de rutas, restricción de verbos HTTP (`405 Method Not Allowed`), parámetros obligatorios (`400 Bad Request`) y cabeceras `Content-Type` sin colisiones de puertos en CI paralelo.
- **Constructores aislados de enrutador (`newHandler()`):** instanciación de un `http.ServeMux` limpio por cada test con repositorios *fake* inyectados, evitando la contaminación global de `http.DefaultServeMux`.
- **Pruebas de cadenas de middlewares:** comprobación de autenticación Bearer, inyección de `X-Request-ID`, recuperación de `panic` y trazabilidad de códigos HTTP antes de exponer el servicio a la red.
- **Endurecimiento del servidor HTTP de producción (`&http.Server`):** configuración explícita de `ReadHeaderTimeout`, `ReadTimeout`, `WriteTimeout` e `IdleTimeout` para proteger el binario desplegado contra ataques de agotamiento de conexiones lentas (*Slowloris*).

## 4. Pensamiento arquitectónico y trade-offs

- **`httptest.NewRecorder` vs `httptest.NewServer`:** `NewRecorder` ejecuta en memoria sin sockets TCP (ideal para el 95 % de tests de handlers y middlewares). `NewServer` abre un listener loopback local real y se reserva para probar clientes HTTP completos o negociación TLS/mTLS (como en [10-networking-communication/tls](../../10-networking-communication/tls/README.md)).
- Construir siempre una función constructora `newHandler(...) http.Handler` en lugar de registrar rutas en `http.DefaultServeMux` global evita contaminación de estado entre tests paralelos.

## 5. Incorrecto vs Correcto (*Bad vs Good*)

```go
// INCORRECTO: registrar en DefaultServeMux global y usar ListenAndServe sin timeouts.
func mainBad() {
    http.HandleFunc("/hello", helloHandler) // Estado global compartido entre tests.
    log.Fatal(http.ListenAndServe(":8090", nil)) // Sin timeouts: vulnerable a clientes lentos (Slowloris).
}

// CORRECTO: mux aislado devuelto por newHandler() y http.Server con timeouts explícitos.
server := &http.Server{
    Addr:              ":8090",
    Handler:           newHandler(),
    ReadHeaderTimeout: 5 * time.Second,
    IdleTimeout:       60 * time.Second,
}
```

### Errores frecuentes
- Probar únicamente la función `greet("Ada")` y asumir que el enrutamiento, método HTTP y códigos de error funcionan.
- Olvidar `return` inmediatamente después de `http.Error(w, ...)`, haciendo que el handler continúe escribiendo una respuesta exitosa debajo del mensaje de error.

## 6. Cuándo usarlo / Cuándo evitarlo

- **Usarlo:** en todo handler y middleware HTTP del repositorio.
- **Evitarlo:** no sustituye pruebas de contrato TLS o timeouts reales de socket cuando el objeto bajo prueba es la pila de transporte TCP/TLS del cliente.

## 7. Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
go test -v -cover ./05-testing-quality/http-testing
go run ./05-testing-quality/http-testing
```

Con el servidor activo (por defecto en `:8090`, configurable con `HTTP_TEST_ADDR`), consulta `http://localhost:8090/hello?name=Ada`; la respuesta esperada es `Hello, Ada`.

## 8. Relacionado y referencias bibliográficas

- **Prerrequisito:** [Flujo de pruebas y calidad](../quality-workflow/README.md).
- **Siguiente paso:** [HTTP y JSON](../../10-networking-communication/http-json/README.md) y [API REST de notas](../../11-web-development/notes-api/README.md).
- **Libros de referencia ([catálogo](../../references/books.md)):**
  - **Libro 01 — *Learning Go***: Cap. 13 (`net/http`) y Cap. 15 (*HTTP testing with `httptest`*).
  - **Libro 06 — *100 Go Mistakes***: Cap. 09 (*HTTP server configuration / default mux*) y Cap. 10 (`httptest`).
  - **Libro 08 — *Let's Go***: Cap. 1 y Cap. 13 (*Testing HTTP handlers and middleware*).
