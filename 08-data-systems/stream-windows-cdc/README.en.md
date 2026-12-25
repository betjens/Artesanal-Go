# Stream Windows (Event Time), CDC, End-to-End Correctness, and Governance (`stream-windows-cdc`)

> 🌐 **Language / Idioma:** [Español](README.md) | **English**

## 1. Definition and Why It Exists

Extending [batch-stream](../batch-stream/README.en.md), a production derived-stream system (**Book 05 — *DDIA*, Ch. 12, 13, and 14**) must solve four problems that arise as soon as networks, offline devices, multiple data stores, and personal data enter the picture:
1. **Change Data Capture (CDC):** keeping secondary indexes, caches, and analytical views synchronized by capturing an ordered stream of changes from the primary system of record instead of performing error-prone dual writes.
2. **Event Time vs Processing Time:** if a mobile device lost signal or a worker restarted for 3 minutes, bucketing by local arrival clock (*processing time*) falsifies metrics by creating artificial spikes.
3. **End-to-End Correctness (Idempotency):** because networks retry deliveries (*at-least-once*), the consumer must deduplicate by unique `EventID`.
4. **Ethics, consent, and deletion propagation (*DDIA Ch. 14*):** derived data carries privacy responsibilities as well (explicit consent and effective erasure when a user revokes consent or deletes their account).

## 2. Mental Model and How It Works

In [main.go](main.go):
- **Window assignment by `EventTime`:** `event.EventTime.UTC().Truncate(windowSize)` places an event that occurred at `10:00:40` into the `[10:00, 10:01)` window, even if it arrived at the processor at `10:03:00`.
- **Watermarks (`AdvanceWatermark`):** because events can arrive out of order, a watermark $W$ declares the cutoff threshold past which a historical window is considered closed; any subsequent straggler with `EventTime < W` is explicitly counted in `lateDropped` (or routed to a reconciliation queue).
- **Idempotency (`seenEventIDs`):** processing `"cdc-1"` twice produces the exact same derived state.
- **Governance and erasure in derived views (`ConsentRegistry` and `EraseSubject`):** rejects events from subjects lacking active consent and lets the system reverse/purge a subject's individual contributions from derived state when they exercise their right to erasure.

## 3. Real-World Use Cases

- **Derived-view synchronization via CDC (eliminating *Dual Writes*):** streaming ordered mutations from a PostgreSQL transactional *Outbox* or WAL into search indexes, Redis caches, and OLAP warehouses without cross-store race inconsistencies.
- **`EventTime` windowing and *Watermarks* (`AdvanceWatermark`):** per-minute SaaS usage metering, intermittently connected mobile/IoT fleet telemetry, and contractual SLA rollups bucketing delayed events into their true occurrence window while explicitly accounting for stragglers (`lateDropped`).
- **End-to-end `EventID` idempotency (`seenEventIDs`):** *at-least-once* broker consumers (Kafka, RabbitMQ, SQS) deduplicating redeliveries after network timeouts or consumer rebalances so events are never double-billed or double-counted.
- **Consent enforcement and right-to-erasure propagation (`ConsentRegistry`, `EraseSubject`):** GDPR/CCPA-compliant analytics pipelines rejecting unconsented tracking events at ingestion and purging/reversing a deleted subject's contributions across downstream materialized views.

## 4. Architectural Thinking, Boundaries, and Trade-offs

- **The *Dual Writes* anti-pattern (*DDIA Ch. 12*):** when an application writes directly to a DB first and then to a cache/index via two separate HTTP/TCP calls, two concurrent requests can arrive in order `A -> B` at the DB and in order `B -> A` at the index, leaving the two stores permanently inconsistent. Deriving everything from a single ordered CDC log eliminates that race.
- **Retaining `seenEventIDs` in production:** infinite streams do not keep an unbounded `map` in RAM; instead they store keys with a TTL exceeding the maximum retry window, or record the last monotonically committed offset per partition.

## 5. Bad vs Good

```go
// BAD 1: bucketing business windows with `time.Now()` when the worker receives the message
// (a 5-minute consumer restart piles all backlogged events into a single bogus minute!).

// BAD 2: deleting a user only from the primary `users` table while forgetting CDC logs, caches, and derived views.

// GOOD: always truncate on `event.EventTime`, deduplicate by `EventID`, and design end-to-end erasure/minimization.
```

### Common Mistakes
- Relying solely on local transactions or TCP and assuming duplicates can never happen when a client retries after a network timeout (*end-to-end argument*).
- Collecting identifiable telemetry "just in case it proves useful someday" without consent or an expiration policy (*data as a liability, DDIA Ch. 14*).

## 6. When to Use / When to Avoid

- **Use *Event-Time + Watermarks*:** whenever measuring real-world temporal phenomena or events originating outside the consumer process.
- **Use *Processing-Time*:** solely for internal health metrics of the consuming machine itself (e.g., "messages processed by this pod over the last second").

## 7. Execution and Tests

From the repository root:

```powershell
go run ./08-data-systems/stream-windows-cdc
go test -v -cover ./08-data-systems/stream-windows-cdc
```

Expected output:

```text
window-10:00=500
```

## 8. Related Topics and Bibliographic References

- **Prerequisite:** [Batch and Stream Processing](../batch-stream/README.en.md) and [Segmented Commit Log](../../07-data-models-storage/segmented-commit-log/README.en.md).
- **Next step:** [Resilient API (`Idempotency-Key`)](../../13-resilience-scalability/resilient-api/README.en.md).
- **Reference books ([catalog](../../references/books.en.md)):**
  - **Book 05 — *Designing Data-Intensive Applications***: Ch. 12 (*Change Data Capture, Reasoning About Time: Event time vs processing time, Straggler events*), Ch. 13 (*End-to-End Argument for Databases, Unbundling databases*), and Ch. 14 (*Data Ethics & Governance: privacy, consent, tracking & data deletion*).
