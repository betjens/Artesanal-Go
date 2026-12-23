# Bajo acoplamiento y Arquitectura Hexagonal / Ports & Adapters (`hexagonal-service`)

> 🌐 **Idioma / Language:** **Español** | [English](README.en.md)

## 1. Definición y por qué existe

Cuando las entidades de negocio importan `net/http`, `database/sql` o el SDK de Stripe directamente, se vuelve imposible probar reglas del dominio sin red, reutilizar la misma lógica desde un worker CLI/gRPC o cambiar un proveedor externo sin reescribir el núcleo. La **Arquitectura Hexagonal (*Ports and Adapters*, Libro 07 — *Cloud Native Go*, Cap. 8)** invierte las dependencias para que **todas las flechas apunten hacia el dominio**.

## 2. Modelo mental y estructura pragmática en Go

En [domain.go](domain.go) y [adapters.go](adapters.go):
- **El Hexágono de Dominio (`domain.go`):**
  - Solo importa `"context"` y `"errors"` (cero detalles de transporte JSON o almacenamiento).
  - Define la entidad `Order`, los **Puertos Salientes (*Outbound Ports*)** `OrderRepository` y `PaymentCharger` (interfaces pequeñas propiedad del dominio), los errores semánticos (`ErrInvalidOrder`, `ErrPaymentDeclined`) y el caso de uso `OrderService.PlaceOrder`.
- **Adaptador Entrante (*Inbound Adapter*, `NewHTTPOrderAdapter`):**
  - Recibe JSON por HTTP, invoca `svc.PlaceOrder` y traduce errores del dominio a códigos HTTP (`400`, `402 Payment Required`, `201 Created`). Mañana podrías añadir un adaptador entrante gRPC o CLI llamando exactamente al mismo `OrderService`.
- **Adaptadores Salientes (*Outbound Adapters*, `MemoryOrderRepository` y `FakePaymentCharger`):**
  - Implementan implícitamente las interfaces del dominio y traducen fallos externos al vocabulario del dominio (`ErrPaymentDeclined`).

## 3. Pensamiento arquitectónico: Hexagonal pragmática vs Sobre-ingeniería

> **Principio de diseño de la guía:** *"Se evita crear capas sin una necesidad demostrable."*

- En Go **no necesitas crear 8 subcarpetas vacías** (`domain/entities`, `domain/ports/in`, `domain/ports/out`, `application/dto/mappers`...) para un servicio pequeño de 300 líneas: la separación limpia entre `domain.go` y `adapters.go` (o `internal/orders` + `internal/postgres`) logra el 100 % de inversión de dependencias sin burocracia estilo Java empresarial.
- Un endpoint CRUD trivial que solo copia filas JSON a una tabla sin reglas de negocio apenas gana con capas hexagonales; reserva esta separación cuando el dominio coordine reglas reales y múltiples integraciones externas (pagos, inventario, notificaciones).

## 4. Incorrecto vs Correcto (*Bad vs Good*)

```go
// INCORRECTO: pasar `*http.Request` o devolver códigos HTTP `402` desde el método del dominio,
// o hacer que `Order` dependa de tipos de un SDK externo `stripe.Charge`.

// CORRECTO: `PlaceOrder(ctx, customerID, amountCents) (Order, error)` puro en el dominio;
// el adaptador HTTP mapea `errors.Is(err, ErrPaymentDeclined)` -> `http.StatusPaymentRequired`.
```

## 5. Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
go run ./13-resilience-scalability/hexagonal-service
go test -v -cover ./13-resilience-scalability/hexagonal-service
```

## 6. Relacionado y referencias bibliográficas

- **Prerrequisito:** [Interfaces](../../01-go-language/interfaces/README.md) y [Tipos definidos y error wrapping](../../03-types-functions-errors/typed-errors/README.md).
- **Libros de referencia ([catálogo](../../references/books.md)):**
  - **Libro 07 — *Cloud Native Go***: Cap. 8 (*Loose Coupling: Tight coupling forms, Hexagonal Architecture & implementing a service using Ports and Adapters*).
