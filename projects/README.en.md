# Integrated Projects (`projects/`)

> 🌐 **Language / Idioma:** [Español](README.md) | **English**

Complete catalog of the **eight integrated applications** in Artesanal Go. Every project combines multiple concepts from domains `00` through `15` into cohesive systems built with **100% Go 1.27 standard library**, locally verifiable without external infrastructure, arbitrary `time.Sleep` waits, or mutable global state.

---

## Catalog of the 8 Implemented Projects

| # | Project | Port / Mode | Combined Domains & Concepts | Local Fakes / Persistence | Verification Command |
|---|---|---|---|---|---|
| 1 | [Cloud Native Key-Value Store](cloud-native-kv/README.en.md) | `:8085` (`KV_ADDR`) | FNV-1a partitioning + local replica (`08`), optional **JSONL Transaction Log / WAL** (`KV_WAL_PATH`, `07`), constant-time Bearer (`12`), `slog` + `/metrics` (`14`), Docker/K8s (`15`) | Concurrent shards + temp-file WAL + `internal/platformfake` | `go test -cover ./projects/cloud-native-kv` |
| 2 | [Movies REST API](movies-api/README.en.md) | `:8086` (`MOVIES_ADDR`) | REST CRUD + **pointer-based partial `PATCH`**, **Optimistic Concurrency Control (`409 Conflict`)**, search, sorting, pagination, and `X-Total-Count` (`10`, `11`) | `movieStore` interface with versioned `memoryStore` | `go test -cover ./projects/movies-api` |
| 3 | [Authentication Service](authentication-service/README.en.md) | `:8087` (`AUTH_ADDR`) | Signup, PBKDF2-HMAC-SHA256 password hashing, **SHA-256 hashed single-use activation tokens**, revocable opaque sessions, and expiration (`11`, `12`) | Concurrent `authStore` with fake `outbox` and injectable clock | `go test -cover ./projects/authentication-service` |
| 4 | [Background Email Worker](background-email-worker/README.en.md) | `:8088` (`WORKER_ADDR`) | Worker pool (`04`), bounded queue with backpressure (`202` / `503`), **bounded retries + Dead-Letter Queue (`/dead-letters`)**, and graceful drain (`11`, `13`, `14`) | `emailSender` interface with `logSender` and transient/permanent failure fakes | `go test -cover ./projects/background-email-worker` |
| 5 | [Resilient HTTP Client](resilient-http-client/README.en.md) | CLI Demo / Library | Cancellable exponential retry (transient `502`/`503`/`504`/`429` only), **deterministic Circuit Breaker**, `Idempotency-Key`, and W3C `traceparent` propagation (`10`, `13`, `14`) | `httptest` servers with fault injection and injectable clock | `go test -cover ./projects/resilient-http-client` |
| 6 | [Observable Microservice](observable-microservice/README.en.md) | `:8092` (`MICROSERVICE_ADDR`) | **Hexagonal Architecture** (`13`), JSON `log/slog`, Prometheus `/metrics`, `expvar` (`/debug/vars-custom`), W3C span tree (`/traces`), `503` Load Shedding, and `/livez` vs `/readyz` (`13`, `14`) | Fake `InventoryRepository` with `setHealthy` toggle and local span collector | `go test -cover ./projects/observable-microservice` |
| 7 | [Distributed Log](distributed-log/README.en.md) | `:8093` (`DISTLOG_ADDR`) / mTLS Demo | **Binary segmented Commit Log** (`.store` + 12B `.index` with rotation and $O(1)$ lookup, `07`) over **HTTPS mTLS + ACL authorization** (`produce` vs `consume`, `10`, `12`) | Disk segments in `t.TempDir()` + in-memory ephemeral X.509 CA/certs | `go test -cover ./projects/distributed-log` |
| 8 | [Replicated Service](replicated-service/README.en.md) | `:8094` (`REPLICATED_ADDR`) | 3-node cluster with **term-based leader election and quorum (`>= 2/3`)**, post-partition step-down (`09/raft-consensus-sim`), and **client-side picker** (leader writes, *Least-In-Flight* follower reads, `09`) | Deterministic in-memory cluster network with node isolation and failover | `go test -cover ./projects/replicated-service` |

---

## Real-World Use Cases

- **Storage and distributed state (`cloud-native-kv`, `distributed-log`, `replicated-service`):** partitioned internal key-value caches with WAL crash recovery, mTLS-secured audit/event commit logs with X.509 ACL enforcement, and quorum-replicated configuration stores with automatic leader failover.
- **Business REST APIs and identity (`movies-api`, `authentication-service`):** catalog services with filtering, pagination, and optimistic concurrency control against simultaneous edits, paired with user signup, SHA-256 hashed activation tokens, and revocable session lifecycles.
- **Async workers, resilient SDKs, and production operations (`background-email-worker`, `resilient-http-client`, `observable-microservice`):** notification pipelines with `503` backpressure and Dead-Letter Queues, internal HTTP client wrappers hardened with circuit breakers and idempotency keys, and hexagonal microservices instrumented with structured logs, metrics, W3C spans, and load shedding.

## Joint Verification of All 8 Projects

From the repository root:

```powershell
go test -v -cover ./projects/...
```

## Bibliographic References

Each project links in its README both to the reused conceptual units and to the specific chapters in the [nine-book catalog](../references/books.en.md) and [traceability matrix](../references/traceability.en.md).
