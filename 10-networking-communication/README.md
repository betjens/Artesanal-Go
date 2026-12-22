# 10 — Redes y comunicación (`10-networking-communication`)

## Objetivo pedagógico

Implementar y asegurar canales de comunicación entre servicios: contratos JSON sobre HTTP con tiempos límite explícitos, definición de esquemas tipados con Protocol Buffers/gRPC y cifrado con autenticación mutua mediante TLS/mTLS.

## Conceptos y orden recomendado

| Orden | Concepto | Nivel | Estado |
|---|---|---|---|
| 1 | [HTTP y JSON](http-json/README.md) | Fundamentos | Implementado y probado |
| 2 | [TLS y mTLS](tls/README.md) | Profundización / Avanzado | Implementado y probado |
| 3 | [gRPC y Protocol Buffers](grpc-protobuf/README.md) | Profundización | Parcial (solo contrato `hello.proto`; ejecución Go con `bufconn` en Hito 6) |
| 4 | Autorización mTLS + ACL por identidad de certificado | Avanzado | Planificado (Hito 6) |

## Prerrequisitos

- [05 — Pruebas HTTP](../05-testing-quality/http-testing/README.md) y [03 — Tipos, funciones y errores](../03-types-functions-errors/README.md).

## Casos de uso

- APIs públicas o internas basadas en JSON/HTTP donde la simplicidad e interoperabilidad con navegadores y herramientas CLI son prioritarias.
- Comunicación interna servicio a servicio con contratos fuertemente tipados (Protobuf/gRPC) y autenticación criptográfica mutua (mTLS) en redes de confianza cero (*Zero Trust*).

## Pensamiento de arquitectura

La red nunca es fiable ni gratuita: todo servidor y cliente en Go debe definir **timeouts explícitos**, validar entradas en la frontera de transporte y autenticar los extremos sin desactivar jamás la validación de certificados (`InsecureSkipVerify: true`). Elegir entre HTTP/JSON y gRPC/Protobuf implica balancear legibilidad humana y ubicuidad frente a eficiencia binaria, evolución estricta por números de campo y streaming multiplexado sobre HTTP/2.

## Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
go test -cover ./10-networking-communication/...
go run ./10-networking-communication/http-json
```

*(El servidor `http-json` escucha por defecto en `:8089` o en `HTTP_JSON_ADDR`).*

## Dependencias externas y fakes

- **`http-json` y `tls`:** 100 % biblioteca estándar (`net/http`, `crypto/tls`, `crypto/x509`, `net/http/httptest`). La CA y los certificados X.509 de `tls` se generan de forma efímera en memoria durante la prueba, sin requerir `openssl` ni guardar claves privadas en el repositorio.
- **`grpc-protobuf`:** Actualmente contiene únicamente `hello.proto`. En el **Hito 6** se incorporarán los módulos oficiales de Google (`google.golang.org/protobuf` y `google.golang.org/grpc`) con código generado versionado y transporte en memoria `bufconn` para no exigir instalar `protoc` localmente.

## Secciones relacionadas y referencias

- Relacionado con: [11 — Desarrollo web](../11-web-development/README.md), [12 — Seguridad](../12-security/README.md) y [09 — Sistemas distribuidos](../09-distributed-systems/README.md).
- **Bibliografía:** [Libro 03 — *Distributed Services with Go*](../references/books.md) (Cap. 01, 02, 04 y 05); [Libro 05 — *Designing Data-Intensive Applications*](../references/books.md) (Cap. 05); [Libro 07 — *Cloud Native Go*](../references/books.md) (Cap. 5 y 8); [Libro 08 — *Let's Go*](../references/books.md) (Cap. 9); [Libro 09 — *Let's Go Further*](../references/books.md) (Cap. 1 y 2).
