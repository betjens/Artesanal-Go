# 02 — Estructuras de datos y memoria (`02-data-structures-memory`)

## Objetivo pedagógico

Entender cómo Go representa y pasa valores en memoria: la diferencia real entre copiar un array, compartir el array subyacente de un slice, consultar un map de forma segura y mutar estado explícitamente mediante punteros.

## Conceptos y orden recomendado

| Orden | Concepto | Nivel | Estado |
|---|---|---|---|
| 1 | [Arrays, slices, maps y punteros](collections/README.md) | Fundamentos | Implementado y probado |
| 2 | Capacidad de slices, aliasing, fugas de memoria y struct embedding | Profundización / Avanzado | Planificado (Hito 2) |

## Prerrequisitos

- [01 — Lenguaje Go](../01-go-language/README.md).

## Casos de uso

- Buffers, lotes de eventos e índices en memoria donde el aliasing accidental de un slice puede corromper datos de otro consumidor.
- Cachés y catálogos en memoria basados en `map` donde es crítico distinguir clave inexistente de valor cero.

## Pensamiento de arquitectura

Go pasa **todo por valor**, incluidos los encabezados de slice (`ptr`, `len`, `cap`) y los descriptores de `map`. Cuando un paquete expone o recibe un slice, debe decidir si transfiere propiedad del almacenamiento subyacente o si realiza una copia defensiva (`copy` / `slices.Clone`). Un diseño explícito de propiedad de memoria previene mutaciones colaterales y retenciones involuntarias en el heap.

## Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
go run ./02-data-structures-memory/collections
go test -cover ./02-data-structures-memory/...
```

## Dependencias externas y fakes

- **Dependencias externas:** Ninguna.
- **Fakes requeridos:** No aplica.

## Secciones relacionadas y referencias

- Relacionado con: [04 — Concurrencia](../04-concurrency/README.md), [06 — Rendimiento](../06-performance/README.md) y [07 — Modelos de datos y almacenamiento](../07-data-models-storage/README.md).
- **Bibliografía:** [Libro 01 — *Learning Go*](../references/books.md) (Cap. 03 y 06); [Libro 04 — *Efficient Go*](../references/books.md) (Cap. 04); [Libro 06 — *100 Go Mistakes*](../references/books.md) (Cap. 02).
