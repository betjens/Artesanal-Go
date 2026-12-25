# 08 — Sistemas de datos (`08-data-systems`)

> 🌐 **Idioma / Language:** **Español** | [English](README.en.md)

## Objetivo pedagógico

Modelar y verificar en Go estándar los principios fundamentales de los sistemas intensivos en datos: atomicidad transaccional, aislamiento **MVCC (*Snapshot Isolation* vs *Serializable Snapshot Isolation*)** frente a *lost updates* y *write skew*, replicación asíncrona con *replication lag* y **vectores de versión**, particionado con **Consistent Hashing** y alivio de *hotspots*, y procesamiento **stream por Event Time, CDC, idempotencia end-to-end y gobernanza/privacidad de datos**.

## Conceptos y orden recomendado

| Orden | Concepto | Nivel | Estado |
|---|---|---|---|
| 1 | [Simulación de transacciones (`transaction-simulation`)](transaction-simulation/README.md) | Fundamentos | Implementado y probado |
| 2 | [Aislamiento MVCC, Lost Updates y Write Skew (`mvcc-isolation-anomalies`)](mvcc-isolation-anomalies/README.md) | Avanzado | Implementado y probado |
| 3 | [Particionado y replicación (`partition-replication`)](partition-replication/README.md) | Fundamentos | Implementado y probado |
| 4 | [Replicación asíncrona, Lag y Vectores de Versión (`async-replication-conflicts`)](async-replication-conflicts/README.md) | Avanzado | Implementado y probado |
| 5 | [Consistent Hashing, Rebalanceo y Hotspots (`consistent-hashing-rebalance`)](consistent-hashing-rebalance/README.md) | Profundización / Avanzado | Implementado y probado |
| 6 | [Procesamiento batch y stream (`batch-stream`)](batch-stream/README.md) | Fundamentos | Implementado y probado |
| 7 | [Ventanas Stream (Event Time), CDC y Gobernanza (`stream-windows-cdc`)](stream-windows-cdc/README.md) | Avanzado | Implementado y probado |

## Prerrequisitos

- [04 — Concurrencia](../04-concurrency/README.md) y [07 — Modelos de datos y almacenamiento](../07-data-models-storage/README.md).

## Casos de uso

- **Atomicidad transaccional y aislamiento MVCC (`transaction-simulation`, `mvcc-isolation-anomalies`):** flujos contables `sql.Tx` con `defer tx.Rollback()`, lecturas históricas sin bloqueo por instantáneas MVCC, detección de *lost updates* y prevención de *write skew* cruzado mediante `SERIALIZABLE` (SSI) con reintentos controlados.
- **Particionado, escalado elástico y mitigación de *hotspots* (`partition-replication`, `consistent-hashing-rebalance`):** almacenes en memoria con *lock striping* (como [Cloud Native Key-Value Store](../projects/cloud-native-kv/README.md)), rebalanceo de clústeres de caché moviendo solo $\approx 1/N$ claves con *Consistent Hashing* (*vnodes*) y división de claves virales (*key splitting*).
- **Replicación asíncrona y resolución causal de conflictos (`async-replication-conflicts`):** garantía *Read-Your-Writes* enrutando lecturas mediante tokens `minLSN` sobre réplicas con retraso y fusión conmutativa de escrituras concurrentes detectadas con *Vectores de Versión* en lugar de perder datos por *Last Write Wins*.
- **Flujos derivados, ventanas *Event-Time*, CDC y gobernanza (`batch-stream`, `stream-windows-cdc`):** convergencia entre cierres *batch* y proyecciones *stream*, sincronización de vistas vía CDC con marcas de agua (*watermarks*), deduplicación idempotente por `EventID` y propagación del derecho de supresión/consentimiento en estados derivados.

## Pensamiento de arquitectura

Las simulaciones deterministas en Go permiten reproducir en milisegundos anomalías que en producción solo ocurren bajo carreras raras (*write skew*, *replication lag*, eventos desordenados). Al mismo tiempo, mantenemos una frontera intelectual estricta: **ninguna simulación en un único proceso sustituye las garantías físicas de durabilidad en disco ni los fallos parciales de red reales**, cuyos protocolos de consenso y coordinación se abordan en [09 — Sistemas distribuidos](../09-distributed-systems/README.md).

## Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
go test -v -cover ./08-data-systems/...
```

## Dependencias externas y fakes

- **Dependencias externas:** Ninguna (100 % biblioteca estándar, relojes y colas de replicación deterministas sin `time.Sleep`).

## Secciones relacionadas y referencias

- Aplicado en: [Cloud Native Key-Value Store](../projects/cloud-native-kv/README.md), [09 — Sistemas distribuidos](../09-distributed-systems/README.md) y [13 — Resiliencia (`Idempotency-Key`)](../13-resilience-scalability/resilient-api/README.md).
- **Bibliografía:** [Libro 05 — *Designing Data-Intensive Applications*](../references/books.md) (Cap. 06, 07, 08, 11, 12, 13 y 14); [Libro 07 — *Cloud Native Go*](../references/books.md) (Cap. 4 y 5); [Libro 08 — *Let's Go*](../references/books.md) (Cap. 3).
