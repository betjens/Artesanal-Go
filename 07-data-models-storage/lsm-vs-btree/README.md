# Motores de almacenamiento: LSM-Tree vs B-Tree (`lsm-vs-btree`)

> 🌐 **Idioma / Language:** **Español** | [English](README.en.md)

## 1. Definición y por qué existe

Prácticamente todas las bases de datos transaccionales y almacenes clave-valor modernos se dividen en dos grandes familias de motores según **Libro 05 (*Designing Data-Intensive Applications*, Cap. 04)**:
- **Motores orientados a log (*LSM-Tree* — Pebble, RocksDB, Cassandra, LevelDB):** convierten escrituras aleatorias en escrituras secuenciales rápidas sobre una *MemTable* + archivos inmutables ordenados (*SSTables*) que se fusionan en segundo plano (*compaction*).
- **Motores orientados a páginas (*B-Tree* — PostgreSQL, MySQL/InnoDB, SQLite, BoltDB):** dividen el almacenamiento en páginas ordenadas de tamaño fijo que se actualizan en su sitio (*in-place*) y se dividen (*page split*) cuando se llenan.

## 2. Modelo mental y cómo funciona

En [main.go](main.go):
1. **`LSMEngine` (MemTable + SSTables + Sparse Index + Tombstones + Compaction):**
   - `Put` inserta en `memTable` (acompañada en un motor de producción por un WAL como [segmented-commit-log](../segmented-commit-log/README.md) para no perder RAM ante caídas).
   - `Delete` **no busca ni borra en disco**: escribe un marcador **`tombstone: true`** que oculta versiones anteriores durante la lectura.
   - `Flush` ordena la `memTable` y construye una `sstable` inmutable con un **índice disperso (*sparse index*)** que permite saltar directamente al bloque cercano a la clave buscada.
   - `Get` consulta primero `memTable` y luego recorre las `SSTables` **de más reciente a más antigua** (lectura más costosa si hay muchas tablas sin compactar o si la clave no existe —en producción se acelera con *Bloom filters*).
   - `Compact` fusiona varias `SSTables`, descarta versiones sobrescritas y purga definitivamente los `tombstones`.
2. **`SortedPageIndex` (modelo de páginas ordenadas estilo B-Tree):**
   - Cada clave vive en **un único lugar** dentro de una página ordenada.
   - Cuando una página supera `maxPageItems`, se divide por la mitad en dos páginas ordenadas (*split*), permitiendo responder consultas por intervalo lexicográfico `Range(start, end)` de forma directa y predecible.

## Casos de uso

- **Ingesta masiva *write-heavy* con LSM-Tree (`MemTable` + `SSTables`):** bases de series temporales, telemetría IoT, historiales de mensajería y motores embebidos de alto caudal de escritura (Pebble, RocksDB, Scylla/Cassandra) que transforman escrituras aleatorias en volcados secuenciales a disco.
- **Borrados lógicos sin bloqueo y compactación (*Tombstones* + `Compact`):** expiración masiva de claves o eventos eliminados mediante marcadores `tombstone: true` cuya purga física se difiere a fusiones asíncronas en segundo plano sin frenar el tráfico entrante.
- **Índices dispersos (*Sparse Index*) sobre segmentos inmutables:** localización rápida de bloques en archivos SSTable multimillonarios manteniendo en RAM solo una fracción mínima de claves guía.
- **Consultas OLTP puntuales y por rango con B-Tree (`SortedPageIndex` + *page splits*):** sistemas transaccionales relacionales y almacenes de metadatos (PostgreSQL, MySQL/InnoDB, `etcd`/bbolt) que exigen latencia de lectura predecible en una sola hoja, escaneos ordenados `Range(start, end)` y bloqueos transaccionales sobre intervalos de claves.

## 3. Comparativa arquitectónica y trade-offs (*DDIA Cap. 04*)

| Criterio | LSM-Tree (`LSMEngine`) | B-Tree (`SortedPageIndex`) |
|---|---|---|
| **Throughput de escritura** | Más alto (escrituras secuenciales append-only) | Menor (reescribe páginas completas + WAL) |
| **Latencia de lectura puntual** | Puede consultar múltiples SSTables (*read amplification*) | Más predecible: cada clave existe en una sola hoja |
| **Espacio en disco** | Más compacto tras compactar (sin fragmentación de páginas) | Fragmentación interna en páginas parcialmente llenas |
| **Bloqueos transaccionales por clave** | Más complejo (la clave puede aparecer en varios segmentos) | Natural: se bloquean rangos/páginas del árbol directamente |
| **Riesgo operativo** | Tormentas de E/S si la compactación no sigue el ritmo de escritura | Latencia de escritura errática durante *page splits* |

## 4. Incorrecto vs Correcto (*Bad vs Good*)

```go
// INCORRECTO en un LSM-Tree: eliminar una clave haciendo `delete(memTable, key)`!
// Si la clave existía en una SSTable anterior en disco, `Get(key)` volvería a resucitar el valor viejo ("zombie data").
delete(engine.memTable, key) // BUG clásico!

// CORRECTO: escribir un registro `tombstone: true` explícito que solo se elimina al compactar todas las capas previas.
engine.memTable[key] = lsmEntry{key: key, tombstone: true}
```

### Errores frecuentes
- Recorrer las `SSTables` de más antigua a más reciente en `Get(key)`, devolviendo versiones obsoletas.
- Asumir que esta simulación en memoria incluye un *Write-Ahead Log* en disco o filtros de Bloom.

## 5. Cuándo usarlo / Cuándo evitarlo

- **Elegir motores LSM-Tree:** cargas *write-heavy* (series temporales, eventos IoT, ingesta masiva de logs/métricas).
- **Elegir motores B-Tree:** sistemas OLTP generales con muchas lecturas puntuales/por rango y transacciones con aislamiento fuerte sobre claves/intervalos.

## 6. Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
go run ./07-data-models-storage/lsm-vs-btree
go test -v -cover ./07-data-models-storage/lsm-vs-btree
```

Salida esperada:

```text
lsm-tables=2->1 k2=v2 range=3
```

## 7. Relacionado y referencias bibliográficas

- **Prerrequisito:** [Modelo e índice secundario](../model-index/README.md) y [Commit Log Segmentado](../segmented-commit-log/README.md).
- **Siguiente paso:** [OLTP vs OLAP Columnar y Percentiles](../oltp-vs-olap-columnar/README.md).
- **Libros de referencia ([catálogo](../../references/books.md)):**
  - **Libro 05 — *Designing Data-Intensive Applications***: Cap. 04 (*SSTables and LSM-Trees, B-Trees, Comparing B-Trees and LSM-Trees*).
