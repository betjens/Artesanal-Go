# Cloud Native Key-Value Store

> 🌐 **Language / Idioma:** [Español](README.md) | **English**

## Requirements

Go 1.27. Requires zero external packages (100% Go standard library).

## Architecture

An HTTP API protects data routes with a Bearer API key. Storage in [store.go](store.go) maps each key to one of eight partitions using FNV-1a hashing. Every write updates a primary map and a local replica under the partition mutex.

Optionally, when `KV_WAL_PATH` is set (or the store is built via `newStoreWithWAL`), [wal.go](wal.go) maintains an **append-only Transaction Log / Write-Ahead Log (WAL)** in JSON Lines (`.jsonl`) format for `put` and `delete` operations. At startup, the service replays the file sequentially to rebuild both `primary` and `replica`, and persists every new mutation with `file.Sync()` before mutating in-memory maps and replying to the client. When `KV_WAL_PATH` is empty, the store runs purely in memory.

```text
Client --Bearer--> HTTP API --> partition(key) --> optional JSONL WAL (fsync)
                                              \-> primary + local replica
```

This project combines [append-only log](../../07-data-models-storage/append-log/README.en.md), [partitioning and replication](../../08-data-systems/partition-replication/README.en.md), [HTTP and JSON API](../../10-networking-communication/http-json/README.en.md), [security](../../12-security/README.en.md) controls, and health/metrics [observability](../../14-observability/README.en.md).

## Design Decisions

- **Independent partitions:** reduce lock contention across distinct keys while serializing write order in memory and in the WAL per partition.
- **Write-Ahead Log before commit:** if writing or `Sync()`ing the WAL fails, the mutation aborts with an error without desynchronizing in-memory maps.
- **Dual local copies:** mutations write to both `primary` and `replica` (live and during WAL replay) to demonstrate fallback reads if the primary in-memory entry disappears.
- **Security and operations:** API keys are verified in constant time (`subtle.ConstantTimeCompare`), the server sets `ReadHeaderTimeout: 5s`, and `/healthz` and `/metrics` remain public for probes.

## Real-World Use Cases

- **Low-latency feature-flag and metadata store:** FNV-1a hash-sharded in-memory partitions absorb high-concurrency reads and writes without contending on a single global mutex.
- **Lightweight crash-recoverable edge/sidecar state (`KV_WAL_PATH`):** deterministic state reconstruction across container restarts by replaying an `fsync`-backed JSONL Write-Ahead Log.
- **Machine-to-machine internal services:** constant-time Bearer authentication paired with unauthenticated `/healthz` and `/metrics` endpoints ready for Kubernetes probes.

## Running Locally

From the repository root:

```powershell
Copy-Item .env.example .env
go run ./projects/cloud-native-kv
```

Listens on `KV_ADDR` (defaults to `:8085`). `KV_API_KEY` must be at least 32 characters long. To enable WAL persistence, set `KV_WAL_PATH` (for example `KV_WAL_PATH=./tmp/kv.wal.jsonl`).

```powershell
$headers = @{ Authorization = 'Bearer artesanal-go-demo-api-key-change-me-123456789' }
Invoke-RestMethod -Method Put -Uri http://localhost:8085/kv/greeting -Headers $headers -ContentType 'application/json' -Body '{"value":"hello"}'
Invoke-RestMethod -Uri http://localhost:8085/kv/greeting -Headers $headers
curl.exe -X DELETE http://localhost:8085/kv/greeting -H "Authorization: Bearer artesanal-go-demo-api-key-change-me-123456789"
```

`GET /healthz` returns `{"status":"ok"}` and `GET /metrics` exposes Prometheus-style request and error counters.

## Tests

```powershell
go test -v -cover ./projects/cloud-native-kv
```

Tests verify deterministic partition assignment, replica fallback reads, JSONL WAL write/close/reopen including `delete` replay on `t.TempDir()`, corrupt WAL rejection, HTTP CRUD, and Bearer authorization.

## Container and Kubernetes

These manifests are optional deployment artifacts; the core service builds, runs, and tests natively with Go without Docker or Kubernetes installed.

The [Dockerfile](Dockerfile) builds a static binary and runs as an unprivileged user:

```powershell
docker build -f projects/cloud-native-kv/Dockerfile -t artesanal-go/cloud-native-kv:local .
docker run --rm -p 8085:8085 -e KV_API_KEY='artesanal-go-demo-api-key-change-me-123456789' artesanal-go/cloud-native-kv:local
```

The [manifest](kubernetes.yaml) defines Deployment, Service, ConfigMap, and health probes. Create the cluster secret before applying:

```powershell
kubectl create secret generic cloud-native-kv --from-literal=KV_API_KEY='artesanal-go-demo-api-key-change-me-123456789'
kubectl apply -f projects/cloud-native-kv/kubernetes.yaml
```

To verify the Dockerfile, Kubernetes manifest contract, readiness probe, and end-to-end CRUD locally without Docker or Kubernetes:

```powershell
go test ./projects/cloud-native-kv -run TestFakeDeploymentAndCRUD
```

## Limitations

Replicas and partitions live inside a single OS process. While the optional disk WAL recovers state across restarts, it does not implement log compaction/snapshots, per-record CRC checksums against torn mid-line power loss, network replication, distributed consensus, or TLS.

## References

- [Bibliographic catalog](../../references/books.en.md): Book 07 (*Cloud Native Go*, Ch. 5–11), Book 03 (*Distributed Services with Go*, Ch. 03), and Book 05 (*Designing Data-Intensive Applications*, Ch. 03, 06 & 07)
- [Append-only JSON log](../../07-data-models-storage/append-log/README.en.md)
- [Partitioning and replication](../../08-data-systems/partition-replication/README.en.md)
- [HTTP and JSON API](../../10-networking-communication/http-json/README.en.md)
- [Configuration and deployment with fakes](../../15-configuration-deployment/README.en.md)
