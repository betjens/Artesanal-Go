# Control Flow, Scope, and `for-range` (`control-flow`)

> 🌐 **Language / Idioma:** [Español](README.md) | **English**

## 1. Definition and Why It Exists

Go keeps its control-flow constructs intentionally compact (`if`, `for`, `switch`), governed by **strict lexical block scoping `{}`**. Understanding how blocks interact with short variable declarations `:=`, how `for-range` copies element values, and how loop labels work prevents silent bugs that frequently appear in production code.

## 2. Mental Model and How It Works

In [main.go](main.go):
1. **`for` and expressionless `switch` (`sumTo`, `classify`):** `for` is the sole loop construct in the language; `switch` evaluates cases top-to-bottom without automatic fallthrough.
2. **Lexical blocks and Variable Shadowing (`resolvePortShadowed` vs `resolvePort`):** declaring `port := 9090` inside `if useCustom { ... }` creates a **brand-new variable local to the `if` block** that shadows the outer one; once the closing brace `}` is reached, the outer `port` still holds `8080`.
3. **Value copying in `for-range` (`addBonusRangeCopy` vs `addBonus`):** in `for _, account := range accounts`, `account` is a **copy by value** of the current element. Modifying `account.Balance` mutates the temporary copy, leaving `accounts[i].Balance` untouched.
4. **Loop labels (`containsInMatrix`):** an unlabeled `break` exits only the innermost `for` or `switch`; `break search` exits nested loops cleanly (as well as an outer `for` wrapping a `select`).

*(Note on Go 1.22+: starting in Go 1.22, each `for` loop iteration creates a fresh loop variable instance, eliminating the classic bug when capturing loop variables in closures or goroutines; however, value copying of `range` elements still applies identically).*

## 3. Real-World Use Cases

- **Multi-threshold classification (expressionless `switch` and early returns):** readable evaluation of billing tiers, fraud-risk scoring, or SLO alert severities without deeply nested `if / else if` pyramids.
- **Shadowing-free conditional initialization:** wiring network ports, TLS configs, or database clients across `if/else` environment branches by declaring `var` upfront and assigning with `=`, preventing `:=` inside a block from leaving the outer variable stale.
- **In-place batch mutation (`for i := range`):** applying surcharges, discounts, or field normalization across slices of thousands of orders or accounts in memory without losing updates to `range`'s temporary value copy.
- **Clean exits with loop labels (`break label`):** breaking directly out of `for { select { ... } }` event-loop workers when `context.Context` cancels, or short-circuiting nested shard/grid searches on first match.

## 4. Architectural Thinking and Trade-offs

Control flow should keep a flat structure (*happy path aligned left*). Declaring variables upfront with `var` before an `if/else` instead of using `:=` inside branches eliminates shadowing bugs at the root (especially dangerous with `client, err := ...` inside nested blocks).

## 5. Bad vs Good

```go
// BAD 1: variable shadowing with `:=` inside an if block.
port := 8080
if useCustom {
    port := 9090 // Shadows outer `port`; outside the `if` it is still 8080.
}

// BAD 2: attempting to mutate a slice of structs through the `range` value copy.
for _, acc := range accounts {
    acc.Balance += 50 // Mutates the local copy; the slice remains unchanged.
}

// GOOD: assign with `=` on the outer variable, and mutate by indexing `accounts[i]`.
for i := range accounts {
    accounts[i].Balance += 50
}
```

### Common Mistakes
- Using an unlabeled `break` inside a `switch` or `select` nested inside a `for` loop, expecting it to break out of the `for` (it only breaks the `switch`/`select`; breaking the `for` requires a loop label).
- Forgetting that in `for-range`, the ranged expression is evaluated **only once** before the loop begins.

## 6. When to Use / When to Avoid

- **Use `for i := range slice`:** whenever you need to mutate slice elements in place or avoid copying large structs on every step.
- **Use labeled `break`/`continue`:** only in nested loops or `for-select` loops where extracting a helper function would be less clear; avoid `goto`.

## 7. Running and Testing

From the repository root:

```powershell
go run ./01-go-language/control-flow
go test -v -cover ./01-go-language/control-flow
```

Expected output:

```text
sum: 15
result: pass
port: 9090 balance: 125
```

## 8. Related Topics and Bibliographic References

- **Prerequisite:** [First Go Program](../../00-foundations/first-program/README.en.md).
- **Next step:** [Strings, Runes, and UTF-8](../strings-runes-utf8/README.en.md) and [Interfaces](../interfaces/README.en.md).
- **Reference books ([catalog](../../references/books.en.md)):**
  - **Book 01 — *Learning Go***: Ch. 04 (*Blocks, Variable shadowing, For-range loops, Loop labels, Expressionless switch*).
  - **Book 06 — *100 Go Mistakes***: Ch. 01 (*#1 Unintended variable shadowing, #2 Unnecessary nested code*) and Ch. 03 (*#30 Range loop value copying, #33 Break statement behavior*).
