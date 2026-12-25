# Encoding and Schema Evolution (`schema-evolution`)

> 🌐 **Language / Idioma:** [Español](README.md) | **English**

## 1. Definition and Why It Exists

In any long-lived system, *rolling upgrades* cause instances running old code (**V1**) and instances running new code (**V2**) to coexist while reading and writing to the same database or message queue. According to **Book 05 (*Designing Data-Intensive Applications*, Ch. 05)**, evolving without downtime requires maintaining two symmetric properties:
- **Backward Compatibility:** newer code (`V2`) can read data written by older code (`V1`).
- **Forward Compatibility:** older code (`V1`) can read data written by newer code (`V2`) without crashing or destroying future fields.

## 2. Mental Model and How It Works

In [main.go](main.go):
1. **Backward Compatibility (`DecodeAsV2`):** `OrderEventV2` adds the optional `Currency` field. When reading a historical `V1` record where `"currency"` is absent, it assigns a deterministic default (`"USD"`).
2. **Forward Compatibility and the *Read-Modify-Write* Trap (`DecodeAsV1PreservingUnknown` / `EncodeV1PreservingUnknown`):**
   - By default `json.Unmarshal` ignores unknown fields (unlike external user-input validation boundaries using `DisallowUnknownFields`). That lets `V1` read a `V2` message without failing.
   - **The hidden danger (*DDIA Ch. 05 — Dataflow through databases*):** if an older `V1` node reads a `V2` record from the database into its `OrderEventV1` struct, updates `AmountCents`, and writes the row back by serializing only `OrderEventV1`, **it silently wipes out the `"currency"` field written by `V2`!**
   - Capturing unknown fields in `map[string]json.RawMessage` and re-injecting them on serialization preserves future attributes intact.

## 3. Real-World Use Cases

- **Backward compatibility (`V2` reading historical `V1` data):** billing and audit consumers replaying months-old events from a commit log or data lake while applying deterministic defaults (`Currency = "USD"`) whenever newly introduced fields are absent.
- **Forward compatibility during *rolling upgrades* (`V1` tolerating `V2` data):** zero-downtime Kubernetes rollouts and slow-upgrading mobile clients continuing to consume payloads emitted by newly deployed `V2` pods without crashing on `DisallowUnknownFields`.
- **Unknown-field preservation across *Read-Modify-Write* cycles (`json.RawMessage`):** older `V1` workers loading a `V2`-authored document, updating one field, and writing it back with unrecognized fields intact instead of silently wiping out newer attributes.

## 4. Architectural Thinking: External Boundary vs Internal Storage

Notice the deliberate design contrast in this repository:
- **At an external user-input HTTP boundary ([notes-api](../../11-web-development/notes-api/README.en.md)):** we enable `DisallowUnknownFields()` to immediately alert clients if they misspelled `"titel"` instead of `"title"`.
- **In inter-service messages or evolving persisted records (`schema-evolution` / [grpc-protobuf](../../10-networking-communication/grpc-protobuf/README.en.md)):** we do **NOT** enable `DisallowUnknownFields()`, because doing so would block deploying a `V2` producer with a new field before upgrading every `V1` consumer.

## 5. Bad vs Good

```go
// BAD 1: enabling DisallowUnknownFields() in a Kafka/broker event consumer:
// the moment a producer adds a new optional field in V2, every V1 consumer crashes!

// BAD 2: changing an existing field's type (`"amount": 1500` -> `"amount": "15.00"`) or renaming it without transition.

// GOOD: add only optional fields with clear defaults and preserve unknown fields when rewriting records.
```

### Common Mistakes
- Adding a new field as mandatory `REQUIRED` with no default value and deploying readers/writers simultaneously.
- Using language-specific binary formats (Go's `encoding/gob`, Python's `pickle`, Java Serialization) for data that must live for years or be read by other services.

## 6. When to Use / When to Avoid

- **Apply compatible evolution rules:** across every database schema, queue event, `.proto` file, and public JSON contract.
- **When a breaking change is unavoidable:** publish an explicit new endpoint or topic version (`/v2/orders` or `hello.v2`) while maintaining a dual-migration window.

## 7. Execution and Tests

From the repository root:

```powershell
go run ./07-data-models-storage/schema-evolution
go test -v -cover ./07-data-models-storage/schema-evolution
```

Expected output:

```text
backward-currency=USD forward-preserved-currency=MXN
```

*(In `main`, the second case uses `"EUR"`, printing `backward-currency=USD forward-preserved-currency=EUR`).*

## 8. Related Topics and Bibliographic References

- **Related to:** [gRPC and Protocol Buffers](../../10-networking-communication/grpc-protobuf/README.en.md) and [Append-Only JSON Log](../append-log/README.en.md).
- **Reference books ([catalog](../../references/books.en.md)):**
  - **Book 05 — *Designing Data-Intensive Applications***: Ch. 05 (*Data Encoding & Evolution: backward & forward compatibility, dataflow through databases and services*).
  - **Book 03 — *Distributed Services with Go***: Ch. 02 (*Schema-based communication*).
