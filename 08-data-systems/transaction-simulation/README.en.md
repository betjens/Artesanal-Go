# Transaction Simulation (`transaction-simulation`)

> 🌐 **Language / Idioma:** [Español](README.md) | **English**

## 1. Definition and Why It Exists

A **transaction** groups multiple reads and writes into a single logical unit of work so that, in the face of intermediate errors or crashes, the system never ends up in a partially mutated state (for instance, debiting money from `alice` without crediting `bob`). This unit illustrates the **atomicity (*all-or-nothing*)** invariant in memory and shows how it maps to Go's real `database/sql` `sql.Tx` contract.

## 2. Mental Model and How It Works

In [main.go](main.go), `transfer(balances, from, to, amount)`:
1. **Complete upfront validation before side effects:** verifies that `amount > 0`, both accounts exist, and `fromBalance >= amount` **before** performing any write to the map.
2. **Sequential atomic application:** updates both balances only after every precondition holds; any earlier error returns immediately, leaving `balances` untouched.

## 3. Real-World Use Cases

- **Upfront *all-or-nothing* validation in ledger workflows:** double-entry account transfers, loyalty-point redemption + voucher issuance, or stock reservation + order creation where partial balance mutations must never leak on failed preconditions.
- **Safe `*sql.Tx` lifecycle with `defer tx.Rollback()`:** Go PostgreSQL/MySQL repositories executing multi-table `tx.ExecContext` statements on a single pinned transaction connection so any early error return automatically rolls back row locks and returns the connection to the pool.
- **Tightly bounded transaction scopes:** checkout services committing or aborting local database state in milliseconds rather than holding `*sql.Tx` locks open across slow outbound HTTP payment-gateway calls.

## 4. Architectural Thinking, `database/sql`, and Boundaries vs ACID

This sequential simulation explains **single-threaded all-or-nothing validation** only. It does **not** implement the full four **ACID** guarantees of a transactional storage engine:
- **Atomicity across mid-write failures:** if the second write could fail (e.g., network/disk I/O error), an *undo log* or transactional shadow copy is required to roll back the first write.
- **Isolation:** two goroutines calling `transfer` concurrently would suffer *lost updates* and `map` data races without concurrency control (2PL locks or MVCC snapshot isolation).
- **Durability:** an in-RAM `map` vanishes when the process exits.

### Idiomatic Go Pattern with `database/sql`

When working against a real SQL database (or a transactional adapter), every statement must execute on the same `*sql.Tx` and be guarded by `defer tx.Rollback()` (which is safe and a no-op once `tx.Commit()` succeeds):

```go
tx, err := db.BeginTx(ctx, nil)
if err != nil {
    return err
}
defer tx.Rollback()

// IMPORTANT: use `tx.ExecContext(ctx, ...)`, NEVER `db.ExecContext(ctx, ...)` inside here.
if err := debitAccount(ctx, tx, from, amount); err != nil {
    return err
}
if err := creditAccount(ctx, tx, to, amount); err != nil {
    return err
}
return tx.Commit()
```

## 5. Bad vs Good

```go
// BAD 1 (in memory): mutating part of the state before finishing validations.
balances[from] -= amount
if _, ok := balances[to]; !ok {
    return ErrAccountNotFound // Money from `from` vanished without being credited to `to`!
}

// BAD 2 (in database/sql): mixing `db.Query` inside an open `tx`
// runs that query on a different pooled connection outside the transaction and risks deadlocks.
```

### Common Mistakes
- Forgetting `defer tx.Rollback()`, leaking open transactions in the connection pool on early error returns.
- Holding transactions open while calling slow external HTTP APIs, exhausting the connection pool and locking rows.

## 6. When to Use / When to Avoid

- **Use transactions:** whenever a business invariant spans multiple writes or requires reading and writing free of concurrent interference.
- **Avoid distributed transactions (2PC) across separate microservices** when the workflow can live inside a single transactional boundary or be modeled via idempotent events/sagas.

## 7. Execution and Tests

From the repository root:

```powershell
go run ./08-data-systems/transaction-simulation
go test -v -cover ./08-data-systems/transaction-simulation
```

Expected output:

```text
balances: alice=70 bob=50
rollback: balances unchanged
```

## 8. Related Topics and Bibliographic References

- **Prerequisite:** [Defined Types and Errors](../../03-types-functions-errors/typed-errors/README.en.md) and [Model and Secondary Index](../../07-data-models-storage/model-index/README.en.md).
- **Next step:** [Batch and Stream Processing](../batch-stream/README.en.md).
- **Reference books ([catalog](../../references/books.en.md)):**
  - **Book 05 — *Designing Data-Intensive Applications***: Ch. 08 (*Transactions & Consistency*: ACID properties, multi-object transactions, isolation anomalies).
  - **Book 08 — *Let's Go***: Ch. 3 (*Transactions and other details* with `database/sql`).
  - **Book 06 — *100 Go Mistakes***: Ch. 09 (*SQL connection pools & resource cleanup*).
