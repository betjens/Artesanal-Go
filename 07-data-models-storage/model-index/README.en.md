# Model and Secondary Index (`model-index`)

> 🌐 **Language / Idioma:** [Español](README.md) | **English**

## 1. Definition and Why It Exists

A store indexed solely by its primary key (`ID`) forces an $O(N)$ full scan every time a query filters by another domain attribute (such as `Name` or `Email`). A **secondary index** is a derived auxiliary structure mapping that alternative attribute back to the primary key so reads resolve in expected $O(1)$ (with a hash table) or $O(\log N)$ (with an ordered tree).

## 2. Mental Model and How It Works

In [main.go](main.go), `Catalog` maintains two coupled maps:
- **`byID map[string]Product`:** primary storage (the record's source of truth).
- **`byName map[string]string`:** unique secondary index (`Name -> ID`).
- **Invariant maintenance on writes (`put` and `delete`):**
  1. Validates preconditions (non-empty `ID` and `Name`) and uniqueness (`byName[product.Name]` does not belong to a different `ID`) **before** mutating either map.
  2. If the product already existed and changed its name, deletes the old entry from `byName` first so no orphaned pointers (*stale index entries*) remain.
  3. On `delete` by `ID`, also removes the corresponding entry from `byName`.

## 3. Real-World Use Cases

- **$O(1)$ lookups by alternate natural keys (`byName` / `byEmail`):** authentication services, e-commerce catalogs, and session registries keyed by immutable primary `ID`s that serve constant traffic queried by `email`, URL `slug`, or `api_key_hash`.
- **Pre-mutation `UNIQUE` constraint enforcement:** repository and in-memory state layers rejecting duplicate usernames, SKU codes, or idempotency tokens before partially modifying primary records.
- **Atomic index cleanup across renames and deletes:** multi-index local caches where changing a user's `email` or deleting an account immediately purges the previous secondary index entry so stale pointers never resolve to wrong or deleted records.

## 4. Architectural Thinking and Trade-offs

- **Fundamental indexing trade-off (*DDIA Ch. 04*):** indexes speed up reads, but **slow down every write** (inserts, updates, and deletes) and consume extra memory/storage space.
- **Cross-structure consistency:** if an update fails halfway through or lacks concurrent synchronization, the secondary index diverges from the primary table and returns false positives or false negatives.
- **Local boundary:** `Catalog` includes neither `sync.RWMutex` nor persistence; if shared across goroutines, every composite mutation touching both maps must run under the same exclusive lock.

## 5. Bad vs Good

```go
// BAD: overwriting the primary record on rename without cleaning up the old key in the index.
func (c *Catalog) putBad(p Product) {
    c.byID[p.ID] = p
    c.byName[p.Name] = p.ID // The previous name still points to p.ID in c.byName (corrupted index).
}

// GOOD: validate uniqueness first and purge the previous secondary key if it changed.
if previous, found := catalog.byID[product.ID]; found && previous.Name != product.Name {
    delete(catalog.byName, previous.Name)
}
catalog.byID[product.ID] = product
catalog.byName[product.Name] = product.ID
```

### Common Mistakes
- Creating secondary indexes "just in case" on fields never filtered in critical queries.
- Forgetting to delete the secondary index entry during `delete(id)`.

## 6. When to Use / When to Avoid

- **Use it:** when your workload performs frequent reads by a non-primary-key attribute across medium or large collections.
- **Avoid it:** in *write-heavy* workloads where queries on secondary attributes are rare.

## 7. Execution and Tests

From the repository root:

```powershell
go run ./07-data-models-storage/model-index
go test -v -cover ./07-data-models-storage/model-index
```

Expected output:

```text
product: coffee (500 cents)
```

## 8. Related Topics and Bibliographic References

- **Next step:** [Append-Only JSON Log](../append-log/README.en.md) and [Transaction Simulation](../../08-data-systems/transaction-simulation/README.en.md).
- **Reference books ([catalog](../../references/books.en.md)):**
  - **Book 05 — *Designing Data-Intensive Applications***: Ch. 03 (*Data Models*) and Ch. 04 (*Indexing fundamentals, Secondary indexes*).
