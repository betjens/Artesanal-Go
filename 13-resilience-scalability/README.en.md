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

## Use Cases

- Protecting financial or order mutations against duplicate retries (`Idempotency-Key`) and containing cascading failures when an upstream provider degrades.
- Fast rejection (`503`) under extreme saturation and preventing cluster-wide restart loops in Kubernetes by separating `/livez` from `/readyz`.
- Isolating the domain core from HTTP, SQL, and external payment gateways.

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
