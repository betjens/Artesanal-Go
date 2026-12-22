# Background Email Worker

## Alcance

API pequeña que acepta correos en una cola acotada y los procesa en segundo plano con varios workers. El sender incluido simula la entrega escribiendo un log; no requiere SMTP ni credenciales.

## Arquitectura

```text
POST /emails -> cola acotada -> worker -> sender simulado
```

La API devuelve `202 Accepted` al encolar. El pool limita la memoria y rechaza con `503` cuando la cola está llena. Al apagar el servidor, primero termina las solicitudes HTTP y luego drena los trabajos encolados.

## Ejecución

Desde la raíz del repositorio:

```powershell
go run ./projects/background-email-worker
```

Escucha en `:8088` y ejecuta dos workers con una cola de 16 trabajos.

```powershell
curl.exe -X POST http://localhost:8088/emails -H "Content-Type: application/json" -d '{"to":"ana@example.com","subject":"Hola","body":"Mensaje de prueba"}'
curl.exe http://localhost:8088/healthz
curl.exe http://localhost:8088/metrics
```

## Pruebas

```powershell
go test ./projects/background-email-worker
```

Las pruebas verifican aceptación HTTP, entrega simulada, validación y rechazo cuando la cola está llena.

## Límites

La cola vive en memoria. Un reinicio pierde los trabajos pendientes. La entrega no contacta un servidor SMTP ni confirma una recepción real. Para producción se necesitarían persistencia, autenticación, política de reintentos y un proveedor de correo.

## Conceptos relacionados y bibliografía

- [Worker pool](../../04-concurrency/worker-pool/README.md)
- [Procesamiento batch y stream](../../08-data-systems/batch-stream/README.md)
- [API resiliente](../../13-resilience-scalability/resilient-api/README.md)
- **Libros de referencia ([catálogo](../../references/books.md)):** Libro 02 (*Concurrency in Go*, Cap. 04 y 06) y Libro 09 (*Let's Go Further*, Cap. 9 y 11).
