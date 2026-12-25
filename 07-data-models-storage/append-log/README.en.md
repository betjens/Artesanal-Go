# Append-Only JSON Log (`append-log`)

> 🌐 **Language / Idioma:** [Español](README.md) | **English**

## 1. Definition and Why It Exists

An **append-only log** is the simplest and most foundational persistence structure in storage systems: instead of overwriting records *in-place*, every event or change is appended sequentially to the end of a file. This pattern underpins relational database *Write-Ahead Logs* (WAL), LSM-Tree engines, and distributed event brokers.

## 2. Mental Model and How It Works

In [main.go](main.go):
- **Sequential write (`appendRecord`):** opens the file with `os.O_APPEND|os.O_CREATE|os.O_WRONLY` and encodes a newline-terminated JSON object (JSON Lines / `.jsonl` format), explicitly checking both the serialization error and the `file.Close()` error.
- **Replay reconstruction (`readRecords`):** scans the file from offset 0 with `bufio.Scanner` and decodes each line in strict chronological order to rebuild the sequence.

## 3. Real-World Use Cases

- **Immutable compliance audit trails (`os.O_APPEND`):** chronological recording of privileged admin actions, permission changes, or ledger events where historical records are never overwritten *in-place*.
- **Crash-recovery state replay (*WAL replay*):** deterministically rebuilding in-memory projections, local job queues, or rate-limit state on daemon startup by scanning `.jsonl` records sequentially from offset `0`.
- **Offline edge spooling with verified `Close()` flush:** edge agents and CLI tools buffering outbound events locally during network outages while checking both JSON encoding and `file.Close()` flush errors before acknowledging writes.

## 4. Architectural Thinking, Boundaries, and Trade-offs

- **Strengths:** fast sequential writes, complete event history, and conceptual simplicity.
- **Explicit boundaries of this example vs a production database:**
  1. **No power-loss durability (`fsync`):** `file.Close()` flushes user-space buffers to the kernel, but without `file.Sync()` the OS may hold dirty pages in volatile page cache.
  2. **No multi-process / multi-goroutine concurrency:** simultaneous writers require mutual exclusion (`sync.Mutex` / file lock) plus length-prefixed framing and checksums (CRC) to detect torn mid-line writes.
  3. **$O(N)$ reads and unbounded growth:** without an offset index, segment rotation, or *log compaction*, disk usage and startup replay time grow indefinitely (addressed in [segmented-commit-log](../segmented-commit-log/README.en.md) and [lsm-vs-btree](../lsm-vs-btree/README.en.md)).

## 5. Bad vs Good

```go
// BAD: ignoring the file.Close() error when writing via defer file.Close().
func appendBad(path string, r Record) error {
    f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
    if err != nil {
        return err
    }
    defer f.Close() // On writes, Close() can fail while flushing buffers and the error is lost.
    return json.NewEncoder(f).Encode(r)
}

// GOOD: capture both the write error and the close error.
encodeErr := json.NewEncoder(file).Encode(record)
closeErr := file.Close()
if encodeErr != nil {
    return encodeErr
}
return closeErr
```

### Common Mistakes
- Mistaking a `.jsonl` file without `Sync()` or checksums for crash-safe ACID storage.
- Reading huge lines with a default `bufio.Scanner` (initial 64 KB per-token limit) without configuring `scanner.Buffer` when records may exceed that size.

## 6. When to Use / When to Avoid

- **Use it:** to understand the core of a commit log or persist small, auditable sequences in local tools.
- **Avoid it:** when you need fast point lookups without loading the entire history (combine it with an in-memory index like [model-index](../model-index/README.en.md) or a binary offset index).

## 7. Execution and Tests

From the repository root:

```powershell
go run ./07-data-models-storage/append-log
go test -v -cover ./07-data-models-storage/append-log
```

Expected output:

```text
records: 2
```

*(Both `main` and the tests use temporary files that are cleaned up automatically without leaving artifacts in the repository).*

## 8. Related Topics and Bibliographic References

- **Related to:** [Model and Secondary Index](../model-index/README.en.md) and [Transaction Simulation](../../08-data-systems/transaction-simulation/README.en.md).
- **Reference books ([catalog](../../references/books.en.md)):**
  - **Book 03 — *Distributed Services with Go***: Ch. 03 (*Logs & Storage*: commit logs, append-only logs, persistence).
  - **Book 05 — *Designing Data-Intensive Applications***: Ch. 04 (*Log-structured storage*).
  - **Book 06 — *100 Go Mistakes***: Ch. 06 and Ch. 09 (*Deferred error handling / Resource cleanup on Close*).
  - **Book 07 — *Cloud Native Go***: Ch. 5 (*Transaction logs & File-based persistence*).
