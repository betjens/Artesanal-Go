# Proyectos Integrados

Aplicaciones completas en Go estándar que combinan múltiples conceptos de los dominios `00` a `15` en servicios cohesivos, probables localmente sin infraestructura externa.

---

## Proyectos implementados y verificables

| Proyecto | Puerto | Dominios integrados | Fakes / Almacenamiento local | Comando de prueba |
|---|---|---|---|---|
| [Cloud Native Key-Value Store](cloud-native-kv/README.md) | `:8085` (`KV_ADDR`) | Particionado FNV-1a + réplica local (`08`), HTTP/JSON (`10`), Bearer en tiempo constante (`12`), `slog` + `/metrics` + `/healthz` (`14`), Docker/K8s (`15`) | Particiones concurrentes en memoria + `internal/platformfake` para Dockerfile y Kubernetes | `go test ./projects/cloud-native-kv` |
| [Movies REST API](movies-api/README.md) | `:8086` | API REST CRUD, validación estricta JSON, filtros, ordenación y paginación (`10`, `11`), pruebas HTTP (`05`) | Interfaz `movieStore` con implementación concurrente `memoryStore` | `go test ./projects/movies-api` |
| [Authentication Service](authentication-service/README.md) | `:8087` | Registro, derivación PBKDF2-HMAC-SHA256 con salt aleatorio, tokens opacos de 256 bits, expiración y revocación (`11`, `12`) | `authStore` en memoria con reloj inyectable (`now func() time.Time`) para pruebas deterministas sin sleeps | `go test ./projects/authentication-service` |
| [Background Email Worker](background-email-worker/README.md) | `:8088` | Worker pool concurrente (`04`), backpressure con cola acotada (`202` / `503`), métricas atómicas (`14`) y drenado ordenado en graceful shutdown (`11`, `13`) | Interfaz `emailSender` con `logSender` local y `recordingSender` determinista en tests | `go test ./projects/background-email-worker` |

### Ejecución conjunta de pruebas de proyectos

```powershell
go test -cover ./projects/...
```

---

## Proyectos planificados (Hito 8)

Los siguientes cuatro proyectos integrados definidos en [IMPLEMENTATION.md](../IMPLEMENTATION.md) están pendientes de implementación tras completar los conceptos avanzados de los Hitos 2 a 7:

1. **Resilient HTTP Client (`resilient-http-client`)**: cliente HTTP con timeouts por fase, reintentos con jitter, circuit breaker, propagación de correlación y pruebas con fallos inyectados.
2. **Observable Microservice (`observable-microservice`)**: servicio con arquitectura hexagonal, `slog`, métricas Prometheus/`expvar`, spans locales y separación `/livez` vs `/readyz`.
3. **Distributed Log (`distributed-log`)**: servicio de commit log segmentado en disco con índice binario de offsets y control de acceso mTLS + ACL.
4. **Replicated Service (`replicated-service`)**: clúster local de múltiples nodos con descubrimiento, replicación coordinada por líder y failover de cliente.
