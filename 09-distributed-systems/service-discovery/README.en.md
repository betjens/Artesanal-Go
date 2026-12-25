# Service Discovery and Round-Robin (`service-discovery`)

> 🌐 **Language / Idioma:** [Español](README.md) | **English**

## 1. Definition and Why It Exists

In dynamic environments, instance IP addresses and ports change continuously due to scaling, deployments, or restarts; hardcoding fixed addresses into clients breaks communication. A **service discovery registry** maintains the live set of available destinations and allows a load-balancing selector (here **round-robin**) to distribute requests evenly across them.

## 2. Mental Model and How It Works

In [main.go](main.go), `Registry` implements a concurrency-safe (`sync.Mutex`) local catalog that also serves as an **in-memory fake** for external discovery systems (such as Serf, Consul, or DNS SRV):
- **`Register(endpoint)`:** rejects empty strings and inserts the destination **idempotently** (registering the same endpoint twice neither duplicates it nor skews its rotation weight).
- **`Next()`:** picks `endpoints[next]` and advances the circular cursor `(next + 1) % len(endpoints)`.
- **`Remove(endpoint)`:** deletes the destination and **adjusts the `next` index** when the removed item lay before the cursor or at the end of the slice, preventing skipped servers or `index out of range` panics.

## 3. Real-World Use Cases

- **Idempotent registration of ephemeral instances (`Register`):** autoscaled containers or worker pods announcing their `host:port` at startup or during heartbeat renewals without duplicating entries or skewing traffic weights on retries.
- **Client-side round-robin routing (`Next`):** local endpoint selectors inside internal HTTP or gRPC SDKs distributing homogeneous requests evenly across symmetric replicas without an extra proxy hop.
- **Live instance eviction and deterministic test fakes (`Remove`):** hot-removing pods that fail health probes or enter rolling deployments while safely adjusting the circular cursor, as well as acting as an in-memory fake for unit-testing failover logic without external Consul or DNS daemons.

## 4. Architectural Thinking, Boundaries, and Trade-offs

- **Registration != Health:** appearing in a registry list only indicates that an instance existed at some point. In production, discovery must be paired with ***lease*/TTL expiration**, **active *health checks***, and **failover/circuit breaking** (see [Resilient API](../../13-resilience-scalability/resilient-api/README.en.md)).
- **Limitations of pure Round-Robin:** assumes every instance has equal capacity and every request costs the same. If a heavy query slows down `service-b`, round-robin keeps sending it 50% of traffic (unlike *least-loaded* or *EWMA latency* strategies).

## 5. Bad vs Good

```go
// BAD: deleting an element from the slice without adjusting the `next` cursor
// triggers a panic when `next == len(endpoints)` or skips the next destination's turn.
registry.endpoints = append(registry.endpoints[:i], registry.endpoints[i+1:]...)

// GOOD: adjust `next` when shrinking the slice under the same mutex.
if index < registry.next {
    registry.next--
}
if registry.next >= len(registry.endpoints) {
    registry.next = 0
}
```

### Common Mistakes
- Accidentally allowing duplicate registrations of the same endpoint, unintentionally giving it twice the traffic.
- Concurrently reading and mutating the endpoints slice across updater and request goroutines without a mutex.

## 6. When to Use / When to Avoid

- **Use it:** when per-request workloads are homogeneous, instances are symmetric, and you need simple, predictable in-memory distribution.
- **Avoid it:** when requests have wildly uneven costs or instances have heterogeneous capacities without weights or latency metrics.

## 7. Execution and Tests

From the repository root:

```powershell
go run ./09-distributed-systems/service-discovery
go test -v -cover ./09-distributed-systems/service-discovery
```

Expected output:

```text
route: service-a
route: service-b
route: service-a
```

## 8. Related Topics and Bibliographic References

- **Related to:** [Quorum](../quorum/README.en.md) and [Resilient API (failover and circuit breaker)](../../13-resilience-scalability/resilient-api/README.en.md).
- **Reference books ([catalog](../../references/books.en.md)):**
  - **Book 03 — *Distributed Services with Go***: Ch. 07 (*Service Discovery: registration & lookup*) and Ch. 09 (*Load Balancing: client-side load balancing & round-robin pickers*).
  - **Book 07 — *Cloud Native Go***: Ch. 8 and Ch. 9 (*Service redundancy & routing*).
