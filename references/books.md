# Referencias Bibliográficas — Artesanal Go

> 🌐 **Idioma / Language:** **Español** | [English](books.en.md)

Este catálogo registra las **nueve fuentes bibliográficas** cuyo índice maestro de conceptos reside en [CONTEXT.md](../CONTEXT.md). En Artesanal Go los libros actúan como fuentes de verdad técnica y pedagógica, mientras que el repositorio se estructura por **dominios de ingeniería** (`00-foundations` a `15-configuration-deployment` y `projects/`).

Para consultar la relación exacta entre cada unidad implementada y las omisiones justificadas, revisa la [Matriz de Trazabilidad Bibliográfica](traceability.md).

---

## Catálogo de los nueve libros de referencia

### Libro 01 — *Learning Go* (Jon Bodner)
- **Ámbito principal:** Fundamentos idiomáticos del lenguaje Go, sistema de tipos, memoria, punteros, interfaces, generics, manejo de errores, módulos, concurrencia base, biblioteca estándar, `context`, testing y reflexión/`unsafe`/`cgo`.
- **Capítulos en `CONTEXT.md`:** `01` (Go Environment & Tooling) a `16` (Advanced Go: Reflection, Unsafe & Cgo).
- **Dominios principales en Artesanal Go:** `00-foundations`, `01-go-language`, `02-data-structures-memory`, `03-types-functions-errors`, `04-concurrency`, `05-testing-quality`, `10-networking-communication`.

### Libro 02 — *Concurrency in Go* (Katherine Cox-Buday)
- **Ámbito principal:** Fundamentos de concurrencia vs paralelismo, condiciones de carrera, modelo de memoria, filosofía CSP, primitivas del paquete `sync`, composición avanzada de canales, prevención de fugas de goroutines, concurrencia a gran escala (heartbeats, rate limiting, replicación de solicitudes) y planificador del runtime de Go.
- **Capítulos en `CONTEXT.md`:** `01` (Concurrency Fundamentals) a `08` (Go Runtime & Scheduling).
- **Dominios principales en Artesanal Go:** `04-concurrency`, `13-resilience-scalability`, `projects/background-email-worker`.

### Libro 03 — *Distributed Services with Go* (Travis Jeffery)
- **Ámbito principal:** Construcción de servicios distribuidos desde cero en Go: serialización con Protocol Buffers, almacenamiento en commit logs append-only con segmentos e índices, servicios gRPC, seguridad TLS/mTLS y ACLs, observabilidad, descubrimiento de servicios, consenso con Raft, balanceo de carga del lado cliente y despliegue en contenedores/Kubernetes.
- **Capítulos en `CONTEXT.md`:** `01` (Distributed Systems Fundamentals) a `11` (Cloud & Distributed Infrastructure).
- **Dominios principales en Artesanal Go:** `07-data-models-storage`, `09-distributed-systems`, `10-networking-communication`, `12-security`, `14-observability`, `15-configuration-deployment`.

### Libro 04 — *Efficient Go* (Bartłomiej Płotka)
- **Ámbito principal:** Ingeniería de rendimiento basada en datos, requisitos de eficiencia sin optimización prematura, arquitectura de CPU/cachés y asignador/GC de Go, complejidad algorítmica práctica, micro/macrobenchmarks fiables, profiling con `pprof` y optimización de asignaciones mediante el método *Three Rs* (Reduce, Reuse, Recycle).
- **Capítulos en `CONTEXT.md`:** `01` (Performance Fundamentals) a `10` (Memory & Resource Optimization Patterns).
- **Dominios principales en Artesanal Go:** `05-testing-quality`, `06-performance`, `14-observability`.

### Libro 05 — *Designing Data-Intensive Applications* (Martin Kleppmann)
- **Ámbito principal:** Arquitectura de sistemas de datos OLTP/OLAP, requisitos no funcionales (percentiles de latencia, fiabilidad, escalabilidad), modelos de datos, motores de almacenamiento (B-Trees, LSM-Trees, almacenamiento columnar), evolución de esquemas, replicación, particionado/sharding, transacciones y niveles de aislamiento, fallos parciales, consenso/linearizabilidad, procesamiento batch/stream y ética/gobernanza de datos.
- **Capítulos en `CONTEXT.md`:** `01` (Data Systems Architecture) a `14` (Data Ethics & Governance).
- **Dominios principales en Artesanal Go:** `07-data-models-storage`, `08-data-systems`, `09-distributed-systems`, `projects/cloud-native-kv`.

### Libro 06 — *100 Go Mistakes and How to Avoid Them* (Teiva Harsanyi)
- **Ámbito principal:** Catálogo transversal de errores reales de diseño e implementación en Go: shadowing, contaminación de interfaces, fugas de capacidad en slices y maps, trampas de `range` y `defer`, UTF-8/runas, nil interfaces/receivers, gestión de errores, carreras y fugas de goroutines/timers, malos usos de `net/http`/`database/sql`/`encoding/json`, trampas en tests/benchmarks y alineación/escape en memoria.
- **Capítulos en `CONTEXT.md`:** `01` (Code & Project Organization) a `11` (Performance & Optimization).
- **Dominios principales en Artesanal Go:** Transversal a todas las secciones (`00` a `14`), reflejado en las secciones *Errores comunes* y *Bad vs Good*.

### Libro 07 — *Cloud Native Go* (Matthew A. Titmus)
- **Ámbito principal:** Los cinco atributos cloud native (escalabilidad, bajo acoplamiento, resiliencia, manejabilidad y observabilidad), patrones de estabilidad (circuit breaker, retry, throttle, debounce, timeout) y concurrencia (fan-in, fan-out, future, sharding), Twelve-Factor App, arquitectura hexagonal, configuración/feature flags y construcción de un Key-Value Store cloud native.
- **Capítulos en `CONTEXT.md`:** `1` (Five Key Cloud Native Characteristics) a `11` (Observability & Telemetry).
- **Dominios principales en Artesanal Go:** `08-data-systems`, `13-resilience-scalability`, `14-observability`, `15-configuration-deployment`, `projects/cloud-native-kv`.

### Libro 08 — *Let's Go* (Alex Edwards)
- **Ámbito principal:** Desarrollo de aplicaciones web en Go con `net/http`: enrutamiento, inyección explícita de dependencias, acceso SQL y pools de conexiones, plantillas HTML seguras, middlewares composables, validación de formularios, gestión de sesiones por cookie, HTTPS/TLS, autenticación, CSRF, `context` por solicitud y pruebas con `httptest`.
- **Capítulos en `CONTEXT.md`:** `1` (Web Application Fundamentals) a `14` (Guided Exercises).
- **Dominios principales en Artesanal Go:** `05-testing-quality`, `10-networking-communication`, `11-web-development`, `12-security`, `projects/authentication-service`.

### Libro 09 — *Let's Go Further* (Alex Edwards)
- **Ámbito principal:** Diseño y construcción de APIs REST JSON de producción en Go: envelopes y decodificación estricta, validación, migraciones SQL, CRUD con concurrencia optimista, filtrado/ordenación/paginación, logging estructurado, rate limiting, graceful shutdown, tareas en segundo plano con envío de correo, tokens de activación/autenticación, permisos, CORS, métricas y despliegue.
- **Capítulos en `CONTEXT.md`:** `1` (REST API Fundamentals) a `18` (Additional Backend Topics).
- **Dominios principales en Artesanal Go:** `10-networking-communication`, `11-web-development`, `12-security`, `14-observability`, `15-configuration-deployment`, `projects/movies-api`, `projects/authentication-service`, `projects/background-email-worker`.

---

## Criterio de citación y ampliaciones

1. Cada README de concepto identifica explícitamente el libro y capítulo de `CONTEXT.md` que respalda su diseño.
2. Cuando Artesanal Go adapta una tecnología externa mostrada en un libro (por ejemplo, MySQL/PostgreSQL, Serf, Docker/GKE, Caddy o routers de terceros) a una **interfaz Go + implementación Fake de biblioteca estándar**, se documenta expresamente como adaptación local reproducible en Go puro.
