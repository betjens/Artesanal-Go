# Client-Side Load Balancing and Role/Load-Aware Pickers (`client-load-balancer`)

> 🌐 **Language / Idioma:** [Español](README.md) | **English**

## 1. Definition and Why It Exists

The plain round-robin selector in [service-discovery](../service-discovery/README.en.md) treats every server and request as identical. In consensus-replicated systems like Raft (**Book 03 — *Distributed Services with Go*, Ch. 09**), nodes are **asymmetric**: only the **Leader** may accept writes, whereas **Followers** can offload reads. Furthermore, some queries take longer than others. A **client-side load balancer equipped with a topology-, health-, and *Least-In-Flight*-aware *picker*** eliminates unnecessary intermediate network hops.

## 2. Mental Model and How It Works

In [main.go](main.go), `ClientBalancer` separates known topology (`ServerEndpoint{Address, IsLeader, Healthy, InFlight}`) from selection policy (`Pick(op OperationKind)`):
1. **Operation-kind affinity (`OpWrite` vs `OpRead`):**
   - `OpWrite` picks exclusively the `IsLeader && Healthy` node. If the leader goes down before Raft elects a replacement, it fails fast with `ErrNoHealthyTarget` instead of sending futile writes to read-only followers.
   - `OpRead` scans **healthy followers** for the one with the lowest `InFlight` count (breaking ties circularly via `rrCursor`), falling back to the leader only if every follower is unhealthy.
2. **Safe request-lifecycle accounting (`releaseFn`):**
   - `Pick` increments `InFlight` upon target assignment and returns a `sync.Once`-guarded `done()` closure so `defer done()` decrements `InFlight` exactly once.

## 3. Real-World Use Cases

- **Leader-write vs follower-read routing (`OpWrite` vs `OpRead`):** internal clients for Raft/etcd-backed stores or event brokers that route mutations (`Produce`) straight to the primary leader —failing fast with `ErrNoHealthyTarget` during re-election— while offloading read queries (`Consume`) onto healthy follower replicas with automatic leader fallback.
- ***Least-In-Flight* selection under uneven query latency:** custom gRPC pickers (`balancer.Picker`) or internal database HTTP clients that automatically route around a follower stalled on heavy range scans in favor of the healthy replica carrying the fewest active requests.
- **Idempotent in-flight lifecycle accounting (`sync.Once`-guarded `releaseFn`):** per-endpoint concurrency tracking in high-throughput SDKs where retries, context cancellations, or multiple error paths must never drive `InFlight` counters negative or leak capacity slots.

## 4. Architectural Thinking: Client-Side vs Proxy Load Balancing

| Approach | Strengths | Trade-offs |
|---|---|---|
| **Client-side load balancing (`ClientBalancer`)** | Zero extra network hop (*no proxy single point of failure*) and direct semantic awareness of the operation (`Produce` -> Leader, `Consume` -> Follower) | Couples discovery/topology logic into client SDKs |
| **External Load Balancer / Proxy (L4/L7, Nginx/Envoy)** | Thin clients speaking to a single VIP/DNS; ideal for untrusted external clients | Extra network hop, and generic proxies usually lack visibility into which node is the Raft leader for a specific partition |

## 5. Bad vs Good

```go
// BAD 1: round-robin load-balancing writes across the entire Raft cluster
// (2 out of 3 requests fail on followers or incur an extra internal redirect hop).

// BAD 2: forgetting `defer done()` or allowing a double `done()` call to drive `InFlight` negative.

// GOOD: separate OpWrite/OpRead, filter out `!Healthy`, and guard `releaseFn` with `sync.Once`.
```

### Common Mistakes
- Routing reads to followers without checking whether the caller requires linearizable consistency or *Read-Your-Writes* (combine this with the `minLSN` filter covered in [08/async-replication-conflicts](../../08-data-systems/async-replication-conflicts/README.en.md)).

## 6. When to Use / When to Avoid

- **Use it:** for service-to-service communication inside controlled infrastructure with leader-follower topologies or variable per-request latencies.
- **Avoid it:** in public external clients (browsers/mobile apps), which must never learn internal node IP topologies and should enter through an API gateway or reverse proxy ([15 — Nginx](../../15-configuration-deployment/README.en.md)).

## 7. Execution and Tests

From the repository root:

```powershell
go run ./09-distributed-systems/client-load-balancer
go test -v -cover ./09-distributed-systems/client-load-balancer
```

Expected output:

```text
write->node-1:8400 read1->node-2:8400 read2->node-3:8400
```

## 8. Related Topics and Bibliographic References

- **Prerequisite:** [Service Discovery and Round-Robin](../service-discovery/README.en.md) and [Raft Consensus](../raft-consensus-sim/README.en.md).
- **Next step:** [gRPC and Protocol Buffers](../../10-networking-communication/grpc-protobuf/README.en.md) and [Resilient API (failover)](../../13-resilience-scalability/resilient-api/README.en.md).
- **Reference books ([catalog](../../references/books.en.md)):**
  - **Book 03 — *Distributed Services with Go***: Ch. 09 (*Load Balancing: strategies, client-side load balancing, server discovery & pickers routing writes to leader and reads to followers*).
