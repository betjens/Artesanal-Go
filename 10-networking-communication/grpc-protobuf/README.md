# gRPC y Protocol Buffers (`grpc-protobuf`)

> **Estado actual de la unidad:** Actualmente incluye el contrato IDL compartido [hello.proto](hello.proto) y las reglas de diseño y evolución binaria. La generación versionada de código Go y su prueba local en memoria sin red mediante los módulos oficiales de Google (`google.golang.org/protobuf` y `google.golang.org/grpc` con `bufconn`, **Opción A aprobada bajo la regla `0.3` de [AUDIT.md](../../AUDIT.md)**) está programada para el **Hito 6**.

## 1. Definición y por qué existe

- **Protocol Buffers (Protobuf):** formato binario de serialización neutral al lenguaje donde cada mensaje se define en un esquema `.proto` y cada campo se identifica en el cable por una **etiqueta numérica (*field tag*)**, no por su nombre textual.
- **gRPC:** framework RPC sobre HTTP/2 que utiliza Protobuf como lenguaje de definición de interfaz (IDL) y serialización por defecto, permitiendo generar clientes y servidores fuertemente tipados, propagar deadlines/cancelación y multiplexar llamadas en una sola conexión TCP.

## 2. Modelo mental y cómo funciona

En [hello.proto](hello.proto):
- `syntax = "proto3";` y `package hello.v1;` versionan explícitamente el espacio de nombres del contrato.
- `option go_package` fija la ruta de importación del paquete Go generado.
- `HelloRequest` (`string name = 1;`) y `HelloResponse` (`string message = 1;`) asignan el número de campo `1` (etiquetas `1` a `15` ocupan solo 1 byte en codificación *varint*).
- `service Greeter` declara el método unario `rpc SayHello(HelloRequest) returns (HelloResponse);`.

## 3. Casos de uso

- Comunicación interna de baja latencia y alto volumen entre microservicios políglotas o Go-a-Go.
- Contratos estrictos donde la compatibilidad hacia atrás (*backward*) y hacia adelante (*forward*) es crítica durante despliegues graduales.

## 4. Pensamiento arquitectónico y trade-offs

- **Protobuf/gRPC vs HTTP/JSON:** Protobuf reduce drásticamente tamaño de payload y CPU de parseo y obliga a mantener un esquema formal, pero pierde inspección directa en texto plano (`curl` sencillo) y requiere disciplina de evolución de campos.
- **Reglas de evolución de esquemas (*DDIA Cap. 05* / *Distributed Services Cap. 02*):**
  1. **Nunca reutilices ni cambies el número de etiqueta** de un campo existente.
  2. Al eliminar un campo, **reserva** su número y nombre (`reserved 2; reserved "old_field";`) para impedir colisiones futuras con datos históricos.
  3. Añadir campos nuevos con números nuevos mantiene compatibilidad: los lectores antiguos simplemente ignoran etiquetas desconocidas.

## 5. Incorrecto vs Correcto (*Bad vs Good*)

```protobuf
// INCORRECTO: reutilizar la etiqueta 1 cambiando su tipo o significado rompe clientes desplegados.
message HelloRequestBad {
  int64 user_id = 1; // Antes `1` era `string name`: corrupción silenciosa al deserializar.
}

// CORRECTO: reservar etiquetas retiradas y asignar siempre números nuevos.
message HelloRequestGood {
  reserved 1;
  reserved "name";
  string display_name = 2;
}
```

### Errores frecuentes
- Editar manualmente archivos `.pb.go` generados en lugar de modificar el archivo `.proto` y regenerar.
- Asumir que una llamada RPC oculta la red: una invocación gRPC sigue expuesta a latencia, timeouts y fallos parciales igual que HTTP.

## 6. Cuándo usarlo / Cuándo evitarlo

- **Usarlo:** en APIs internas servicio-a-servicio, streaming bidireccional o almacenamiento binario compacto con evolución controlada.
- **Evitarlo:** en APIs públicas sencillas consumidas directamente por navegadores web sin proxy transcodificador, donde [HTTP y JSON](../http-json/README.md) es más directo.

## 7. Generación manual de referencia (herramientas externas)

Si dispones localmente de `protoc`, `protoc-gen-go` y `protoc-gen-go-grpc`:

```powershell
protoc --go_out=. --go_opt=paths=source_relative --go-grpc_out=. --go-grpc_opt=paths=source_relative hello.proto
```

*(En el Hito 6 los stubs Go quedarán versionados en el repositorio junto a su test en memoria con `bufconn`, de modo que `go test ./...` valide el flujo RPC sin exigir `protoc` instalado).*

## 8. Relacionado y referencias bibliográficas

- **Comparar con:** [HTTP y JSON](../http-json/README.md) y [TLS y mTLS](../tls/README.md).
- **Libros de referencia ([catálogo](../../references/books.md)):**
  - **Libro 03 — *Distributed Services with Go***: Cap. 02 (*Data Serialization & Protocol Buffers*) y Cap. 04 (*gRPC service definitions, servers & clients*).
  - **Libro 05 — *Designing Data-Intensive Applications***: Cap. 05 (*Data Encoding & Evolution*: Protocol Buffers, schema compatibility, RPC).
  - **Libro 07 — *Cloud Native Go***: Cap. 8 (*Remote Procedure Calls & gRPC*).
