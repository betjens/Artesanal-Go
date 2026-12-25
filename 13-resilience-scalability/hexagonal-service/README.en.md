# Loose Coupling and Hexagonal Architecture / Ports & Adapters (`hexagonal-service`)

> 🌐 **Language / Idioma:** [Español](README.md) | **English**

## 1. Definition and Why It Exists

When business entities import `net/http`, `database/sql`, or the Stripe SDK directly, testing domain rules without network access, reusing the same logic from a CLI/gRPC worker, or swapping an external vendor without rewriting the core becomes impossible. **Hexagonal Architecture (*Ports and Adapters*, Book 07 — *Cloud Native Go*, Ch. 8)** inverts dependencies so **every arrow points inward toward the domain**.

## 2. Mental Model and Pragmatic Structure in Go

In [domain.go](domain.go) and [adapters.go](adapters.go):
- **The Domain Hexagon (`domain.go`):**
  - Imports only `"context"` and `"errors"` (zero JSON transport or storage details).
  - Defines the `Order` entity, the **Outbound Ports** `OrderRepository` and `PaymentCharger` (small interfaces owned by the domain), semantic errors (`ErrInvalidOrder`, `ErrPaymentDeclined`), and the `OrderService.PlaceOrder` use case.
- **Inbound Adapter (`NewHTTPOrderAdapter`):**
  - Accepts JSON over HTTP, invokes `svc.PlaceOrder`, and translates domain errors into HTTP status codes (`400`, `402 Payment Required`, `201 Created`). Tomorrow you could add a gRPC or CLI inbound adapter calling the exact same `OrderService`.
- **Outbound Adapters (`MemoryOrderRepository` and `FakePaymentCharger`):**
  - Implicitly satisfy the domain interfaces and translate external failures into domain vocabulary (`ErrPaymentDeclined`).

## 3. Real-World Use Cases

- **Pure, network-free domain core (`OrderService.PlaceOrder` in `domain.go`):** ordering, subscription, or credit-risk engines whose business invariants (`ErrInvalidOrder`, `ErrPaymentDeclined`) depend solely on `context` and `errors`, enabling thousands of unit assertions in milliseconds.
- **Multiple inbound adapters driving one use case (*Inbound Adapters* for HTTP / CLI / gRPC):** backends where a public JSON REST handler (`NewHTTPOrderAdapter` mapping domain errors to `400`/`402`/`201`), an internal gRPC server, and a batch CLI reconciliation job all invoke the exact same `OrderService` without duplicating validation rules.
- **Swappable outbound infrastructure ports (*Outbound Ports* `OrderRepository` & `PaymentCharger`):** migrating between payment processors (e.g., Stripe -> Adyen) or persistence engines seamlessly while using deterministic in-memory adapters (`MemoryOrderRepository`, `FakePaymentCharger`) to test declined-card and storage-error flows in CI.

## 4. Architectural Thinking: Pragmatic Hexagonal vs Over-Engineering

> **Guide design principle:** *"Avoid creating layers without a demonstrable need."*

- In Go **you do not need 8 empty subdirectories** (`domain/entities`, `domain/ports/in`, `domain/ports/out`, `application/dto/mappers`...) for a concise 300-line service: a clean boundary between `domain.go` and `adapters.go` (or `internal/orders` + `internal/postgres`) achieves 100% dependency inversion without enterprise-Java ceremony.
- A trivial CRUD endpoint that merely copies JSON rows into a table with no business invariants gains very little from hexagonal layering; reserve this separation for domains coordinating real business rules and multiple external integrations (payments, inventory, notifications).

## 5. Bad vs Good

```go
// BAD: accepting `*http.Request` or returning HTTP `402` status codes from a domain method,
// or coupling `Order` to external SDK types like `stripe.Charge`.

// GOOD: pure `PlaceOrder(ctx, customerID, amountCents) (Order, error)` in the domain;
// the HTTP adapter maps `errors.Is(err, ErrPaymentDeclined)` -> `http.StatusPaymentRequired`.
```

## 6. Running and Testing

From the repository root:

```powershell
go run ./13-resilience-scalability/hexagonal-service
go test -v -cover ./13-resilience-scalability/hexagonal-service
```

## 7. Related Topics and Bibliographic References

- **Prerequisites:** [Interfaces](../../01-go-language/interfaces/README.en.md) and [Defined Types and Error Wrapping](../../03-types-functions-errors/typed-errors/README.en.md).
- **Reference books ([catalog](../../references/books.en.md)):**
  - **Book 07 — *Cloud Native Go***: Ch. 8 (*Loose Coupling: Tight coupling forms, Hexagonal Architecture & implementing a service using Ports and Adapters*).
