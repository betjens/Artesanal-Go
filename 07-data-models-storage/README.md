# 07 — Modelos de datos y almacenamiento (`07-data-models-storage`)

> 🌐 **Idioma / Language:** **Español** | [English](README.en.md)

## Objetivo pedagógico

Comprender e implementar en Go puro los mecanismos internos de los motores de almacenamiento modernos: indexación secundaria consistente, *commit logs* segmentados con índice binario de offsets, comparación práctica entre motores **LSM-Tree** y **B-Tree**, almacenamiento **OLTP (filas) vs OLAP (columnar)** con cálculo de percentiles de latencia ($p_{50}, p_{95}, p_{99}$) y evolución compatible de esquemas (*backward* y *forward*).

## Conceptos y orden recomendado

| Orden | Concepto | Nivel | Estado |
|---|---|---|---|
| 1 | [Modelo e índice secundario (`model-index`)](model-index/README.md) | Fundamentos | Implementado y probado |
| 2 | [Log JSON append-only (`append-log`)](append-log/README.md) | Fundamentos | Implementado y probado |
| 3 | [Commit Log segmentado con índice binario (`segmented-commit-log`)](segmented-commit-log/README.md) | Profundización / Avanzado | Implementado y probado |
| 4 | [Motores LSM-Tree vs B-Tree (`lsm-vs-btree`)](lsm-vs-btree/README.md) | Avanzado | Implementado y probado |
| 5 | [OLTP vs OLAP Columnar y Percentiles (`oltp-vs-olap-columnar`)](oltp-vs-olap-columnar/README.md) | Profundización | Implementado y probado |
| 6 | [Codificación y evolución de esquemas (`schema-evolution`)](schema-evolution/README.md) | Profundización | Implementado y probado |

## Prerrequisitos

- [02 — Estructuras de datos y memoria](../02-data-structures-memory/README.md) y [06 — Rendimiento](../06-performance/README.md).

## Casos de uso

- Diseño de *Write-Ahead Logs* (WAL) rotados con lectura $O(1)$ por offset.
- Elección informada entre motores orientados a log (escritura intensiva) y motores paginados (lecturas puntuales y por rango predecibles), así como separación entre tablas transaccionales OLTP y proyecciones analíticas OLAP.
- Evolución sin tiempo de inactividad de mensajes persistidos durante despliegues graduales (*rolling upgrades*).

## Pensamiento de arquitectura

Todo motor de almacenamiento optimiza un patrón de acceso concreto a costa de otros:
1. Los **índices** y la **orientación columnar** aceleran lecturas específicas pero encarecen las escrituras puntuales.
2. Los **LSM-Trees** y **commit logs** maximizan el caudal de escritura secuencial pero requieren compactación y gestión de segmentos/tombstones en segundo plano.
3. Toda evolución de datos almacenados debe preservar campos desconocidos durante ciclos *read-modify-write* para que nodos antiguos no destruyan atributos de versiones nuevas.

## Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
go test -v -cover ./07-data-models-storage/...
```

## Dependencias externas y fakes

- **Dependencias externas:** Ninguna (usa memoria y directorios temporales aislados con `t.TempDir()` / `os.MkdirTemp`).
- **Límites documentados:** Las implementaciones enseñan las estructuras y algoritmos de almacenamiento en un solo proceso; cada README especifica sus diferencias respecto a `fsync`, `mmap`, CRC y motores distribuidos de producción.

## Secciones relacionadas y referencias

- Relacionado con: [08 — Sistemas de datos](../08-data-systems/README.md), [06 — Layout AoS vs SoA](../06-performance/memory-layout-alignment/README.md) y [10 — gRPC y Protobuf](../10-networking-communication/grpc-protobuf/README.md).
- **Bibliografía:** [Libro 03 — *Distributed Services with Go*](../references/books.md) (Cap. 02 y Cap. 03); [Libro 05 — *Designing Data-Intensive Applications*](../references/books.md) (Cap. 01–05); [Libro 07 — *Cloud Native Go*](../references/books.md) (Cap. 5).
