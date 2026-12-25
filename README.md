<div align="center">
  <img src="./logo.png" alt="Artesanal Go" width="260">
  <h1>Artesanal Go</h1>
  <p><strong>Learn it. Implement it. Understand it. Run it. Reuse it.</strong></p>
  <p>🌐 <strong>Idioma / Language:</strong> <strong>Español</strong> | <a href="README.en.md">English</a></p>
</div>

Repositorio técnico y guía práctica bilingüe de ingeniería de software y backend con **Go 1.27**. Transforma el conocimiento de nueve libros de referencia sobre el lenguaje Go, concurrencia, rendimiento, arquitectura web, servicios cloud native y sistemas intensivos en datos en **explicaciones conceptuales, implementaciones ejecutables independientes, pruebas reproducibles y proyectos integrados**.

---

## 1. Propósito y filosofía

Artesanal Go se organiza **por dominio técnico, no por libro**. Cada unidad enseña cómo pensar, diseñar, implementar, probar y operar software con Go:

- **Go como lenguaje único de implementación:** toda la lógica de dominio, estructuras de datos, concurrencia, servicios, simulaciones y pruebas está escrita en Go con comentarios explicativos en **Español e Inglés**.
- **Mecanismos internos y criterio arquitectónico:** cada concepto explica qué problema resuelve, cómo funciona bajo el capó, cuándo usarlo, cuándo evitarlo y sus *trade-offs*.
- **Ejecución local 100 % autónoma:** ningún recorrido principal exige cuentas cloud, bases de datos instaladas, daemons de contenedores ni credenciales externas.

### Casos de uso

- **Onboarding y estandarización de equipos Backend en Go:** referencia ejecutable para alinear convenciones idiomáticas de Go 1.27, manejo de errores, concurrencia segura, `context.Context`, pruebas deterministas sin *flakiness* y diseño libre de estado global.
- **Diseño de APIs REST, gRPC y microservicios Cloud Native:** plantillas de referencia en biblioteca estándar para autenticación/autorización (PBKDF2, JWT, tokens SHA-256, mTLS + ACL), control de concurrencia optimista (`409`), resiliencia (retry, circuit breaker, load shedding, `/livez` vs `/readyz`) y observabilidad (`slog`, Prometheus, `expvar`, W3C `traceparent`).
- **Ingeniería de rendimiento y motores de datos:** banco de pruebas reproducible para diagnosticar fugas de memoria/goroutines, optimizar asignaciones con *Three Rs* y `pprof`, y comprender motores append-only, LSM-Tree, B-Tree, MVCC, replicación y consenso tipo Raft.

---

## 2. Requisitos e instalación

- **Go `1.27`** (`go 1.27.0` declarado en [go.mod](go.mod)).
- **Opcional:** `GNU Make` si deseas usar los atajos de [Makefile](Makefile). Todos los comandos pueden ejecutarse directamente con la herramienta `go` en Windows (PowerShell), Linux y macOS.
- **Nota sobre `-race` (detector de carreras):** `go test -race` requiere `CGO_ENABLED=1` y un compilador C (`gcc` / Clang; en Windows, Mingw-w64). La validación con `-race` se ejecuta de forma obligatoria en Linux mediante [GitHub Actions CI](.github/workflows/ci.yml).

### Configuración inicial opcional

```powershell
# PowerShell (Windows)
Copy-Item .env.example .env
```

```sh
# Bash / Zsh (Linux / macOS)
cp .env.example .env
```

*(Los servicios utilizan valores locales seguros por defecto cuando `.env` no está presente, salvo aquellos que exigen secretos explícitos como `TOKEN_SECRET` o `KV_API_KEY`).*

---

## 3. Comandos de validación, pruebas y construcción

### Comandos nativos multiplataforma (obligatorios de validación)

```powershell
# Verificar formato, análisis estático y compilación estática completa
gofmt -l .
go vet ./...
go build -trimpath ./...

# Ejecutar toda la suite de pruebas y cobertura
go test ./...
go test -cover ./...
```

### Comandos adicionales (opcionales según entorno u objetivo)

```powershell
# Detector de carreras (requiere CGO_ENABLED=1 y compilador C, verificado en CI)
go test -race ./...

# Benchmarks con bucle moderno b.Loop() y medición de memoria (PowerShell y sh)
go test -run '^$' -bench . -benchmem ./05-testing-quality/quality-workflow ./06-performance/...

# Fuzzing acotado (ejemplo de 2 segundos)
go test -run '^$' -fuzz FuzzNormalizeLabel -fuzztime 2s ./05-testing-quality/quality-workflow
```

### Equivalentes con `Makefile`

```sh
make help
make fmt
make fmt-check
make vet
make test
make test-race
make coverage
make bench
make check
```

---

## 4. Política de dependencias

1. **Prioridad absoluta a la biblioteca estándar de Go:** la totalidad de los dominios y proyectos (salvo la unidad específica de gRPC/Protobuf) utilizan **exclusivamente la biblioteca estándar de Go 1.27** (`net/http`, `html/template`, `expvar`, `log/slog`, `crypto/tls`, `crypto/pbkdf2`, `crypto/hmac`, `testing`, `net/http/httptest`, `net/http/httputil`, `sync`, `sync/atomic`, `slices`, `maps`).
2. **Restricción estricta de terceros:** no se incorporan frameworks, routers, ORMs ni librerías ajenas al ecosistema oficial de Google.
3. **Única dependencia externa permitida y documentada:** únicamente en [10-networking-communication/grpc-protobuf](10-networking-communication/grpc-protobuf/README.md) se utilizan los módulos oficiales de Google `google.golang.org/protobuf v1.36.12` y `google.golang.org/grpc v1.86.0` (cuyas únicas dependencias transitivas en [go.mod](go.mod) son `google.golang.org/genproto/googleapis/rpc` y `golang.org/x/{net,sys,text}`, todas oficiales de Google / The Go Authors), con stubs versionados y transporte en memoria `bufconn` para ejecutar sin `protoc` ni puertos de red.

---

## 5. Política de fakes y tecnologías externas

Cuando un concepto interactúa con bases de datos, brokers, correo, contenedores, orquestadores o proxies externos:

- **Abstracción mínima:** se define una interfaz Go pequeña junto al consumidor que expresa únicamente la capacidad requerida por el dominio.
- **Implementación Fake en Go:** permite ejecutar y probar el flujo localmente de forma determinista, respetando `context.Context`, permitiendo simular fallos y **sin usar `time.Sleep` arbitrarios** como sincronización.
- **Terminología precisa:**
  - **Fake:** implementación funcional simplificada en memoria (ej. `fakeDB` en `notes-api`, `memoryStore` en `movies-api`, `FakeNginx` sobre `httputil.ReverseProxy`).
  - **Stub:** respuesta preprogramada mínima para aislar una ruta de código.
  - **Mock / Spy:** doble que registra interacciones para verificar llamadas (ej. `recordingSender` en `background-email-worker`).
  - **Servicio real / Emulador:** infraestructura externa opcional; nunca bloquea el camino principal de aprendizaje ni se confunde con las garantías de un fake en un solo proceso.

---

## 6. Estructura del repositorio y estado de implementación

| Dominio / Carpeta | Enfoque técnico | Unidades actuales | Estado |
|---|---|---|---|
| [00-foundations](00-foundations/README.md) | Entorno, módulos, paquete `main`, `embed.FS` y build tags | `first-program`, `tooling-embed-tags` | Completado y verificado |
| [01-go-language](01-go-language/README.md) | Control de flujo, shadowing, `range`, UTF-8/runas e interfaces | `control-flow`, `strings-runes-utf8`, `interfaces` | Completado y verificado |
| [02-data-structures-memory](02-data-structures-memory/README.md) | Arrays, slices, fugas de capacidad, maps, `iota` y embedding | `collections`, `slice-internals-leaks`, `pointers-structs-embedding` | Completado y verificado |
| [03-types-functions-errors](03-types-functions-errors/README.md) | Tipos, wrapping, Functional Options, `defer`, Generics y `reflect`/`unsafe` | `typed-errors`, `functions-closures-defer`, `generics`, `reflection-unsafe-notes` | Completado y verificado |
| [04-concurrency](04-concurrency/README.md) | Modelo de memoria, `sync` (`wg.Go`), canales CSP, `or`/`tee`/`bridge`, hedging y M:P:G | `safe-counter`, `memory-model-hazards`, `sync-primitives`, `worker-pool`, `csp-pipelines-fanout`, `channel-composition`, `concurrency-at-scale`, `scheduler-runtime` | Completado y verificado |
| [05-testing-quality](05-testing-quality/README.md) | Table-driven tests, `httptest`, fuzzing, benchmarks (`b.Loop`) y calidad | `quality-workflow`, `http-testing` | Completado y verificado |
| [06-performance](06-performance/README.md) | Complejidad, trampas de benchmark, *Three Rs* (`sync.Pool`), AoS/SoA y *false sharing* | `experiments`, `benchmark-pitfalls`, `three-rs-optimization`, `memory-layout-alignment` | Completado y verificado |
| [07-data-models-storage](07-data-models-storage/README.md) | Índices, commit log segmentado, LSM vs B-Tree, OLTP/OLAP y esquemas | `model-index`, `append-log`, `segmented-commit-log`, `lsm-vs-btree`, `oltp-vs-olap-columnar`, `schema-evolution` | Completado y verificado |
| [08-data-systems](08-data-systems/README.md) | MVCC/SSI, replicación con lag/vectores, consistent hashing y CDC/Event-Time | `transaction-simulation`, `mvcc-isolation-anomalies`, `partition-replication`, `async-replication-conflicts`, `consistent-hashing-rebalance`, `batch-stream`, `stream-windows-cdc` | Completado y verificado |
| [09-distributed-systems](09-distributed-systems/README.md) | Descubrimiento, quórums, relojes/fencing, consenso Raft y pickers | `service-discovery`, `quorum`, `logical-clocks-leases`, `raft-consensus-sim`, `client-load-balancer` | Completado y verificado |
| [10-networking-communication](10-networking-communication/README.md) | HTTP/JSON, gRPC + Protobuf (`bufconn`), TLS/mTLS y autorización ACL | `http-json`, `grpc-protobuf`, `tls`, `mtls-acl-authz` | Completado y verificado |
| [11-web-development](11-web-development/README.md) | SSR `html/template` + CSRF, REST CRUD/`PATCH`, OCC (`409`), migraciones SQL y sesiones | `notes-api`, `session-cookie`, `html-templates-forms-csrf` | Completado y verificado |
| [12-security](12-security/README.md) | PBKDF2, JWT HMAC, RBAC, CORS, rate limit y tokens SHA-256 de activación/reset | `secure-api`, `token-activation-reset` | Completado y verificado |
| [13-resilience-scalability](13-resilience-scalability/README.md) | Idempotencia, retry, circuit breaker, throttle/debounce, load shedding, `/livez` vs `/readyz` y Hexagonal | `resilient-api`, `throttle-debounce-shedding`, `hexagonal-service` | Completado y verificado |
| [14-observability](14-observability/README.md) | `log/slog` JSON, `/metrics`, `expvar`, W3C `traceparent` + spans locales y flags | `observable-api`, `tracing-expvar` | Completado y verificado |
| [15-configuration-deployment](15-configuration-deployment/README.md) | Dockerfile `scratch`, Kubernetes probes y Nginx verificados con fakes | `fake_platform_test.go` | Completado y verificado con `internal/platformfake` |
| [projects](projects/README.md) | Los 8 sistemas integrados completos combinando los 16 dominios | `cloud-native-kv`, `movies-api`, `authentication-service`, `background-email-worker`, `resilient-http-client`, `observable-microservice`, `distributed-log`, `replicated-service` | 8/8 proyectos completados y verificados |
| [references](references/books.md) | Catálogo de los 9 libros, matriz de trazabilidad y omisiones | [books.md](references/books.md), [traceability.md](references/traceability.md) | Completado y verificado |

### Mapa de puertos locales (ejecución manual sin colisiones)

| Puerto predeterminado | Variable de entorno | Paquete ejecutable |
|---|---|---|
| `:8080` | `HTTP_ADDR` | `./11-web-development/notes-api` |
| `:8081` | *(fijo local)* | `./11-web-development/session-cookie` |
| `:8082` | *(fijo local)* | `./12-security/secure-api` |
| `:8083` | *(fijo local)* | `./13-resilience-scalability/resilient-api` |
| `:8084` | `OBSERVABILITY_ADDR` | `./14-observability/observable-api` |
| `:8085` | `KV_ADDR` | `./projects/cloud-native-kv` |
| `:8086` | `MOVIES_ADDR` | `./projects/movies-api` |
| `:8087` | `AUTH_ADDR` | `./projects/authentication-service` |
| `:8088` | `WORKER_ADDR` | `./projects/background-email-worker` |
| `:8089` | `HTTP_JSON_ADDR` | `./10-networking-communication/http-json` |
| `:8090` | `HTTP_TEST_ADDR` | `./05-testing-quality/http-testing` |
| `:8091` | *(fijo local)* | `./11-web-development/html-templates-forms-csrf` |
| `:8092` | `MICROSERVICE_ADDR` | `./projects/observable-microservice` |
| `:8093` | `DISTLOG_ADDR` (`DISTLOG_SERVE=true`) | `./projects/distributed-log` |
| `:8094` | `REPLICATED_ADDR` | `./projects/replicated-service` |

---

## 7. Referencias y licencia

- [references/books.md](references/books.md) y [references/traceability.md](references/traceability.md): catálogo bibliográfico, matriz de trazabilidad y registro de omisiones justificadas.
- [LICENSE](LICENSE): licencia del repositorio.
