<div align="center">
  <img src="./logo.png" alt="Artesanal Go" width="260">
  <h1>Artesanal Go</h1>
  <p><strong>Learn it. Implement it. Understand it. Run it. Reuse it.</strong></p>
  <p>🌐 <strong>Language / Idioma:</strong> <a href="README.md">Español</a> | <strong>English</strong></p>
</div>

Bilingual technical repository and hands-on software/backend engineering guide built with **Go 1.27**. It distills nine foundational books covering the Go language, concurrency, performance engineering, web architecture, cloud-native services, and data-intensive systems into **clear architectural explanations, standalone executable packages, deterministic tests, and integrated systems**.

---

## 1. Purpose and Philosophy

Artesanal Go is organized **by engineering domain rather than by book**. Every unit teaches how to think about, design, implement, test, and operate production-grade software in Go:

- **Go as the sole implementation language:** all domain logic, data structures, concurrency patterns, services, simulations, and tests are written in Go with bilingual **Spanish and English** code comments.
- **Internal mechanics and architectural judgment:** every concept explains what problem it solves, how it works under the hood, when to apply it, when to avoid it, and its engineering trade-offs.
- **100% self-contained local execution:** no core learning path requires cloud accounts, external database servers, container daemons, or third-party credentials.

### Real-World Use Cases

- **Backend team onboarding and Go engineering standards:** executable reference for aligning teams on idiomatic Go 1.27, structured error handling, leak-free concurrency, `context.Context` propagation, deterministic non-flaky tests, and zero-global-state architecture.
- **REST, gRPC, and Cloud-Native microservice blueprints:** pure standard-library reference implementations for authentication/authorization (PBKDF2, JWT, SHA-256 tokens, mTLS + ACL), optimistic concurrency control (`409`), resilience (retries, circuit breakers, load shedding, `/livez` vs `/readyz`), and observability (`slog`, Prometheus, `expvar`, W3C `traceparent`).
- **Performance engineering and storage/distributed internals:** reproducible lab for diagnosing memory/goroutine leaks, cutting heap allocations with the *Three Rs* and `pprof`, and prototyping append-only logs, LSM-Trees, B-Trees, MVCC, replication, and Raft-style consensus.

---

## 2. Requirements and Setup

- **Go `1.27`** (`go 1.27.0` declared in [go.mod](go.mod)).
- **Optional:** `GNU Make` if you want to use the shortcuts in [Makefile](Makefile). Every command runs natively with the standard `go` toolchain on Windows (PowerShell), Linux, and macOS.
- **Note on `-race` (data-race detector):** `go test -race` requires `CGO_ENABLED=1` and a C compiler (`gcc` / Clang; on Windows, Mingw-w64). Race-detector checks run automatically on Linux via [GitHub Actions CI](.github/workflows/ci.yml).

### Optional Initial Configuration

```powershell
# PowerShell (Windows)
Copy-Item .env.example .env
```

```sh
# Bash / Zsh (Linux / macOS)
cp .env.example .env
```

*(Services fall back to safe local defaults when `.env` is absent, except services that explicitly require non-empty secrets such as `TOKEN_SECRET` or `KV_API_KEY`).*

---

## 3. Validation, Testing, and Build Commands

### Cross-Platform Native Commands (Mandatory Checks)

```powershell
# Check formatting, static analysis, and static compilation across all packages
gofmt -l .
go vet ./...
go build -trimpath ./...

# Run the entire test suite and coverage
go test ./...
go test -cover ./...
```

### Additional Commands (Optional by Environment or Goal)

```powershell
# Race detector (requires CGO_ENABLED=1 and a C compiler; enforced in CI)
go test -race ./...

# Benchmarks using Go's modern b.Loop() and allocation reporting (PowerShell & sh)
go test -run '^$' -bench . -benchmem ./05-testing-quality/quality-workflow ./06-performance/...

# Time-bounded fuzzing (2-second example)
go test -run '^$' -fuzz FuzzNormalizeLabel -fuzztime 2s ./05-testing-quality/quality-workflow
```

### `Makefile` Shortcuts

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

## 4. Dependency Policy

1. **Standard-library first:** every domain and project (except the dedicated gRPC/Protobuf unit) relies **exclusively on the Go 1.27 standard library** (`net/http`, `html/template`, `expvar`, `log/slog`, `crypto/tls`, `crypto/pbkdf2`, `crypto/hmac`, `testing`, `net/http/httptest`, `net/http/httputil`, `sync`, `sync/atomic`, `slices`, `maps`).
2. **Strict third-party restriction:** no external web frameworks, routers, ORMs, or non-Google libraries are introduced.
3. **Single audited external exception:** only [10-networking-communication/grpc-protobuf](10-networking-communication/grpc-protobuf/README.en.md) imports the official Google modules `google.golang.org/protobuf v1.36.12` and `google.golang.org/grpc v1.86.0` (whose sole transitive dependencies in [go.mod](go.mod) are `google.golang.org/genproto/googleapis/rpc` and `golang.org/x/{net,sys,text}`, all maintained by Google / The Go Authors), using checked-in Go stubs and in-memory `bufconn` transport so tests run without `protoc` or TCP ports.

---

## 5. Fakes and External-Technology Policy

Whenever a concept interacts with databases, message brokers, email servers, containers, orchestrators, or reverse proxies:

- **Minimal consumer interface:** a small Go interface is defined next to the consumer capturing only the capability required by the domain.
- **In-memory Go Fake:** allows running and testing the full workflow locally and deterministically, honoring `context.Context`, supporting failure injection, and **never relying on arbitrary `time.Sleep` calls** for synchronization.
- **Precise test-double terminology:**
  - **Fake:** working simplified in-memory implementation (e.g., `fakeDB` in `notes-api`, `memoryStore` in `movies-api`, `FakeNginx` built on `httputil.ReverseProxy`).
  - **Stub:** minimal pre-programmed response used to isolate a specific code path.
  - **Mock / Spy:** test double that records interactions to assert call behavior (e.g., `recordingSender` in `background-email-worker`).
  - **Real Service / Emulator:** optional external infrastructure; never blocks the primary learning path and is never conflated with single-process fake guarantees.

---

## 6. Repository Structure and Implementation Status

| Domain / Directory | Technical Focus | Units | Status |
|---|---|---|---|
| [00-foundations](00-foundations/README.en.md) | Environment, modules, `main` package, `embed.FS`, and build tags | `first-program`, `tooling-embed-tags` | Completed & verified |
| [01-go-language](01-go-language/README.en.md) | Control flow, shadowing, `range`, UTF-8/runes, and interfaces | `control-flow`, `strings-runes-utf8`, `interfaces` | Completed & verified |
| [02-data-structures-memory](02-data-structures-memory/README.en.md) | Arrays, slices, capacity leaks, maps, `iota`, and struct embedding | `collections`, `slice-internals-leaks`, `pointers-structs-embedding` | Completed & verified |
| [03-types-functions-errors](03-types-functions-errors/README.en.md) | Custom types, wrapping, Functional Options, `defer`, Generics, and `reflect`/`unsafe` | `typed-errors`, `functions-closures-defer`, `generics`, `reflection-unsafe-notes` | Completed & verified |
| [04-concurrency](04-concurrency/README.en.md) | Memory model, `sync` (`wg.Go`), CSP channels, `or`/`tee`/`bridge`, hedging, and M:P:G | `safe-counter`, `memory-model-hazards`, `sync-primitives`, `worker-pool`, `csp-pipelines-fanout`, `channel-composition`, `concurrency-at-scale`, `scheduler-runtime` | Completed & verified |
| [05-testing-quality](05-testing-quality/README.en.md) | Table-driven tests, `httptest`, fuzzing, benchmarks (`b.Loop`), and quality gates | `quality-workflow`, `http-testing` | Completed & verified |
| [06-performance](06-performance/README.en.md) | Complexity, benchmark pitfalls, *Three Rs* (`sync.Pool`), AoS/SoA, and false sharing | `experiments`, `benchmark-pitfalls`, `three-rs-optimization`, `memory-layout-alignment` | Completed & verified |
| [07-data-models-storage](07-data-models-storage/README.en.md) | Indexes, segmented commit log, LSM vs B-Tree, OLTP/OLAP, and schema evolution | `model-index`, `append-log`, `segmented-commit-log`, `lsm-vs-btree`, `oltp-vs-olap-columnar`, `schema-evolution` | Completed & verified |
| [08-data-systems](08-data-systems/README.en.md) | MVCC/SSI, replication lag/version vectors, consistent hashing, and CDC/Event-Time | `transaction-simulation`, `mvcc-isolation-anomalies`, `partition-replication`, `async-replication-conflicts`, `consistent-hashing-rebalance`, `batch-stream`, `stream-windows-cdc` | Completed & verified |
| [09-distributed-systems](09-distributed-systems/README.en.md) | Service discovery, quorums, logical clocks/fencing, Raft consensus, and pickers | `service-discovery`, `quorum`, `logical-clocks-leases`, `raft-consensus-sim`, `client-load-balancer` | Completed & verified |
| [10-networking-communication](10-networking-communication/README.en.md) | HTTP/JSON, gRPC + Protobuf (`bufconn`), TLS/mTLS, and ACL authorization | `http-json`, `grpc-protobuf`, `tls`, `mtls-acl-authz` | Completed & verified |
| [11-web-development](11-web-development/README.en.md) | SSR `html/template` + CSRF, REST CRUD/`PATCH`, OCC (`409`), SQL migrations, and sessions | `notes-api`, `session-cookie`, `html-templates-forms-csrf` | Completed & verified |
| [12-security](12-security/README.en.md) | PBKDF2, HMAC JWT, RBAC, CORS, rate limiting, and SHA-256 activation/reset tokens | `secure-api`, `token-activation-reset` | Completed & verified |
| [13-resilience-scalability](13-resilience-scalability/README.en.md) | Idempotency, retry, circuit breaker, throttle/debounce, load shedding, `/livez` vs `/readyz`, and Hexagonal | `resilient-api`, `throttle-debounce-shedding`, `hexagonal-service` | Completed & verified |
| [14-observability](14-observability/README.en.md) | JSON `log/slog`, `/metrics`, `expvar`, W3C `traceparent` + local spans, and feature flags | `observable-api`, `tracing-expvar` | Completed & verified |
| [15-configuration-deployment](15-configuration-deployment/README.en.md) | `scratch` Dockerfile, Kubernetes probes, and Nginx verified with local Go fakes | `fake_platform_test.go` | Completed & verified with `internal/platformfake` |
| [projects](projects/README.en.md) | 8 end-to-end integrated systems combining all 16 engineering domains | `cloud-native-kv`, `movies-api`, `authentication-service`, `background-email-worker`, `resilient-http-client`, `observable-microservice`, `distributed-log`, `replicated-service` | 8/8 projects completed & verified |
| [references](references/books.en.md) | Catalog of the 9 books, bibliography traceability matrix, and justified omissions | [books.en.md](references/books.en.md), [traceability.en.md](references/traceability.en.md) | Completed & verified |

### Local Port Map (Collision-Free Manual Execution)

| Default Port | Environment Variable | Executable Package |
|---|---|---|
| `:8080` | `HTTP_ADDR` | `./11-web-development/notes-api` |
| `:8081` | *(fixed local)* | `./11-web-development/session-cookie` |
| `:8082` | *(fixed local)* | `./12-security/secure-api` |
| `:8083` | *(fixed local)* | `./13-resilience-scalability/resilient-api` |
| `:8084` | `OBSERVABILITY_ADDR` | `./14-observability/observable-api` |
| `:8085` | `KV_ADDR` | `./projects/cloud-native-kv` |
| `:8086` | `MOVIES_ADDR` | `./projects/movies-api` |
| `:8087` | `AUTH_ADDR` | `./projects/authentication-service` |
| `:8088` | `WORKER_ADDR` | `./projects/background-email-worker` |
| `:8089` | `HTTP_JSON_ADDR` | `./10-networking-communication/http-json` |
| `:8090` | `HTTP_TEST_ADDR` | `./05-testing-quality/http-testing` |
| `:8091` | *(fixed local)* | `./11-web-development/html-templates-forms-csrf` |
| `:8092` | `MICROSERVICE_ADDR` | `./projects/observable-microservice` |
| `:8093` | `DISTLOG_ADDR` (`DISTLOG_SERVE=true`) | `./projects/distributed-log` |
| `:8094` | `REPLICATED_ADDR` | `./projects/replicated-service` |

---

## 7. References and License

- [references/books.en.md](references/books.en.md) and [references/traceability.en.md](references/traceability.en.md): bibliographic catalog, full traceability matrix, and justified omissions log.
- [LICENSE](LICENSE): repository license.
