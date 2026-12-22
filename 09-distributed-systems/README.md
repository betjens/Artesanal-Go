# 09 — Sistemas distribuidos (`09-distributed-systems`)

## Objetivo pedagógico

Estudiar los bloques fundamentales de coordinación entre múltiples nodos: cómo los clientes descubren y reparten tráfico entre instancias dinámicas y qué garantiza (y qué no garantiza por sí sola) una mayoría estricta (*quorum*).

## Conceptos y orden recomendado

| Orden | Concepto | Nivel | Estado |
|---|---|---|---|
| 1 | [Descubrimiento de servicios y round-robin](service-discovery/README.md) | Fundamentos / Profundización | Implementado y probado |
| 2 | [Quorum](quorum/README.md) | Fundamentos | Implementado y probado |
| 3 | Relojes lógicos, fencing tokens, consenso Raft sobre red fake determinista y balanceo client-side con pickers | Avanzado | Planificado (Hito 6) |

## Prerrequisitos

- [04 — Concurrencia](../04-concurrency/README.md) y [08 — Sistemas de datos](../08-data-systems/README.md).

## Casos de uso

- Registros de endpoints y balanceadores del lado cliente en arquitecturas de microservicios RPC/HTTP.
- Cálculo de umbrales de confirmación en lecturas/escrituras replicadas y elección de líder.

## Pensamiento de arquitectura

Distribuir un sistema multiplica los modos de fallo: particiones de red, pausas de proceso/GC, relojes desincronizados y nodos lentos. Por ello:
- Un **registro de descubrimiento** sin health checks ni expiración (TTL) terminará enviando tráfico a instancias caídas.
- Un **quorum** ($n/2 + 1$) garantiza intersección entre dos mayorías para una membresía fija, pero no constituye por sí mismo un protocolo de consenso completo (como Raft), que además requiere términos/épocas, orden total de log y reglas seguras de cambio de membresía.

## Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
go run ./09-distributed-systems/service-discovery
go run ./09-distributed-systems/quorum
go test -cover ./09-distributed-systems/...
```

## Dependencias externas y fakes

- **Dependencias externas:** Ninguna.
- **Fakes / Simulaciones locales:** `Registry` actúa como fake en memoria de un catálogo de descubrimiento (alternativa local a Serf/Consul para estudiar el contrato de registro y selección).

## Secciones relacionadas y referencias

- Relacionado con: [08 — Particionado y replicación](../08-data-systems/partition-replication/README.md), [10 — Redes y comunicación](../10-networking-communication/README.md) y [13 — Resiliencia y escalabilidad](../13-resilience-scalability/README.md).
- **Bibliografía:** [Libro 03 — *Distributed Services with Go*](../references/books.md) (Cap. 01, 07, 08 y 09); [Libro 05 — *Designing Data-Intensive Applications*](../references/books.md) (Cap. 09 y 10).
