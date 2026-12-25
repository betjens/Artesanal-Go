# Distributed Log

> 🌐 **Idioma / Language:** **Español** | [English](README.en.md)

## Alcance y Requisitos

Servicio de **Commit Log segmentado en disco** expuesto sobre **HTTPS con TLS mutuo (mTLS) y autorización ACL** basada en la identidad criptográfica X.509 (`Subject.CommonName`). Combina persistencia binaria *append-only* con índice de offsets de tamaño fijo (12 bytes) y separación criptográfica entre autenticación de transporte y autorización por operación.

- **Requisitos:** Go 1.27 (`module artesanal-go`). 100 % biblioteca estándar (`crypto/tls`, `crypto/x509`, `crypto/ecdsa`, `encoding/binary`, `os`, `net/http`), cero dependencias externas y cero claves privadas estáticas en el repositorio.

## Arquitectura

```text
Cliente X.509 (writer-client / reader-client)
   │  Handshake TLS 1.3 mutuo (ClientAuth: RequireAndVerifyClientCert)
   ▼
API HTTPS + Autorizador ACL (api.go)
   ├─► POST /records         ──► requiere ACL "produce" ──► 201 {"offset": N}
   └─► GET  /records/{offset}──► requiere ACL "consume" ──► 200 {"offset": N, "record": "..."}
          │
          ▼
Motor SegmentedLog (log_store.go)
   ├─► 00000000000000000000.store (prefijo uint64 big-endian 8B + payload)
   ├─► 00000000000000000000.index (entradas fijas 12B: uint32 relOffset + uint64 storePos)
   └─► Rotación automática por maxSegmentBytes + búsqueda O(log S) + lectura ReadAt O(1)
```

## Decisiones de diseño

1. **Separación `.store` e `.index` de ancho fijo (12 bytes):** almacenar registros de longitud variable en `.store` precedidos por 8 bytes *big-endian* permite escrituras secuenciales rápidas, mientras el archivo `.index` mapea `offset_relativo * 12` directamente a la posición exacta en `.store` mediante `os.File.ReadAt`, logrando lecturas en $O(1)$ dentro del segmento sin escanear el archivo de datos.
2. **Rotación y recuperación determinista en disco:** al alcanzar `maxSegmentBytes`, `SegmentedLog` abre un nuevo par `<nextOffset>.store` / `<nextOffset>.index`. Al reabrir un directorio existente, `OpenSegmentedLog` reconstruye en orden todos los segmentos e índices persistidos.
3. **PKI efímera en memoria (`GenerateEphemeralPKI`):** los certificados raíz CA, de servidor (`SAN: localhost, 127.0.0.1`) y de clientes (`writer-client`, `reader-client`) se generan dinámicamente con `ECDSA P-256` en memoria, evitando almacenar secretos o certificados caducados en control de versiones.
4. **Política ACL *deny-by-default*:** estar firmado por la misma CA autentica quién es el par (`401` o rechazo en handshake si falta certificado), pero la tabla `ACL` decide qué puede hacer cada identidad (`writer-client` posee `produce` + `consume`; `reader-client` solo `consume`, recibiendo `403 Forbidden` al intentar escribir).

## Conceptos combinados

- [Commit Log segmentado con índice binario](../../07-data-models-storage/segmented-commit-log/README.md)
- [Transporte seguro TLS y verificación X.509](../../10-networking-communication/tls/README.md)
- [Autenticación mTLS y autorización ACL por CommonName](../../10-networking-communication/mtls-acl-authz/README.md)
- [API HTTP y decodificación estricta JSON](../../10-networking-communication/http-json/README.md)

## Casos de uso

- **Pistas de auditoría regulatoria y *Event Sourcing* (`.store` + `.index` de 12 B):** persistir secuencias inmutables de eventos financieros o de seguridad en segmentos rotativos en disco con búsqueda directa en $O(1)$ por número de offset.
- **Buses de mensajería *Zero-Trust* multi-inquilino (mTLS 1.3 + ACL por `CommonName`):** garantizar criptográficamente que los microservicios productores (`produce`) y los consumidores analíticos (`consume`) solo ejecuten las operaciones autorizadas para su certificado X.509.
- **Colas persistentes embebidas sin Kafka externo:** almacenamiento duradero de alto throughput secuencial para agentes de telemetría, replicadores CDC o motores de colas locales.

## Ejecución

### Demostración autónoma local (por omisión)

Desde la raíz del repositorio:

```powershell
go run ./projects/distributed-log
```

Crea un directorio temporal limpio, genera la CA y certificados mTLS en memoria, levanta `http.Server` con TLS 1.3 mutuo y timeouts completos (`ReadHeaderTimeout: 5s`, `ReadTimeout: 10s`, `WriteTimeout: 10s`, `IdleTimeout: 60s`), produce un registro con `writer-client`, lo lee con `reader-client` y cierra ordenadamente el servidor y los descriptores de archivos:

```text
mTLS demo ok: produced_status=201 offset=0 consumed_status=200 record="payment-authorized-tx-1001" segments=1
```

### Modo servidor persistente (`:8093`)

```powershell
$env:DISTLOG_SERVE = "true"
$env:DISTLOG_ADDR = ":8093"
go run ./projects/distributed-log
```

Soporta parada limpia ante `SIGINT`/`SIGTERM` mediante `signal.NotifyContext`.

## Pruebas

```powershell
go test -v -race -cover ./projects/distributed-log
```

`distributed_log_test.go` verifica sobre `t.TempDir()`:
- Rotación automática en múltiples segmentos `.store`/`.index`, cierre completo y reapertura desde disco verificando lectura $O(1)$ de todos los offsets históricos y `ErrOffsetOutOfRange` en offsets ausentes.
- Servidor HTTPS mTLS real donde `writer-client` produce (`201`) y consume (`200`), `reader-client` recibe `403 Forbidden` al producir y `200 OK` al consumir (`404` en offset inexistente), y un cliente sin certificado válido es rechazado durante el handshake TLS.

## Observabilidad y Seguridad

- **TLS 1.3 obligatorio con `tls.RequireAndVerifyClientCert`:** ningún request HTTP llega al mux sin cadena X.509 verificada contra `ClientCAs`.
- **Protección de recursos:** `http.MaxBytesReader` acota cada registro entrante a 64 KiB, `DisallowUnknownFields()` valida el esquema JSON y `http.Server` aplica los cuatro timeouts defensivos.
- **Permisos de archivo restrictivos:** los segmentos `.store` e `.index` se crean con modo `0600` y el directorio con `0700`.

## Límites explícitos del modo local/fake

- Este nodo gestiona el almacenamiento segmentado y el control de acceso mTLS de una sola instancia local; no incluye replicación Raft multi-nodo ni compactación/retención por antigüedad de segmentos antiguos.
- Utiliza `os.File.WriteAt`/`ReadAt` estándar en lugar de `mmap` específico de sistema operativo para mantener portabilidad pura en Windows, Linux y macOS sin `syscall`/`unsafe`.
- La PKI efímera en memoria es exclusivamente didáctica y de pruebas; un entorno productivo debe aprovisionar certificados desde una CA corporativa o gestor de secretos con rotación y listas de revocación.

## Bibliografía

Consultar el [Catálogo bibliográfico](../../references/books.md):
- **Libro 03 — *Distributed Services with Go* (Travis Jeffery):** Cap. 1 (*JSON over HTTP Log*), Cap. 3 (*Write a Log Package: Segments & Index*) y Cap. 4 (*Secure Your Services: TLS, mTLS & ACLs*).
- **Libro 05 — *Designing Data-Intensive Applications* (Martin Kleppmann):** Cap. 03 (*Storage & Retrieval: Append-Only Logs & Indexes*).
- **Libro 08 — *Let's Go* (Alex Edwards):** Cap. 9 y Cap. 10 (*TLS Configuration & Authentication*).
