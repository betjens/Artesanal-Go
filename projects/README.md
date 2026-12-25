# Proyectos Integrados (`projects/`)

> 🌐 **Idioma / Language:** **Español** | [English](README.en.md)

Catálogo completo de las **ocho aplicaciones integradas** de Artesanal Go. Cada proyecto combina múltiples conceptos de los dominios `00` a `15` en sistemas cohesivos implementados con **100 % biblioteca estándar de Go 1.27**, verificables localmente sin infraestructura externa, sin `time.Sleep` arbitrarios y sin estado global mutable.

---

## Catálogo de los 8 proyectos implementados

| # | Proyecto | Puerto / Modo | Dominios y conceptos combinados | Fakes / Persistencia local | Comando de verificación |
|---|---|---|---|---|---|
| 1 | [Cloud Native Key-Value Store](cloud-native-kv/README.md) | `:8085` (`KV_ADDR`) | Particionado FNV-1a + réplica local (`08`), **Transaction Log / WAL JSONL** opcional (`KV_WAL_PATH`, `07`), Bearer constante (`12`), `slog` + `/metrics` (`14`), Docker/K8s (`15`) | Particiones concurrentes + WAL en archivo temporal + `internal/platformfake` | `go test -cover ./projects/cloud-native-kv` |
| 2 | [Movies REST API](movies-api/README.md) | `:8086` (`MOVIES_ADDR`) | REST CRUD + **`PATCH` parcial con punteros**, **Optimistic Concurrency Control (`409 Conflict`)**, búsqueda, ordenación, paginación y `X-Total-Count` (`10`, `11`) | Interfaz `movieStore` con `memoryStore` versionado | `go test -cover ./projects/movies-api` |
| 3 | [Authentication Service](authentication-service/README.md) | `:8087` (`AUTH_ADDR`) | Registro, hashing PBKDF2-HMAC-SHA256, **activación por token de un solo uso hasheado (`SHA-256`)**, sesiones opacas revocables y expiración (`11`, `12`) | `authStore` concurrente con `outbox` fake y reloj inyectable | `go test -cover ./projects/authentication-service` |
| 4 | [Background Email Worker](background-email-worker/README.md) | `:8088` (`WORKER_ADDR`) | Worker pool (`04`), cola acotada con backpressure (`202` / `503`), **reintentos acotados + Dead-Letter Queue (`/dead-letters`)** y drenado ordenado (`11`, `13`, `14`) | Interfaz `emailSender` con `logSender` y fakes de fallo transitorio/permanente | `go test -cover ./projects/background-email-worker` |
| 5 | [Resilient HTTP Client](resilient-http-client/README.md) | Demo CLI / Librería | Retry exponencial cancelable (solo errores transitorios `502`/`503`/`504`/`429`), **Circuit Breaker determinista**, `Idempotency-Key` y propagación W3C `traceparent` (`10`, `13`, `14`) | Servidores `httptest` con inyección de fallos y reloj inyectable | `go test -cover ./projects/resilient-http-client` |
| 6 | [Observable Microservice](observable-microservice/README.md) | `:8092` (`MICROSERVICE_ADDR`) | **Arquitectura Hexagonal** (`13`), `log/slog` JSON, `/metrics` Prometheus, `expvar` (`/debug/vars-custom`), árbol de spans W3C (`/traces`), Load Shedding `503` y `/livez` vs `/readyz` (`13`, `14`) | `InventoryRepository` fake con control de salud `setHealthy` y recolector local de spans | `go test -cover ./projects/observable-microservice` |
| 7 | [Distributed Log](distributed-log/README.md) | `:8093` (`DISTLOG_ADDR`) / Demo mTLS | **Commit Log binario segmentado** (`.store` + índice `.index` de 12B con rotación y lectura $O(1)$, `07`) expuesto sobre **HTTPS mTLS + autorización ACL** (`produce` vs `consume`, `10`, `12`) | Segmentos en `t.TempDir()` + CA y certificados X.509 efímeros en memoria | `go test -cover ./projects/distributed-log` |
| 8 | [Replicated Service](replicated-service/README.md) | `:8094` (`REPLICATED_ADDR`) | Clúster de 3 nodos con **elección de líder por términos y quórum (`>= 2/3`)**, *step-down* tras partición (`09/raft-consensus-sim`) y **picker client-side** (escrituras al líder, lecturas *Least-In-Flight* a seguidores, `09`) | Red de clúster determinista en memoria con aislamiento de nodos y failover | `go test -cover ./projects/replicated-service` |

---

## Casos de uso

- **Almacenamiento y estado distribuido (`cloud-native-kv`, `distributed-log`, `replicated-service`):** cachés internas particionadas con recuperación WAL, buses de auditoría/eventos sobre mTLS con control de acceso por identidad X.509 y servicios de configuración replicados por quórum con *failover* automático ante caída del líder.
- **APIs de negocio e identidad (`movies-api`, `authentication-service`):** catálogos REST con filtros, paginación y control de concurrencia optimista frente a ediciones simultáneas, más flujos completos de alta de usuarios, activación fuera de banda con tokens hasheados y sesiones revocables.
- **Procesamiento asíncrono, clientes resilientes y operación (`background-email-worker`, `resilient-http-client`, `observable-microservice`):** colas de notificaciones con *backpressure* y *Dead-Letter Queue*, SDKs internos de integración HTTP protegidos con *Circuit Breaker* e idempotencia, y microservicios hexagonales instrumentados con logs, métricas, spans y *Load Shedding*.

## Validación conjunta de los 8 proyectos

Desde la raíz del repositorio:

```powershell
go test -v -cover ./projects/...
```

## Referencias bibliográficas

Cada proyecto enlaza en su `README.md` tanto a las unidades conceptuales reutilizadas como a los capítulos específicos del [catálogo de los nueve libros](../references/books.md) y su registro en la [matriz de trazabilidad](../references/traceability.md).
