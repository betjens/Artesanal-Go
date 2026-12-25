# Throttle, Debounce, Load Shedding y Sondas Liveness vs Readiness (`throttle-debounce-shedding`)

> 🌐 **Idioma / Language:** **Español** | [English](README.en.md)

## 1. Definición y por qué existe

Complementando `retry` y `circuitBreaker` de [resilient-api](../resilient-api/README.md), **Libro 07 (*Cloud Native Go*, Cap. 4 y 9)** introduce cuatro mecanismos indispensables para evitar que un pico de tráfico o una caída parcial de base de datos se convierta en un colapso total del clúster:
1. **Throttle:** impone un presupuesto máximo de llamadas hacia un recurso por ventana de tiempo.
2. **Debounce (`DebounceFirst`):** agrupa una ráfaga rápida de eventos equivalentes (clics repetidos, notificaciones de cambio de archivo/configuración) ejecutando una sola vez y suprimiendo llamadas mientras no haya una pausa de silencio `quietGap`.
3. **Load Shedding (*desprendimiento de carga*):** rechaza inmediatamente el exceso de solicitudes concurrentes con `503 Service Unavailable` + `Retry-After` antes de que el servidor agote toda su RAM encolando goroutines.
4. **Separación estricta Liveness (`/livez`) vs Readiness (`/readyz`):** evita que el orquestador mate procesos sanos cuando el problema está en una dependencia externa.

## 2. Modelo mental y cómo funciona

En [main.go](main.go):
- **`LoadSheddingMiddleware`:** usa un canal con buffer `sem := make(chan struct{}, maxInFlight)` en un `select` no bloqueante con rama `default`. Si los `maxInFlight` slots están ocupados, no espera en cola: responde `503` en microsegundos preservando latencia baja para las solicitudes que sí entraron.
- **`/livez` vs `/readyz` (`HealthProbesHandler`):**
  - **`/readyz` (Readiness):** responde *"¿puede esta instancia recibir tráfico ahora mismo?"*. Si PostgreSQL o una caché crítica cae temporalmente, `/readyz` devuelve `503` para que Kubernetes retire temporalmente el pod de los endpoints del `Service`.
  - **`/livez` (Liveness):** responde *"¿está este proceso Go irremediablemente bloqueado y necesita ser aniquilado y reiniciado?"*. **Jamás consultes dependencias externas compartidas en `/livez`**: si la base de datos parpadea 5 segundos y `/livez` devuelve `503`, Kubernetes matará y reiniciará **todos los pods de tu servicio a la vez**, provocando indisponibilidad total y una tormenta de reconexiones al arrancar.

## 3. Casos de uso

- **Control de cuota saliente o por inquilino (`Throttle`):** clientes Go que consumen APIs externas con límites estrictos por ventana (pasarelas SMS, ERPs corporativos, cuotas de inferencia) evitando bloqueos o penalizaciones del proveedor.
- **Supresión de ráfagas redundantes (`DebounceFirst`):** watchers de archivos/`ConfigMap`, webhooks de invalidación de caché o disparadores de reindexación que reciben decenas de notificaciones en milisegundos y ejecutan una única recarga efectiva por ventana de silencio `quietGap`.
- **Desprendimiento inmediato de sobrecarga (`LoadSheddingMiddleware`):** protección de rutas intensivas en CPU o RAM (generación de reportes PDF, derivación PBKDF2 en `/login`, agregaciones pesadas) devolviendo `503 Service Unavailable` + `Retry-After` sin encolar goroutines hasta sufrir un *Out-Of-Memory*.
- **Sondas `/livez` y `/readyz` diferenciadas en Kubernetes (`HealthProbesHandler`):** microservicios productivos donde `/readyz` retira temporalmente al pod del balanceador si PostgreSQL cae 5 segundos, mientras `/livez` permanece en `200 OK` evitando que el clúster reinicie todos los contenedores sanos en cascada.

## 4. Incorrecto vs Correcto (*Bad vs Good*)

```go
// INCORRECTO: apuntar tanto livenessProbe como readinessProbe a un `/health` que hace `db.Ping()`:
// una caída breve de la BD provoca que Kubernetes mate todos los contenedores saludables en cascada!

// CORRECTO: `/livez` ligero del propio proceso y `/readyz` que verifica dependencias críticas (con caché/timeout corto).
```

### Errores frecuentes
- Encolar solicitudes indefinidamente en lugar de aplicar *load shedding* (`503`): cuando el cliente ya abandonó tras su timeout de 2 s, tu servidor sigue gastando CPU procesando peticiones fantasma de hace 30 s.

## 5. Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
go run ./13-resilience-scalability/throttle-debounce-shedding
go test -v -cover ./13-resilience-scalability/throttle-debounce-shedding
```

Salida esperada:

```text
debounced-executions=1
```

## 6. Relacionado y referencias bibliográficas

- **Relacionado con:** [API resiliente (Retry, Circuit Breaker, Idempotencia)](../resilient-api/README.md), [Token Bucket (`04/concurrency-at-scale`)](../../04-concurrency/concurrency-at-scale/README.md) y [15 — Configuración y despliegue Kubernetes](../../15-configuration-deployment/README.md).
- **Libros de referencia ([catálogo](../../references/books.md)):**
  - **Libro 07 — *Cloud Native Go***: Cap. 4 (*Stability patterns: Debounce, Throttle*) y Cap. 9 (*Overload prevention, Cascading failures & Types of health checks: liveness vs readiness*).
