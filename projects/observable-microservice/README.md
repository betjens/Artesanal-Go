# Observable Microservice

> 🌐 **Idioma / Language:** **Español** | [English](README.en.md)

## Alcance y Requisitos

Microservicio HTTP de catálogo y reserva de inventario diseñado bajo **Arquitectura Hexagonal (Puertos y Adaptadores)** con los tres pilares de observabilidad (*logging* estructurado JSON, métricas Prometheus/`expvar` y trazado distribuido local W3C `traceparent`), separación estricta de sondas `/livez` frente a `/readyz` y protección contra sobrecarga (*Load Shedding*).

- **Requisitos:** Go 1.27 (`module artesanal-go`). 100 % biblioteca estándar (`net/http`, `log/slog`, `expvar`, `sync/atomic`, `crypto/rand`), cero dependencias externas y cero variables globales mutables.

## Arquitectura

```text
Adaptador Entrante HTTP (http_adapter.go)
   ├─► Middleware W3C traceparent + slog JSON + métricas atómicas/expvar
   ├─► Sondas: GET /livez (salud del proceso) vs GET /readyz (salud de dependencias)
   ├─► Telemetría: GET /metrics, GET /debug/vars-custom, GET /traces
   └─► Load Shedding (semáforo acotado maxInFlight -> 503 + Retry-After)
          │
          ▼
Núcleo de Dominio Puro (domain.go)
   ├─► Entidad Reservation + errores de negocio
   ├─► Caso de uso ReservationService
   └─► Puerto Saliente: interfaz InventoryRepository
          │
          ▼
Adaptadores Salientes (observability.go + domain.go)
   ├─► Decorador TracedInventoryRepository (emite spans hijos repo.reserve / repo.get_reservation)
   └─► Fake concurrente MemoryInventoryRepository (con flag setHealthy(bool))
```

## Decisiones de diseño

1. **Dominio desacoplado de la telemetría:** `ReservationService` y `Reservation` no importan `net/http`, `log/slog` ni `expvar`. La generación del span hijo `repo.reserve` ocurre en el decorador `TracedInventoryRepository` que envuelve al puerto `InventoryRepository`, conservando la pureza hexagonal.
2. **Separación estricta `/livez` vs `/readyz`:** cuando `MemoryInventoryRepository` pasa a `setHealthy(false)`, `GET /readyz` devuelve `503 Service Unavailable` para retirar la instancia del balanceador, pero `GET /livez` continúa devolviendo `200 OK` para impedir que un orquestador reinicie todos los contenedores en cascada durante una caída temporal de base de datos.
3. **Encapsulación total de métricas y `expvar`:** `ServiceTelemetry` instancia `*expvar.Int` y `*expvar.Map` directamente con `new(...)` en lugar de `expvar.Publish`, eliminando colisiones globales entre pruebas concurrentes y cumpliendo la regla de cero estado global mutable.
4. **Load Shedding fuera de las sondas:** el semáforo de concurrencia máxima protege los endpoints de negocio (`POST /reservations`, `GET /reservations/{id}`) devolviendo `503` inmediato cuando todos los slots están ocupados, mientras mantiene accesibles `/livez`, `/readyz` y `/metrics` para diagnóstico operativo.

## Conceptos combinados

- [Arquitectura Hexagonal (Puertos y Adaptadores)](../../13-resilience-scalability/hexagonal-service/README.md)
- [Load Shedding y separación Liveness vs Readiness](../../13-resilience-scalability/throttle-debounce-shedding/README.md)
- [Logging estructurado JSON y métricas Prometheus](../../14-observability/observable-api/README.md)
- [Trazado W3C Traceparent con spans padre-hijo y expvar](../../14-observability/tracing-expvar/README.md)

## Casos de uso

- **Microservicios de inventario, pedidos o reservas de alta criticidad (Hexagonal + Telemetría):** mantener las reglas de dominio 100 % puras y probables en microsegundos mientras los adaptadores inyectan logs JSON correlacionados, métricas Prometheus/`expvar` y spans padre-hijo.
- **Despliegues en Kubernetes inmunes a tormentas de reinicios (`/livez` vs `/readyz`):** retirar automáticamente del Service a los pods cuya base de datos está caída (`/readyz -> 503`) sin que el kubelet mate y reinicie el contenedor (`/livez -> 200`).
- **Supervivencia bajo avalanchas de tráfico (*Load Shedding* `503` + `Retry-After`):** limitar las solicitudes de negocio simultáneas en vuelo para garantizar latencia predecible y mantener vivos los endpoints de diagnóstico (`/metrics`, `/traces`).

## Ejecución

Desde la raíz del repositorio:

```powershell
go run ./projects/observable-microservice
```

Escucha por defecto en `:8092` (configurable mediante la variable de entorno `MICROSERVICE_ADDR`) con timeouts `ReadHeaderTimeout: 5s`, `ReadTimeout: 10s`, `WriteTimeout: 10s`, `IdleTimeout: 60s` y parada elegante con `signal.NotifyContext`.

Comandos de verificación manual en otra terminal:

```powershell
$res = Invoke-RestMethod -Method Post -Uri http://localhost:8092/reservations `
  -ContentType 'application/json' `
  -Headers @{ traceparent = '00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01' } `
  -Body '{"sku":"SKU-GO-BOOK","customer_id":"ana","quantity":2}'

Invoke-RestMethod -Uri "http://localhost:8092/reservations/$($res.id)"
Invoke-RestMethod -Uri http://localhost:8092/livez
Invoke-RestMethod -Uri http://localhost:8092/readyz
Invoke-RestMethod -Uri http://localhost:8092/metrics
Invoke-RestMethod -Uri http://localhost:8092/debug/vars-custom
Invoke-RestMethod -Uri http://localhost:8092/traces
```

## Pruebas

```powershell
go test -v -race -cover ./projects/observable-microservice
```

`service_test.go` verifica de forma determinista (sincronizando concurrencia por canales, sin esperas de reloj):
- Creación y lectura de reservas (`201`, `200`), errores de dominio (`404`, `409`), exportación Prometheus (`/metrics`), JSON `expvar` (`/debug/vars-custom`) y logs JSON estructurados con `trace_id`.
- Jerarquía exacta de spans padre-hijo (`HTTP POST /reservations` -> `repo.reserve`) preservando el `trace_id` W3C entrante y enlazando `ParentSpanID`.
- Respuesta `200 OK` en `/livez` frente a `503 Service Unavailable` en `/readyz` al degradar el repositorio con `setHealthy(false)`.
- Activación determinista de *Load Shedding* (`503` + cabecera `Retry-After: 1`) al saturar `MaxInFlight`.

## Observabilidad y Seguridad

- **Tres pilares integrados:** cada solicitud emite una línea `slog` JSON con `trace_id` y `span_id`, incrementa contadores atómicos y `expvar` desglosados por código HTTP y deposita spans consultables en `GET /traces`.
- **Validación defensiva de entrada:** `http.MaxBytesReader` limita el cuerpo JSON a 4 KiB y `DisallowUnknownFields()` rechaza campos inesperados con `400 Bad Request`.
- **Timeouts completos en `http.Server`:** configurados explícitamente para proteger recursos de red.

## Límites explícitos del modo local/fake

- `MemoryInventoryRepository` y `TraceCollector` residen en la memoria del proceso: el stock, las reservas y el buffer circular de spans se reinician al detener el binario.
- `TraceCollector` sustituye localmente a un agente/collector OTLP o Jaeger externo para mantener ejecución 100 % autónoma en Go; en producción los spans se exportarían asíncronamente fuera del proceso.

## Bibliografía

Consultar el [Catálogo bibliográfico](../../references/books.md):
- **Libro 07 — *Cloud Native Go* (Matthew A. Titmus):** Cap. 8 (*Hexagonal Architecture*), Cap. 9 (*Resilience, Load Shedding & Health Checks*) y Cap. 11 (*Observability & Telemetry*).
- **Libro 09 — *Let's Go Further* (Alex Edwards):** Cap. 3 (*JSON Decoding*), Cap. 12 (*Graceful Shutdown*) y Cap. 15 (*Metrics with expvar*).
- **Libro 03 — *Distributed Services with Go* (Travis Jeffery):** Cap. 5 (*Observability: Metrics, Structured Logs & Traces*).
