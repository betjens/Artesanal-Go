# 08 — Sistemas de datos (`08-data-systems`)

## Objetivo pedagógico

Modelar en Go los principios que gobiernan los sistemas intensivos en datos: atomicidad transaccional, equivalencia entre derivación de estado por lotes (*batch*) y por flujo (*stream*), particionado por hash y replicación de datos.

## Conceptos y orden recomendado

| Orden | Concepto | Nivel | Estado |
|---|---|---|---|
| 1 | [Simulación de transacciones](transaction-simulation/README.md) | Fundamentos | Implementado y probado |
| 2 | [Procesamiento batch y stream](batch-stream/README.md) | Profundización | Implementado y probado |
| 3 | [Particionado y replicación](partition-replication/README.md) | Profundización | Implementado y probado |
| 4 | Aislamiento MVCC/anomalías, replicación asíncrona con lag/conflictos, consistent hashing y ventanas stream + CDC | Avanzado | Planificado (Hito 5) |

## Prerrequisitos

- [04 — Concurrencia](../04-concurrency/README.md) y [07 — Modelos de datos y almacenamiento](../07-data-models-storage/README.md).

## Casos de uso

- Operaciones financieras o de inventario donde una escritura parcial corrompería invariantes de negocio.
- Agregación de métricas y estados derivados tanto desde históricos acotados como desde eventos continuos.
- Escalado horizontal de almacenes clave-valor reduciendo contención por partición.

## Pensamiento de arquitectura

Las simulaciones en memoria permiten razonar con claridad sobre invariantes lógicas, pero un arquitecto nunca debe confundir **una simulación en un único proceso** con las garantías de un sistema distribuido real: en producción aparecen fallos parciales de red, retrasos de replicación (*replication lag*), reordenamiento de mensajes, pérdida de memoria volátil y coste de rebalanceo al cambiar el número de particiones.

## Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
go run ./08-data-systems/transaction-simulation
go run ./08-data-systems/batch-stream
go run ./08-data-systems/partition-replication
go test -cover ./08-data-systems/...
```

## Dependencias externas y fakes

- **Dependencias externas:** Ninguna (simulaciones deterministas en Go estándar con mapas, canales y `hash/fnv`).
- **Relación con bases reales:** En `transaction-simulation` se contrasta la validación en memoria con el contrato `sql.Tx` (`BeginTx`, `Rollback`, `Commit`) de `database/sql`.

## Secciones relacionadas y referencias

- Aplicado en: [Cloud Native Key-Value Store](../projects/cloud-native-kv/README.md) y [09 — Sistemas distribuidos](../09-distributed-systems/README.md).
- **Bibliografía:** [Libro 05 — *Designing Data-Intensive Applications*](../references/books.md) (Cap. 06, 07, 08, 11, 12 y 13); [Libro 07 — *Cloud Native Go*](../references/books.md) (Cap. 4 y 5); [Libro 08 — *Let's Go*](../references/books.md) (Cap. 3).
