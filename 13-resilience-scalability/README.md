# 13 — Resiliencia y escalabilidad (`13-resilience-scalability`)

> 🌐 **Idioma / Language:** **Español** | [English](README.en.md)

## Objetivo pedagógico

Diseñar servicios Go fiables en entornos inestables combinando patrones de estabilidad del lado cliente y servidor (**idempotencia, retry con backoff exponencial, circuit breaker, failover, throttle, debounce y load shedding**), separación operativa entre **sondas `/livez` y `/readyz`**, y desacoplamiento estructural mediante **Arquitectura Hexagonal (Ports & Adapters)**.

## Conceptos y orden recomendado

| Orden | Concepto | Nivel | Estado |
|---|---|---|---|
| 1 | [API resiliente: Idempotencia, Retry, Circuit Breaker y Failover (`resilient-api`)](resilient-api/README.md) | Profundización | Implementado y probado |
| 2 | [Throttle, Debounce, Load Shedding y Liveness vs Readiness (`throttle-debounce-shedding`)](throttle-debounce-shedding/README.md) | Profundización / Avanzado | Implementado y probado |
| 3 | [Bajo acoplamiento y Arquitectura Hexagonal (`hexagonal-service`)](hexagonal-service/README.md) | Avanzado | Implementado y probado |

## Prerrequisitos

- [01 — Interfaces](../01-go-language/interfaces/README.md), [04 — Concurrencia](../04-concurrency/README.md) y [11 — Desarrollo web](../11-web-development/README.md).

## Casos de uso

- Protección de mutaciones financieras o de órdenes frente a reintentos duplicados (`Idempotency-Key`) y contención de fallos en cascada cuando cae un proveedor externo.
- Rechazo rápido (`503`) bajo saturación extrema y prevención de bucles de reinicio masivos en Kubernetes separando `/livez` de `/readyz`.
- Aislamiento del núcleo de dominio frente a HTTP, SQL y pasarelas de pago externas.

## Pensamiento de arquitectura

La resiliencia requiere simetría entre quien llama y quien recibe:
1. El cliente limita intentos (`retry` + `circuitBreaker` + `throttle`) respetando `context.Context`.
2. El servidor garantiza idempotencia, se protege con *load shedding* acotado y reporta su estado real distinguiendo salud del proceso (`/livez`) de disponibilidad de dependencias (`/readyz`).

## Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
go test -v -cover ./13-resilience-scalability/...
```

## Dependencias externas y fakes

- **Dependencias externas:** Ninguna (100 % biblioteca estándar, relojes explícitos sin `time.Sleep` y adaptadores fake `MemoryOrderRepository` / `FakePaymentCharger`).

## Secciones relacionadas y referencias

- Relacionado con: [04 — Concurrencia a escala](../04-concurrency/concurrency-at-scale/README.md), [09 — Balanceo del lado cliente](../09-distributed-systems/client-load-balancer/README.md) y [15 — Configuración y despliegue](../15-configuration-deployment/README.md).
- **Bibliografía:** [Libro 07 — *Cloud Native Go*](../references/books.md) (Cap. 1, 4, 5, 7, 8 y 9); [Libro 02 — *Concurrency in Go*](../references/books.md) (Cap. 07); [Libro 05 — *Designing Data-Intensive Applications*](../references/books.md) (Cap. 08 y 09).
