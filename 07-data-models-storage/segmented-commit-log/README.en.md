# Segmented Commit Log with Binary Index (`segmented-commit-log`)

> 🌐 **Language / Idioma:** [Español](README.md) | **English**

## 1. Definition and Why It Exists

The basic [append-log](../append-log/README.en.md) example exposes two limitations that prevent scaling it to a production engine like Kafka, Raft, or a real WAL: a single file grows until disk space runs out, and reading record $k$ requires scanning the preceding $k-1$ lines ($O(N)$). Following **Book 03 (*Distributed Services with Go*, Ch. 03)**, a **segmented commit log** splits the log into **bounded segments**, where each segment pairs a data file (`.store`) with a **fixed-width binary index file (`.index`)** for constant-time random reads.

## 2. Mental Model and How It Works

In [main.go](main.go):
1. **Length-prefixed `.store` file:** each record writes `8 bytes` big-endian holding `len(payload)` followed by the raw message bytes (supporting any binary or Protobuf payload without relying on newline delimiters).
2. **12-byte-per-entry `.index` file:** for each record written at byte position `pos` in `.store`, a fixed tuple `(uint32 relativeOffset, uint64 storePos)` is appended to `.index`.
   - To read `offset`, we compute `relIndex = (offset - baseOffset) * 12` and perform a single direct `ReadAt` into `.index` to obtain the exact byte position in `.store` (**zero sequential scanning**).
3. **Automatic segment rotation:** when `active.storeBytes + needed > maxSegmentBytes`, `CommitLog.Append` opens a fresh `<nextOffset>.store` / `<nextOffset>.index` pair. Older segments become immutable (ready for retention policies or compaction), and `Read` locates the target segment via binary search (`sort.Search`) in $O(\log S)$ where $S$ is the segment count.

## 3. Real-World Use Cases

- **Length-prefixed binary `.store` files:** message-broker partitions (Kafka/NATS JetStream style) and consensus replication logs (Raft) persisting arbitrary Protobuf or binary payloads safely without fragile newline delimiters.
- **$O(1)$ random offset lookups via fixed-width 12-byte `.index` files:** lagging consumers and follower replicas resuming playback at their exact committed `offset` / `LSN` with a single `ReadAt` seek rather than scanning gigabytes from byte zero.
- **Automatic segment rotation and $O(\log S)$ segment lookup:** enforcing disk-quota and TTL retention policies instantaneously by unlinking closed, immutable `.store`/`.index` segment pairs without stalling sequential writes to the active segment.

## 4. Architectural Thinking, Boundaries, and Trade-offs

- **Strengths:** combines purely sequential writes on the active segment with $O(1)$ point reads inside a segment and instant reclamation of aged history simply by deleting closed segment files.
- **Explicit boundaries vs production:**
  - High-throughput engines typically memory-map `.index` via `mmap` (avoiding `ReadAt` syscalls per query); here we use standard-library `os.File.ReadAt`/`WriteAt` for maximum cross-platform Windows/Linux portability without `unsafe` or OS-specific syscalls.
  - Strict durability across sudden power loss would add periodic or batched `Sync()` calls plus a per-record CRC32 checksum.

## 5. Bad vs Good

```go
// BAD: looking up an offset by scanning from byte 0 of .store on every request,
// or keeping all history in a single monolithic file impossible to truncate by age.

// GOOD: fixed-size index entries (12 bytes) -> direct offset `(offset - base) * 12` + size-based rotation.
```

### Common Mistakes
- Storing absolute `uint64` offsets instead of relative `uint32` offsets in the index when segments are already bounded (wasting an extra 33% per index entry).
- Failing to close every `.store` and `.index` file descriptor when closing the log (on Windows this prevents removing the temporary directory).

## 6. When to Use / When to Avoid

- **Use it:** when primary access is sequential or indexed by a monotonic offset number.
- **Avoid using it as your sole index** when you need lookups by arbitrary business keys (`"user-42"`): in that case you need a key-value engine such as an [LSM-Tree or B-Tree](../lsm-vs-btree/README.en.md).

## 7. Execution and Tests

From the repository root:

```powershell
go run ./07-data-models-storage/segmented-commit-log
go test -v -cover ./07-data-models-storage/segmented-commit-log
```

Expected output:

```text
segments=3 offset1=order-paid
```

## 8. Related Topics and Bibliographic References

- **Prerequisite:** [Append-Only JSON Log](../append-log/README.en.md).
- **Next step:** [LSM-Tree vs B-Tree](../lsm-vs-btree/README.en.md).
- **Reference books ([catalog](../../references/books.en.md)):**
  - **Book 03 — *Distributed Services with Go***: Ch. 03 (*Logs & Storage: log structure, records, segments, indexing, reading & writing*).
  - **Book 05 — *Designing Data-Intensive Applications***: Ch. 04 (*Log-structured storage & segment compaction*).
