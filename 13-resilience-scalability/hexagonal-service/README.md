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

## 3. Casos de uso

- **Núcleo de dominio puro y verificable sin red (`OrderService.PlaceOrder` en `domain.go`):** motores de órdenes, suscripciones o riesgo financiero cuyas reglas e invariantes de negocio (`ErrInvalidOrder`, `ErrPaymentDeclined`) dependen únicamente de `context` y `errors`, ejecutando miles de casos de prueba unitarios en milisegundos.
- **Múltiples adaptadores entrantes sobre el mismo caso de uso (*Inbound Adapters* HTTP / CLI / gRPC):** servicios donde una API REST pública (`NewHTTPOrderAdapter` traduciendo errores de dominio a `400`/`402`/`201`), un endpoint interno gRPC y un comando batch de reconciliación CLI invocan exactamente el mismo `OrderService` sin duplicar lógica.
- **Puertos salientes intercambiables (*Outbound Ports* `OrderRepository` y `PaymentCharger`):** migración transparente entre pasarelas de cobro externas (ej. Stripe -> Adyen) o motores de base de datos, utilizando adaptadores en memoria (`MemoryOrderRepository`, `FakePaymentCharger`) para simular rechazos de tarjeta y fallos en CI sin tocar cuentas reales.

## 4. Pensamiento arquitectónico: Hexagonal pragmática vs Sobre-ingeniería

> **Principio de diseño de la guía:** *"Se evita crear capas sin una necesidad demostrable."*

- En Go **no necesitas crear 8 subcarpetas vacías** (`domain/entities`, `domain/ports/in`, `domain/ports/out`, `application/dto/mappers`...) para un servicio pequeño de 300 líneas: la separación limpia entre `domain.go` y `adapters.go` (o `internal/orders` + `internal/postgres`) logra el 100 % de inversión de dependencias sin burocracia estilo Java empresarial.
- Un endpoint CRUD trivial que solo copia filas JSON a una tabla sin reglas de negocio apenas gana con capas hexagonales; reserva esta separación cuando el dominio coordine reglas reales y múltiples integraciones externas (pagos, inventario, notificaciones).

## 5. Incorrecto vs Correcto (*Bad vs Good*)

```go
// INCORRECTO: pasar `*http.Request` o devolver códigos HTTP `402` desde el método del dominio,
// o hacer que `Order` dependa de tipos de un SDK externo `stripe.Charge`.

// CORRECTO: `PlaceOrder(ctx, customerID, amountCents) (Order, error)` puro en el dominio;
// el adaptador HTTP mapea `errors.Is(err, ErrPaymentDeclined)` -> `http.StatusPaymentRequired`.
```

## 6. Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
go run ./13-resilience-scalability/hexagonal-service
go test -v -cover ./13-resilience-scalability/hexagonal-service
```

## 7. Relacionado y referencias bibliográficas

- **Prerrequisito:** [Interfaces](../../01-go-language/interfaces/README.md) y [Tipos definidos y error wrapping](../../03-types-functions-errors/typed-errors/README.md).
- **Libros de referencia ([catálogo](../../references/books.md)):**
  - **Libro 07 — *Cloud Native Go***: Cap. 8 (*Loose Coupling: Tight coupling forms, Hexagonal Architecture & implementing a service using Ports and Adapters*).
