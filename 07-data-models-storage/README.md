# 07 — Modelos de datos y almacenamiento (`07-data-models-storage`)

## Objetivo pedagógico

Comprender los mecanismos fundamentales que emplean los motores de almacenamiento bajo sus APIs de alto nivel: indexación secundaria consistente y registros secuenciales inmutables (*append-only logs*).

## Conceptos y orden recomendado

| Orden | Concepto | Nivel | Estado |
|---|---|---|---|
| 1 | [Modelo e índice secundario](model-index/README.md) | Fundamentos | Implementado y probado |
| 2 | [Log JSON append-only](append-log/README.md) | Profundización | Implementado y probado |
| 3 | Commit log segmentado con índice binario, B-Tree vs LSM-Tree, OLTP vs OLAP columnar y evolución de esquemas | Avanzado | Planificado (Hito 5) |

## Prerrequisitos

- [02 — Estructuras de datos y memoria](../02-data-structures-memory/README.md) y [03 — Tipos, funciones y errores](../03-types-functions-errors/README.md).

## Casos de uso

- Catálogos y vistas materializadas en memoria que requieren búsqueda $O(1)$ por múltiples atributos únicos.
- Registros de auditoría, *Write-Ahead Logs* (WAL) y almacenamiento de eventos reproducibles tras un reinicio.

## Pensamiento de arquitectura

Todo motor de almacenamiento negocia un equilibrio entre **velocidad de lectura, coste de escritura y durabilidad**:
- Los **índices secundarios** aceleran lecturas específicas, pero penalizan cada escritura y exigen actualizaciones atómicas junto con el registro primario.
- Los **logs append-only** convierten escrituras aleatorias en escrituras secuenciales rápidas y facilitan la auditoría y replicación, pero requieren políticas de segmentación, indexación de offsets y compactación para no agotar el disco.

## Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
go run ./07-data-models-storage/model-index
go run ./07-data-models-storage/append-log
go test -cover ./07-data-models-storage/...
```

## Dependencias externas y fakes

- **Dependencias externas:** Ninguna (usa estructuras en memoria y archivos temporales locales con `os.CreateTemp` / `t.TempDir()`).
- **Límites documentados:** Las implementaciones actuales modelan las estructuras de datos locales; no sustituyen `fsync`, control de concurrencia multiproceso ni motores SQL/NoSQL de producción.

## Secciones relacionadas y referencias

- Relacionado con: [08 — Sistemas de datos](../08-data-systems/README.md) y [11 — API REST de notas](../11-web-development/notes-api/README.md).
- **Bibliografía:** [Libro 03 — *Distributed Services with Go*](../references/books.md) (Cap. 03); [Libro 05 — *Designing Data-Intensive Applications*](../references/books.md) (Cap. 01, 03, 04 y 05); [Libro 07 — *Cloud Native Go*](../references/books.md) (Cap. 5).
