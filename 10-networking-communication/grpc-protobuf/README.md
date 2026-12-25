# gRPC y Protocol Buffers sobre `bufconn` (`grpc-protobuf`)

> 🌐 **Idioma / Language:** **Español** | [English](README.en.md)

## 1. Definición y por qué existe

- **Protocol Buffers (Protobuf):** formato binario de serialización neutral al lenguaje donde cada mensaje se define en un contrato `.proto` ([hello.proto](hello.proto)) y cada campo se identifica en el cable por su **etiqueta numérica (*field tag*)**, no por su nombre textual.
- **gRPC:** framework RPC de alto rendimiento sobre HTTP/2 que utiliza Protobuf como lenguaje de definición de interfaz (IDL) y serialización por defecto, ofreciendo stubs cliente/servidor fuertemente tipados, propagación automática de deadlines/cancelación (`context.Context`), metadatos tipados, interceptores y códigos de estado canónicos.

## 2. Modelo mental y cómo funciona

En [hello.proto](hello.proto), [hellov1/hello.pb.go](hellov1/hello.pb.go), [hellov1/hello_grpc.pb.go](hellov1/hello_grpc.pb.go) y [main.go](main.go):
1. **Contrato versionado y stubs Go incluidos en el repositorio:**
   - `hello.proto` declara `package hello.v1`, `HelloRequest`, `HelloResponse` y `service Greeter`.
   - El paquete Go generado `hellov1` está **versionado directamente en el repositorio** para que cualquier checkout limpio ejecute `go build ./...` y `go test ./...` **sin exigir tener instalados binarios externos como `protoc`**.
2. **Transporte local determinista en memoria (`bufconn`):**
   - `startInMemoryGreeter()` utiliza `google.golang.org/grpc/test/bufconn.Listen(1<<20)` junto a `grpc.WithContextDialer`.
   - Esto ejecuta **toda la pila real de gRPC + HTTP/2 framing + serialización Protobuf + interceptores** sobre buffers en memoria, sin abrir ningún puerto TCP del sistema operativo ni depender de red local.
3. **Interceptor unario y códigos canónicos (`greeterService` / `requestIDInterceptor`):**
   - El interceptor lee `x-request-id` desde `metadata.FromIncomingContext(ctx)` (o asigna uno por defecto) y lo devuelve en las cabeceras de respuesta HTTP/2.
   - Si `Name` viene vacío, el servidor responde `status.Error(codes.InvalidArgument, "name is required")` en lugar de un `errors.New` genérico (que gRPC traduciría a `codes.Unknown`).

## 3. Registro de dependencias oficiales de Google

Esta es la **única unidad del repositorio** que utiliza módulos externos a la biblioteca estándar, todos pertenecientes al ecosistema oficial de Google / Go Team y fijados en [go.mod](../../go.mod) y [go.sum](../../go.sum):

| Módulo | Versión fijada | Proveedor verificado | URL oficial | Motivo de uso | Alternativa en biblioteca estándar |
|---|---|---|---|---|---|
| `google.golang.org/protobuf` | `v1.36.12` | Google LLC | https://pkg.go.dev/google.golang.org/protobuf | Serialización binaria wire-format de Protocol Buffers (`proto.Marshal`/`Unmarshal`) y runtime `protoimpl` de los tipos del contrato `.proto` | `encoding/json` (textual, mayor tamaño) o `encoding/gob` (exclusivo Go, sin contrato `.proto`) |
| `google.golang.org/grpc` | `v1.86.0` | Google LLC / gRPC Authors | https://pkg.go.dev/google.golang.org/grpc | Cliente/servidor gRPC sobre HTTP/2, interceptores, códigos `status`/`codes`, `metadata` y transporte en memoria `test/bufconn` | `net/http` + JSON ([http-json](../http-json/README.md)) o `net/rpc` (congelado en stdlib y sin HTTP/2 ni Protobuf) |
| `google.golang.org/genproto/googleapis/rpc` *(indirecta)* | `v0.0.0-20260921155816-b14227669459` | Google LLC | https://pkg.go.dev/google.golang.org/genproto/googleapis/rpc | Tipos Protobuf estándar de estado de error RPC (`google.rpc.Status`) requeridos internamente por `google.golang.org/grpc/status` | N/A (dependencia interna de `grpc/status`) |
| `golang.org/x/net` *(indirecta)* | `v0.65.0` | The Go Authors (Google) | https://pkg.go.dev/golang.org/x/net | Implementación oficial de framing `http2` y `trace` utilizada por el transporte de `google.golang.org/grpc` | `net/http` (no expone framing gRPC trailers-only sin `x/net/http2`) |
| `golang.org/x/sys` *(indirecta)* | `v0.51.0` | The Go Authors (Google) | https://pkg.go.dev/golang.org/x/sys | Primitivas de bajo nivel de sistema operativo requeridas por `golang.org/x/net` | `syscall` |
| `golang.org/x/text` *(indirecta)* | `v0.45.0` | The Go Authors (Google) | https://pkg.go.dev/golang.org/x/text | Tablas Unicode/IDNA requeridas por `golang.org/x/net/http2` | `unicode/utf8` |

## 4. Casos de uso

- **Contratos binarios políglotas de alto caudal (`.proto` + etiquetas numéricas):** comunicación interna entre servicios de pagos, inventario o ingesta de telemetría escritos en Go, Java o Rust que requieren payloads compactos y evolución segura de esquemas sin romper clientes desplegados.
- **Trazabilidad transversal y errores semánticos (`UnaryServerInterceptor` + `codes`):** propagación uniforme de `x-request-id`, credenciales y *deadlines* de `context.Context` en cabeceras HTTP/2, devolviendo códigos canónicos (`InvalidArgument` vs `Unavailable`) para que proxies y clientes distingan errores de validación `4xx` de fallos reintentables.
- **Pruebas de integración gRPC herméticas en CI (`bufconn` + stubs versionados):** verificación de la pila real HTTP/2 + serialización Protobuf + interceptores completamente en memoria sin colisiones de puertos TCP (`:50051`) ni dependencia del binario externo `protoc` durante `go test`.

## 5. Pensamiento arquitectónico y trade-offs

- **Protobuf/gRPC vs HTTP/JSON:** Protobuf reduce drásticamente bytes en red y asignaciones de parseo, e impone contratos formales con compatibilidad controlada por números de campo; a cambio, requiere gestión del esquema `.proto` y no es legible en texto plano sin herramientas.
- **Reglas inquebrantables de evolución `.proto`:**
  1. **Jamás cambies ni reutilices el número de campo** de un atributo existente (`string name = 1;`).
  2. Si retiras un campo, bloquéalo con `reserved <tag>; reserved "<name>";`.
  3. Embebe siempre `UnimplementedGreeterServer` en el servidor para que añadir un nuevo método RPC al `.proto` no rompa la compilación de servidores existentes (*forward compatibility*).

## 6. Incorrecto vs Correcto (*Bad vs Good*)

```go
// INCORRECTO 1: devolver fmt.Errorf("name required") crudo desde un método gRPC
// (el cliente recibe codes.Unknown y no sabe si fue culpa suya 4xx o caída del servidor 5xx)
// o llamar sin deadline en el context.Context.

// INCORRECTO 2: editar a mano archivos .pb.go para agregar lógica de negocio.

// CORRECTO: devolver status.Error(codes.InvalidArgument, ...) y fijar siempre context.WithTimeout en el cliente.
```

### Errores frecuentes
- Abrir puertos TCP fijos (`:50051`) en tests unitarios en lugar de usar `bufconn.Listen`, provocando fallos intermitentes en CI.
- Crear una nueva `grpc.ClientConn` en cada llamada RPC en lugar de reutilizar una única conexión multiplexada HTTP/2 concurrente.

## 7. Cuándo usarlo / Cuándo evitarlo

- **Usarlo:** en comunicación interna de microservicios, contratos fuertemente tipados y flujos streaming de alta frecuencia.
- **Evitarlo:** para endpoints públicos sencillos consumidos directamente desde navegadores sin proxy gRPC-Web, donde [HTTP y JSON](../http-json/README.md) es más simple.

## 8. Ejecución y pruebas (sin requerir `protoc`)

Desde la raíz del repositorio:

```powershell
go run ./10-networking-communication/grpc-protobuf
go test -v -cover ./10-networking-communication/grpc-protobuf/...
```

Salida esperada de `go run`:

```text
grpc response: Hello, Ada
```

*(Si modificas `hello.proto` y deseas regenerar con el compilador externo oficial: `protoc --go_out=hellov1 --go_opt=paths=source_relative --go-grpc_out=hellov1 --go-grpc_opt=paths=source_relative hello.proto`).*

## 9. Relacionado y referencias bibliográficas

- **Comparar con:** [HTTP y JSON](../http-json/README.md), [Evolución de esquemas](../../07-data-models-storage/schema-evolution/README.md) y [TLS y mTLS](../tls/README.md).
- **Libros de referencia ([catálogo](../../references/books.md)):**
  - **Libro 03 — *Distributed Services with Go***: Cap. 02 (*Data Serialization & Protocol Buffers*) y Cap. 04 (*gRPC service definitions, servers, clients & status codes*).
  - **Libro 05 — *Designing Data-Intensive Applications***: Cap. 05 (*Protocol Buffers & RPC evolution*).
  - **Libro 07 — *Cloud Native Go***: Cap. 8 (*Loose Coupling & gRPC*).
