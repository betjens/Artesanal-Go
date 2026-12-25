# Replicated Service

> 🌐 **Language / Idioma:** [Español](README.md) | **English**

## Scope and Requirements

HTTP key-value service backed by a **deterministic 3-node local cluster (`n1`, `n2`, `n3`)** featuring monotonic term-based leader election, majority-quorum log replication (`>= 2 of 3`), partition detection with transparent client/coordinator failover, automatic step-down and log convergence when partitions heal, and *Least-In-Flight* / round-robin read balancing across healthy followers.

- **Requirements:** Go 1.27 (`module artesanal-go`). 100% standard library (`net/http`, `encoding/json`, `sync`), zero external dependencies, zero mutable global variables, and zero wall-clock sleeps in tests.

## Architecture

```text
HTTP API (:8094)
   ├─► GET /cluster/status ──► Snapshot of leader, term, quorum, and per-node state
   ├─► PUT /items/{key}    ──► Write Coordinator -> Active Leader -> AppendEntries (>= 2/3 ACKs)
   │                             └─► If leader is isolated: triggers election (term + 1) in {n2, n3}
   └─► GET /items/{key}    ──► Client Picker (Least-In-Flight + Round-Robin across Followers)
                                 └─► Automatic fallback to Leader if no healthy followers remain
```

## Design Decisions

1. **Strict majority commit (`CommitIndex`):** an entry appended to the leader's log advances `CommitIndex` and updates the materialized `Store` map only after at least `2 of 3` healthy reachable nodes acknowledge `AppendEntries` in the active term. An isolated minority leader cannot commit writes.
2. **Raft-inspired election and uncommitted suffix truncation:** voters grant at most one vote per term and require the candidate's log to be at least as up-to-date (`lastLogTerm`, `lastLogIndex`) as their own. When an isolated former leader reconnects (`ReconnectNode`), it observes the higher term, steps down to `follower`, truncates any uncommitted minority entries, and converges to the new leader's committed log.
3. **Role- and load-aware client picker (*Least-In-Flight*):** mutations route exclusively to the leader, while reads distribute across healthy reachable followers with the lowest in-flight count (breaking ties round-robin) and fall back to the leader only when all followers are unavailable.
4. **Deterministic simulated network without random timers:** the connectivity matrix (`IsolateNode`, `ReconnectNode`, `HealAll`, `SetNodeHealthy`) reproduces network partitions and elections in microseconds with 100% determinism.

## Combined Concepts

- [Majority Quorum Reads and Writes](../../09-distributed-systems/quorum/README.en.md)
- [Deterministic Raft Consensus Simulation (Elections, Terms, and Logs)](../../09-distributed-systems/raft-consensus-sim/README.en.md)
- [Service Discovery and Instance Health](../../09-distributed-systems/service-discovery/README.en.md)
- [Role-Aware Client-Side Load Balancer](../../09-distributed-systems/client-load-balancer/README.en.md)
- [HTTP and JSON API](../../10-networking-communication/http-json/README.en.md)

## Real-World Use Cases

- **Strongly consistent config stores, registries, and lease managers (`>= 2/3` Quorum):** ensuring zero committed-write loss when a node crashes or disconnects, and preventing an isolated minority leader from committing split-brain state.
- **Read-scalable stateful clusters (role-aware Leader / Follower Picker):** routing 100% of mutations to the active leader while spreading read traffic across healthy followers via *Least-In-Flight* selection.
- **Deterministic chaos and network-partition testing in CI:** verifying leader failover, term advancement, and uncommitted suffix truncation (`step-down`) in milliseconds without flaky multi-container sleeps.

## Running Locally

From the repository root:

```powershell
go run ./projects/replicated-service
```

Listens on `:8094` by default (configurable via `REPLICATED_ADDR`) with `ReadHeaderTimeout: 5s`, `ReadTimeout: 10s`, `WriteTimeout: 10s`, `IdleTimeout: 60s`, and graceful shutdown via `signal.NotifyContext`.

Manual walkthrough from another terminal:

```powershell
Invoke-RestMethod -Uri http://localhost:8094/cluster/status
Invoke-RestMethod -Method Put -Uri http://localhost:8094/items/feature-x -ContentType 'application/json' -Body '{"value":"enabled"}'
Invoke-RestMethod -Uri http://localhost:8094/items/feature-x
```

## Tests

```powershell
go test -v -race -cover ./projects/replicated-service
```

`cluster_test.go` verifies:
- Quorum replication across `n1`, `n2`, `n3`, balanced follower reads across `n2` and `n3`, *Least-In-Flight* selection under asymmetric load, and fallback to leader `n1`.
- Write rejection (`ErrQuorumNotReached`) on minority-isolated leader `n1` without polluting `CommittedData`.
- Automatic leader election at `term + 1` inside majority `{n2, n3}`, transparent client failover, and full convergence (`step-down` + orphan entry truncation) once `n1` reconnects.
- Complete HTTP contract (`GET /cluster/status`, `PUT /items/{key}`, `GET /items/{key}`, `404 Not Found`, and `503 Service Unavailable` when quorum is lost) via `httptest`.

## Observability and Security

- **Live topology inspection:** `GET /cluster/status` exposes `leader_id`, `term`, `quorum_size`, `commit_index`, `log_length`, `healthy`, `isolated`, and committed state per replica.
- **HTTP validation and timeouts:** 16 KiB payload cap via `http.MaxBytesReader`, unknown-field rejection via `DisallowUnknownFields()`, and defensive `http.Server` timeouts.

## Explicit Local/Fake Boundaries

- All three nodes (`n1`, `n2`, `n3`) and their network matrix run in memory inside a single Go process to enable deterministic partition and consensus testing without external containers.
- Consensus logs and `VotedFor` are not `fsync`ed to disk, inter-process TCP RPCs are omitted, and log snapshots or dynamic membership reconfiguration are out of scope.
- Follower reads serve committed in-memory state; in an asynchronous multi-machine deployment, strict linearizable reads would additionally require *ReadIndex* or bounded leader leases.

## Bibliography

See the [Bibliographic catalog](../../references/books.en.md):
- **Book 03 — *Distributed Services with Go* (Travis Jeffery):** Ch. 7 (*Server-to-Server Service Discovery*), Ch. 8 (*Coordinate Your Services with Consensus / Raft*), and Ch. 9 (*Discover Servers and Load Balance from the Client*).
- **Book 05 — *Designing Data-Intensive Applications* (Martin Kleppmann):** Ch. 05 (*Replication: Leaders, Followers & Quorums*), Ch. 08 (*The Trouble with Distributed Systems: Network Partitions*), and Ch. 09 (*Consistency and Consensus*).
