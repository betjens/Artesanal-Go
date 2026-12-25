# Distributed Log

> 🌐 **Language / Idioma:** [Español](README.md) | **English**

## Scope and Requirements

**Disk-backed segmented Commit Log** service exposed over **mutual-TLS (mTLS) HTTPS with ACL authorization** bound to verified X.509 client identities (`Subject.CommonName`). It combines append-only length-prefixed binary storage, fixed-width 12-byte offset index files, and cryptographic separation between transport authentication and per-operation authorization.

- **Requirements:** Go 1.27 (`module artesanal-go`). 100% standard library (`crypto/tls`, `crypto/x509`, `crypto/ecdsa`, `encoding/binary`, `os`, `net/http`), zero external dependencies, and zero static private keys committed to version control.

## Architecture

```text
X.509 Client (writer-client / reader-client)
   │  Mutual TLS 1.3 Handshake (ClientAuth: RequireAndVerifyClientCert)
   ▼
HTTPS API + ACL Authorizer (api.go)
   ├─► POST /records         ──► requires ACL "produce" ──► 201 {"offset": N}
   └─► GET  /records/{offset}──► requires ACL "consume" ──► 200 {"offset": N, "record": "..."}
          │
          ▼
SegmentedLog Engine (log_store.go)
   ├─► 00000000000000000000.store (8B big-endian uint64 length prefix + payload)
   ├─► 00000000000000000000.index (fixed 12B entries: uint32 relOffset + uint64 storePos)
   └─► Automatic rotation at maxSegmentBytes + O(log S) segment search + O(1) ReadAt lookup
```

## Design Decisions

1. **Separated `.store` and fixed-width 12-byte `.index`:** writing variable-length records to `.store` prefixed by an 8-byte big-endian size keeps appends sequential, while `.index` maps `relative_offset * 12` directly to the exact byte offset in `.store` via `os.File.ReadAt`, achieving $O(1)$ intra-segment lookups without scanning data files.
2. **Automatic segment rotation and disk recovery:** once `maxSegmentBytes` is reached, `SegmentedLog` rolls over to a new `<nextOffset>.store` / `<nextOffset>.index` pair. Reopening an existing directory via `OpenSegmentedLog` reconstructs all persisted segments and indexes in order.
3. **In-memory ephemeral PKI (`GenerateEphemeralPKI`):** root CA, server (`SAN: localhost, 127.0.0.1`), and client (`writer-client`, `reader-client`) certificates are generated dynamically in memory using `ECDSA P-256`, avoiding committed secrets or expiring static certificates.
4. **Deny-by-default ACL policy:** CA signature verifies peer identity during the TLS handshake, while the `ACL` table governs authorization (`writer-client` holds `produce` + `consume`; `reader-client` holds `consume` only and receives `403 Forbidden` on write attempts).

## Combined Concepts

- [Segmented Commit Log with Binary Index](../../07-data-models-storage/segmented-commit-log/README.en.md)
- [TLS Transport Security and X.509 Verification](../../10-networking-communication/tls/README.en.md)
- [mTLS Authentication and CommonName ACL Authorization](../../10-networking-communication/mtls-acl-authz/README.en.md)
- [HTTP API and Strict JSON Decoding](../../10-networking-communication/http-json/README.en.md)

## Real-World Use Cases

- **Regulatory audit trails and Event Sourcing (`.store` + 12B `.index`):** persisting immutable sequences of financial or security events across rotating disk segments with $O(1)$ random-access reads by offset.
- **Zero-Trust multi-tenant event buses (mTLS 1.3 + X.509 `CommonName` ACLs):** cryptographically enforcing that producer services (`produce`) and analytics readers (`consume`) can invoke only the operations permitted for their verified client certificate.
- **Embedded durable queues without external Kafka clusters:** high-throughput sequential disk storage for telemetry collectors, CDC relays, or local message brokers.

## Running Locally

### Self-Contained Local Demo (Default)

From the repository root:

```powershell
go run ./projects/distributed-log
```

Creates a clean temp directory, generates ephemeral CA and mTLS certificates in memory, starts an `http.Server` with mutual TLS 1.3 and defensive timeouts (`ReadHeaderTimeout: 5s`, `ReadTimeout: 10s`, `WriteTimeout: 10s`, `IdleTimeout: 60s`), produces a record as `writer-client`, consumes it as `reader-client`, and cleanly shuts down the server and file handles:

```text
mTLS demo ok: produced_status=201 offset=0 consumed_status=200 record="payment-authorized-tx-1001" segments=1
```

### Persistent Server Mode (`:8093`)

```powershell
$env:DISTLOG_SERVE = "true"
$env:DISTLOG_ADDR = ":8093"
go run ./projects/distributed-log
```

Supports graceful shutdown on `SIGINT`/`SIGTERM` via `signal.NotifyContext`.

## Tests

```powershell
go test -v -race -cover ./projects/distributed-log
```

`distributed_log_test.go` verifies on `t.TempDir()`:
- Automatic multi-segment `.store`/`.index` rotation, full close, and disk reopen asserting $O(1)$ reads across all historical offsets plus `ErrOffsetOutOfRange` on missing offsets.
- Full mTLS HTTPS flow where `writer-client` produces (`201`) and consumes (`200`), `reader-client` gets `403 Forbidden` when producing and `200 OK` when consuming (`404` on non-existent offset), and unauthenticated clients fail the TLS handshake.

## Observability and Security

- **Mandatory TLS 1.3 with `tls.RequireAndVerifyClientCert`:** no HTTP request reaches the mux without an X.509 chain verified against `ClientCAs`.
- **Resource bounds:** `http.MaxBytesReader` caps incoming records at 64 KiB, `DisallowUnknownFields()` enforces schema strictness, and `http.Server` applies all four defensive timeouts.
- **Restrictive file modes:** `.store` and `.index` files use `0600` permissions inside `0700` directories.

## Explicit Local/Fake Boundaries

- Manages single-node segmented disk storage and mTLS access control; multi-node Raft log replication and time-based segment retention/compaction are omitted.
- Uses portable `os.File.WriteAt`/`ReadAt` rather than OS-specific `mmap` calls so the package compiles cleanly across Windows, Linux, and macOS without `syscall` or `unsafe`.
- Ephemeral in-memory PKI is strictly for learning and testing; production systems provision certificates from a dedicated CA/PKI manager with rotation and revocation.

## Bibliography

See the [Bibliographic catalog](../../references/books.en.md):
- **Book 03 — *Distributed Services with Go* (Travis Jeffery):** Ch. 1 (*JSON over HTTP Log*), Ch. 3 (*Write a Log Package: Segments & Index*), and Ch. 4 (*Secure Your Services: TLS, mTLS & ACLs*).
- **Book 05 — *Designing Data-Intensive Applications* (Martin Kleppmann):** Ch. 03 (*Storage & Retrieval: Append-Only Logs & Indexes*).
- **Book 08 — *Let's Go* (Alex Edwards):** Ch. 9 & Ch. 10 (*TLS Configuration & Authentication*).
