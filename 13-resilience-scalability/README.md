# 13 — Resiliencia y escalabilidad (`13-resilience-scalability`)

## Objetivo pedagógico

Diseñar servicios Go capaces de absorber fallos transitorios y degradarse de manera controlada en entornos poco fiables mediante operaciones idempotentes, reintentos con retroceso exponencial cancelables, *circuit breakers*, *failover* y sondas de salud.

## Conceptos y orden recomendado

| Orden | Concepto | Nivel | Estado |
|---|---|---|---|
| 1 | [API resiliente (`resilient-api`)](resilient-api/README.md) | Profundización | Implementado y probado |
| 2 | [Descubrimiento y round-robin](../09-distributed-systems/service-discovery/README.md) | Fundamentos | Implementado en sección `09` |
| 3 | Throttle, Debounce, load shedding, liveness vs readiness y Arquitectura Hexagonal | Avanzado | Planificado (Hito 7) |

## Prerrequisitos

- [04 — Concurrencia](../04-concurrency/README.md) y [11 — Desarrollo web](../11-web-development/README.md).

## Casos de uso

- Procesamiento de pagos, pedidos o mutaciones críticas donde un reintento de red no debe duplicar efectos secundarios (`Idempotency-Key`).
- Clientes hacia servicios aguas abajo que deben dejar de saturar una dependencia caída (*circuit breaker*) o conmutar a una réplica secundaria (*failover*).

## Pensamiento de arquitectura

La resiliencia mal configurada **amplifica fallos en cascada**:
- **Nunca reintentes operaciones no idempotentes** sin una clave de idempotencia en el receptor.
- Todo bucle de `retry` debe tener un límite estricto de intentos, retroceso creciente (`backoff`), liberación limpia de timers (`time.NewTimer`) y respeto inmediato a `ctx.Done()`.
- El **circuit breaker** falla rápido mientras la dependencia se recupera, protegiendo los recursos (goroutines, sockets, memoria) del llamador.

## Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
go test -cover ./13-resilience-scalability/...
go run ./13-resilience-scalability/resilient-api
```

*(Escucha en `:8083`).*

## Dependencias externas y fakes

- **Dependencias externas:** Ninguna.
- **Diseño determinista:** `circuitBreaker.call` recibe `now time.Time` como parámetro explícito, lo que permite probar la apertura y recuperación del circuito instantáneamente sin `time.Sleep`.

## Secciones relacionadas y referencias

- Relacionado con: [09 — Sistemas distribuidos](../09-distributed-systems/README.md), [14 — Observabilidad](../14-observability/README.md) y [Background Email Worker](../projects/background-email-worker/README.md).
- **Bibliografía:** [Libro 07 — *Cloud Native Go*](../references/books.md) (Cap. 1, 4, 7, 8 y 9); [Libro 02 — *Concurrency in Go*](../references/books.md) (Cap. 07); [Libro 05 — *Designing Data-Intensive Applications*](../references/books.md) (Cap. 08 y 09).
