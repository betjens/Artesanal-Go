# Bibliographic References — Artesanal Go

> 🌐 **Language / Idioma:** [Español](books.md) | **English**

This catalog documents the **nine reference books** whose master concept index lives in [CONTEXT.md](../CONTEXT.md). In Artesanal Go, the books serve as technical and pedagogical sources of truth, while the repository is structured by **engineering domains** (`00-foundations` through `15-configuration-deployment` and `projects/`).

For the exact mapping between every implemented unit and justified scope omissions, see the [Bibliographic Traceability Matrix](traceability.en.md).

---

## Catalog of the Nine Reference Books

### Book 01 — *Learning Go* (Jon Bodner)
- **Primary Scope:** Idiomatic Go fundamentals, type system, memory layout, pointers, interfaces, generics, error handling, modules, core concurrency, standard library, `context`, testing, and reflection/`unsafe`/`cgo`.
- **Chapters in `CONTEXT.md`:** `01` (Go Environment & Tooling) to `16` (Advanced Go: Reflection, Unsafe & Cgo).
- **Primary Domains in Artesanal Go:** `00-foundations`, `01-go-language`, `02-data-structures-memory`, `03-types-functions-errors`, `04-concurrency`, `05-testing-quality`, `10-networking-communication`.

### Book 02 — *Concurrency in Go* (Katherine Cox-Buday)
- **Primary Scope:** Concurrency vs parallelism, data races, Go memory model, CSP philosophy, `sync` primitives, advanced channel composition, goroutine leak prevention, concurrency at scale (heartbeats, rate limiting, replicated/hedged requests), and the Go runtime scheduler.
- **Chapters in `CONTEXT.md`:** `01` (Concurrency Fundamentals) to `08` (Go Runtime & Scheduling).
- **Primary Domains in Artesanal Go:** `04-concurrency`, `13-resilience-scalability`, `projects/background-email-worker`.

### Book 03 — *Distributed Services with Go* (Travis Jeffery)
- **Primary Scope:** Building distributed services from scratch in Go: Protocol Buffers serialization, append-only segmented commit logs with binary indexes, gRPC services, TLS/mTLS and ACL security, observability, service discovery, Raft consensus, client-side load balancing, and container/Kubernetes deployment.
- **Chapters in `CONTEXT.md`:** `01` (Distributed Systems Fundamentals) to `11` (Cloud & Distributed Infrastructure).
- **Primary Domains in Artesanal Go:** `07-data-models-storage`, `09-distributed-systems`, `10-networking-communication`, `12-security`, `14-observability`, `15-configuration-deployment`.

### Book 04 — *Efficient Go* (Bartłomiej Płotka)
- **Primary Scope:** Data-driven performance engineering, efficiency requirements without premature optimization, CPU/cache hierarchy and Go allocator/GC behavior, practical algorithmic complexity, reliable micro/macrobenchmarks, `pprof` profiling, and allocation reduction via the *Three Rs* (Reduce, Reuse, Recycle).
- **Chapters in `CONTEXT.md`:** `01` (Performance Fundamentals) to `10` (Memory & Resource Optimization Patterns).
- **Primary Domains in Artesanal Go:** `05-testing-quality`, `06-performance`, `14-observability`.

### Book 05 — *Designing Data-Intensive Applications* (Martin Kleppmann)
- **Primary Scope:** OLTP/OLAP data-system architecture, non-functional requirements (tail latency percentiles, reliability, scalability), data models, storage engines (B-Trees, LSM-Trees, columnar layouts), schema evolution, replication, partitioning/sharding, transactions and isolation anomalies, partial failures, consensus/linearizability, batch/stream processing, and data ethics/governance.
- **Chapters in `CONTEXT.md`:** `01` (Data Systems Architecture) to `14` (Data Ethics & Governance).
- **Primary Domains in Artesanal Go:** `07-data-models-storage`, `08-data-systems`, `09-distributed-systems`, `projects/cloud-native-kv`.

### Book 06 — *100 Go Mistakes and How to Avoid Them* (Teiva Harsanyi)
- **Primary Scope:** Cross-cutting catalog of real-world Go design and implementation pitfalls: variable shadowing, interface pollution, slice/map capacity leaks, `range` and `defer` traps, UTF-8/runes, typed-nil interfaces/receivers, error handling, data races and goroutine/timer leaks, `net/http`/`database/sql`/`encoding/json` pitfalls, testing/benchmarking mistakes, and memory alignment/escape analysis.
- **Chapters in `CONTEXT.md`:** `01` (Code & Project Organization) to `11` (Performance & Optimization).
- **Primary Domains in Artesanal Go:** Cross-cutting across sections `00` through `14`, highlighted in *Common Mistakes* and *Bad vs Good* sections.

### Book 07 — *Cloud Native Go* (Matthew A. Titmus)
- **Primary Scope:** The five cloud-native traits (scalability, loose coupling, resilience, manageability, observability), stability patterns (circuit breaker, retry, throttle, debounce, timeout) and concurrency patterns (fan-in, fan-out, future, sharding), Twelve-Factor App principles, hexagonal architecture, dynamic configuration/feature flags, and building a cloud-native Key-Value Store.
- **Chapters in `CONTEXT.md`:** `1` (Five Key Cloud Native Characteristics) to `11` (Observability & Telemetry).
- **Primary Domains in Artesanal Go:** `08-data-systems`, `13-resilience-scalability`, `14-observability`, `15-configuration-deployment`, `projects/cloud-native-kv`.

### Book 08 — *Let's Go* (Alex Edwards)
- **Primary Scope:** Web application development in Go with `net/http`: routing, explicit dependency injection, SQL access and connection pools, XSS-safe HTML templates, composable middleware, form validation, cookie-backed session management, HTTPS/TLS, authentication, CSRF protection, per-request `context`, and `httptest` verification.
- **Chapters in `CONTEXT.md`:** `1` (Web Application Fundamentals) to `14` (Guided Exercises).
- **Primary Domains in Artesanal Go:** `05-testing-quality`, `10-networking-communication`, `11-web-development`, `12-security`, `projects/authentication-service`.

### Book 09 — *Let's Go Further* (Alex Edwards)
- **Primary Scope:** Production JSON REST API engineering in Go: JSON envelopes and strict decoding, input validation, SQL migrations, CRUD with optimistic concurrency control, filtering/sorting/pagination, structured logging, rate limiting, graceful shutdown, background workers with email delivery, activation/authentication tokens, RBAC permissions, CORS, `expvar` metrics, and deployment.
- **Chapters in `CONTEXT.md`:** `1` (REST API Fundamentals) to `18` (Additional Backend Topics).
- **Primary Domains in Artesanal Go:** `10-networking-communication`, `11-web-development`, `12-security`, `14-observability`, `15-configuration-deployment`, `projects/movies-api`, `projects/authentication-service`, `projects/background-email-worker`.

---

## Citation Policy and Local Adaptations

1. Every concept README explicitly cites the supporting book and chapter from `CONTEXT.md`.
2. Whenever Artesanal Go adapts an external technology shown in a book (such as MySQL/PostgreSQL, Serf, Docker/GKE, Caddy, or third-party routers) into a **consumer Go interface + standard-library Fake implementation**, it is explicitly documented as a reproducible pure-Go local adaptation.
