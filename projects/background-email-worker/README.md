# Background Email Worker

> 🌐 **Idioma / Language:** **Español** | [English](README.en.md)

## Alcance

API HTTP que encola correos en un canal acotado y los procesa en segundo plano con un pool de workers, **reintentos inmediatos acotados** ante fallos transitorios y una **Dead-Letter Queue (DLQ) acotada en memoria** consultable por HTTP. El sender incluido simula la entrega escribiendo logs estructurados sin requerir SMTP ni credenciales externas.

## Arquitectura

```text
POST /emails -> cola acotada -> worker (hasta 3 intentos) -> sender simulado
                                      \-(agota intentos)-> DLQ acotada (GET /dead-letters)
```

En [api.go](api.go), `POST /emails` valida la carga útil y devuelve `202 Accepted` al encolar o `503 Service Unavailable` cuando la cola está llena (*backpressure*). En [worker.go](worker.go), cada worker intenta entregar el trabajo hasta `maxAttempts` veces (por defecto `3`) de forma controlada y sin `time.Sleep`. Si todos los intentos fallan, registra el trabajo, el número de intentos y la causa del último error en una Dead-Letter Queue protegida por `sync.RWMutex`. Al apagar el servidor, primero finalizan las solicitudes HTTP y luego `shutdown()` drena los trabajos pendientes.

## Decisiones

- **Reintentos acotados sin sleeps arbitrarios:** recuperar errores transitorios dentro del worker evita perder correos ante fallos puntuales del adaptador manteniendo ejecución determinista en pruebas.
- **Dead-Letter Queue con capacidad fija:** la DLQ conserva como máximo una ventana acotada (por defecto 64 elementos, descartando el más antiguo al llenarse) para impedir fugas de memoria durante caídas prolongadas del proveedor de correo.
- **Observabilidad integrada:** `GET /metrics` expone contadores de trabajos aceptados, entregados, reintentados y fallidos, mientras `GET /dead-letters` devuelve una instantánea JSON segura para inspección operativa.

## Casos de uso

- **Desacoplamiento de envíos transaccionales en flujos HTTP críticos (`202 Accepted`):** responder en pocos milisegundos al registro o compra de un usuario delegando el envío de correo o webhook a un *worker pool* en segundo plano.
- **Protección contra picos de tráfico (*Backpressure* `503`):** rechazar carga excedente de forma inmediata cuando la cola acotada se llena, evitando agotar la RAM del proceso durante caídas del proveedor SMTP.
- **Tolerancia a fallos y auditoría operativa (Reintentos + `/dead-letters`):** absorber microcortes transitorios con hasta 3 intentos y aislar mensajes permanentemente fallidos en una *Dead-Letter Queue* acotada para inspección y reprocesamiento.

## Ejecución

Desde la raíz del repositorio:

```powershell
go run ./projects/background-email-worker
```

Escucha en `:8088` (configurable con `WORKER_ADDR`, `ReadHeaderTimeout: 5s`) y ejecuta dos workers con una cola de 16 trabajos, hasta 3 intentos por correo y DLQ de 64 entradas.

```powershell
curl.exe -X POST http://localhost:8088/emails -H "Content-Type: application/json" -d '{"to":"ana@example.com","subject":"Hola","body":"Mensaje de prueba"}'
curl.exe http://localhost:8088/dead-letters
curl.exe http://localhost:8088/healthz
curl.exe http://localhost:8088/metrics
```

## Pruebas

```powershell
go test -v -cover ./projects/background-email-worker
```

Las pruebas verifican aceptación HTTP `202`, validación, backpressure cuando la cola se llena, recuperación ante fallo transitorio en el segundo intento y derivación a `/dead-letters` con cota de memoria ante fallos permanentes.

## Límites

Tanto la cola principal como la Dead-Letter Queue viven en memoria y se pierden si el proceso termina abruptamente. Los reintentos son inmediatos (sin *exponential backoff* persistente ni planificación diferida en disco) y el sender predeterminado no habla SMTP real ni garantiza idempotencia extremo a extremo en el destinatario.

## Conceptos relacionados y bibliografía

- [Worker pool](../../04-concurrency/worker-pool/README.md)
- [Procesamiento batch y stream](../../08-data-systems/batch-stream/README.md)
- [API resiliente](../../13-resilience-scalability/resilient-api/README.md)
- [Authentication Service](../authentication-service/README.md)
- **Libros de referencia ([catálogo](../../references/books.md)):** Libro 02 (*Concurrency in Go*, Cap. 04 y 06), Libro 07 (*Cloud Native Go*, Cap. 04) y Libro 09 (*Let's Go Further*, Cap. 9, 11 y 12).
