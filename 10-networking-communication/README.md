# 10 — Redes y comunicación (`10-networking-communication`)

> 🌐 **Idioma / Language:** **Español** | [English](README.en.md)

## Objetivo pedagógico

Implementar y asegurar canales de comunicación servicio-a-servicio en Go: APIs JSON sobre HTTP endurecidas con timeouts, contratos binarios tipados con **Protocol Buffers y gRPC ejecutados localmente en memoria sobre `bufconn`**, cifrado y autenticación mutua mediante **TLS/mTLS** con CA efímera y autorización granular por **Listas de Control de Acceso (ACL)** ancladas a la identidad X.509 del par.

## Conceptos y orden recomendado

| Orden | Concepto | Nivel | Estado |
|---|---|---|---|
| 1 | [HTTP y JSON (`http-json`)](http-json/README.md) | Fundamentos | Implementado y probado |
| 2 | [gRPC y Protocol Buffers sobre `bufconn` (`grpc-protobuf`)](grpc-protobuf/README.md) | Profundización | Implementado y probado |
| 3 | [TLS y autenticación mutua mTLS (`tls`)](tls/README.md) | Profundización | Implementado y probado |
| 4 | [Autorización ACL sobre identidad mTLS (`mtls-acl-authz`)](mtls-acl-authz/README.md) | Avanzado | Implementado y probado |

## Prerrequisitos

- [05 — Pruebas HTTP](../05-testing-quality/http-testing/README.md) y [07 — Evolución de esquemas](../07-data-models-storage/schema-evolution/README.md).

## Casos de uso

- **APIs REST JSON endurecidas (`http-json`):** endpoints públicos, webhooks y BFFs (*Backend For Frontend*) con validación estricta en frontera, contratos JSON legibles y `http.Server` protegido mediante timeouts contra agotamiento de sockets.
- **Contratos binarios RPC y pruebas en memoria (`grpc-protobuf`):** comunicación interna de microservicios de baja latencia sobre HTTP/2 con propagación de `x-request-id` mediante interceptores, códigos de estado canónicos (`InvalidArgument`, `Unimplemented`) y pruebas de integración deterministas sobre `bufconn` sin abrir puertos TCP.
- **Cifrado en tránsito y autenticación mutua (`tls`):** canales internos servicio-a-servicio autenticados en ambos extremos con certificados X.509 firmados por una CA privada corporativa o *service mesh* ( TLS 1.3 + SANs modernos).
- **Autorización *Zero Trust* por identidad de certificado (`mtls-acl-authz`):** control de acceso de mínimo privilegio en brokers, almacenes de secretos o APIs financieras donde mTLS prueba criptográficamente *quién* llama (`Subject.CommonName`/SAN) y una ACL decide *qué acción* (`produce` vs `consume`) tiene permitida.

## Pensamiento de arquitectura

La comunicación por red exige contratos explícitos en tres capas:
1. **Esquema y serialización:** JSON prioriza ubicuidad; Protobuf prioriza compacidad binaria y evolución segura por etiquetas numéricas.
2. **Transporte y tiempos límite:** todo cliente y servidor debe imponer `context.WithTimeout` o timeouts en `http.Server` para impedir agotamiento de goroutines y sockets.
3. **Identidad y mínimo privilegio:** nunca desactives la validación de certificados (`InsecureSkipVerify`) ni asumas que estar autenticado por la CA interna otorga autorización irrestricta sobre todas las rutas.

## Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
go test -v -cover ./10-networking-communication/...
go run ./10-networking-communication/grpc-protobuf
go run ./10-networking-communication/http-json
```

## Dependencias externas y fakes

- **`http-json`, `tls` y `mtls-acl-authz`:** 100 % biblioteca estándar (`net/http`, `crypto/tls`, `crypto/x509`, `net/http/httptest`), con generación de CA y certificados X.509 efímeros en memoria.
- **`grpc-protobuf`:** utiliza exclusivamente los módulos oficiales de Google `google.golang.org/protobuf` (`v1.36.12`) y `google.golang.org/grpc` (`v1.86.0`), siguiendo la política de la guía de priorizar la biblioteca estándar y limitar dependencias externas a casos estrictamente justificados. Los stubs Go (`hellov1`) están versionados en el repositorio y las pruebas corren en memoria sobre `google.golang.org/grpc/test/bufconn` sin requerir `protoc` ni abrir puertos TCP.

## Secciones relacionadas y referencias

- Relacionado con: [09 — Balanceo del lado cliente](../09-distributed-systems/client-load-balancer/README.md), [11 — Desarrollo web](../11-web-development/README.md) y [12 — Seguridad](../12-security/README.md).
- **Bibliografía:** [Libro 03 — *Distributed Services with Go*](../references/books.md) (Cap. 01, 02, 04 y 05); [Libro 05 — *Designing Data-Intensive Applications*](../references/books.md) (Cap. 05); [Libro 07 — *Cloud Native Go*](../references/books.md) (Cap. 5 y 8); [Libro 08 — *Let's Go*](../references/books.md) (Cap. 9); [Libro 09 — *Let's Go Further*](../references/books.md) (Cap. 1 y 2).
