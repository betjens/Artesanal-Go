# 13 — Resilience and Scalability (`13-resilience-scalability`)

> 🌐 **Language / Idioma:** [Español](README.md) | **English**

## Pedagogical Goal

Design reliable Go services in unstable environments by combining client-side and server-side stability patterns (**idempotency, retry with exponential backoff, circuit breaker, failover, throttle, debounce, and load shedding**), operational separation between **`/livez` and `/readyz` probes**, and structural decoupling through **Hexagonal Architecture (Ports & Adapters)**.

## Concepts and Recommended Order

| Order | Concept | Level | Status |
|---|---|---|---|
| 1 | [Resilient API: Idempotency, Retry, Circuit Breaker, and Failover (`resilient-api`)](resilient-api/README.en.md) | Deep Dive | Implemented and tested |
| 2 | [Throttle, Debounce, Load Shedding, and Liveness vs Readiness (`throttle-debounce-shedding`)](throttle-debounce-shedding/README.en.md) | Deep Dive / Advanced | Implemented and tested |
| 3 | [Loose Coupling and Hexagonal Architecture (`hexagonal-service`)](hexagonal-service/README.en.md) | Advanced | Implemented and tested |

## Prerequisites

- [01 — Interfaces](../01-go-language/interfaces/README.en.md), [04 — Concurrency](../04-concurrency/README.en.md), and [11 — Web Development](../11-web-development/README.en.md).

## Real-World Use Cases

- **Idempotent financial mutations and upstream fault containment (`resilient-api`):** payment and order-creation services deduplicating client retries via `Idempotency-Key`, retrying transient network blips with cancellable exponential backoff, tripping a `circuitBreaker` on degraded vendors, and executing sequential `failover` across healthy replicas.
- **Overload protection and safe Kubernetes health probes (`throttle-debounce-shedding`):** high-traffic services enforcing call budgets with `throttle`, collapsing bursty reload events with `debounce`, shedding excess concurrency in microseconds (`503` + `Retry-After`), and separating `/livez` from `/readyz` to prevent cluster-wide pod-restart storms.
- **Domain-core isolation via Ports and Adapters (`hexagonal-service`):** core ordering or billing engines decoupled from `net/http`, SQL, and third-party payment SDKs so the exact same use cases run over HTTP, gRPC, or CLI and test in memory against deterministic fakes.

## Architectural Thinking

Resilience demands symmetry between caller and callee:
1. The client bounds attempts (`retry` + `circuitBreaker` + `throttle`) while honoring `context.Context`.
2. The server guarantees idempotency, protects itself with bounded *load shedding*, and reports accurate health by distinguishing process liveness (`/livez`) from dependency readiness (`/readyz`).

## Running and Testing

From the repository root:

```powershell
go test -v -cover ./13-resilience-scalability/...
```

## External Dependencies and Fakes

- **External dependencies:** None (100% standard library, explicit clocks without `time.Sleep`, and fake adapters `MemoryOrderRepository` / `FakePaymentCharger`).

## Related Sections and References

- Related to: [04 — Concurrency at Scale](../04-concurrency/concurrency-at-scale/README.en.md), [09 — Client-Side Load Balancing](../09-distributed-systems/client-load-balancer/README.en.md), and [15 — Configuration and Deployment](../15-configuration-deployment/README.en.md).
- **Bibliography:** [Book 07 — *Cloud Native Go*](../references/books.en.md) (Ch. 1, 4, 5, 7, 8, and 9); [Book 02 — *Concurrency in Go*](../references/books.en.md) (Ch. 07); [Book 05 — *Designing Data-Intensive Applications*](../references/books.en.md) (Ch. 08 and 09).
