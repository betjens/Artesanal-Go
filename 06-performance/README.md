# 06 — Rendimiento (`06-performance`)

> 🌐 **Idioma / Language:** **Español** | [English](README.en.md)

## Objetivo pedagógico

Evaluar y optimizar software Go con rigor empírico: distinguir complejidad asintótica (Big-O) de mediciones reales, diseñar benchmarks reproducibles libres de trampas del compilador o mutaciones *in-place*, perfilar CPU y memoria con `pprof` comparando antes/después, aplicar el método **Three Rs** (*Reduce, Reuse, Recycle* con `sync.Pool`) y optimizar la disposición física en cachés de CPU (AoS vs SoA y eliminación de *false sharing*).

## Conceptos y orden recomendado

| Orden | Concepto | Nivel | Estado |
|---|---|---|---|
| 1 | [Experimentos de rendimiento (`experiments`)](experiments/README.md) | Profundización | Implementado y probado |
| 2 | [Metodología y trampas de Benchmarks (`benchmark-pitfalls`)](benchmark-pitfalls/README.md) | Profundización | Implementado y probado |
| 3 | [Optimización *Three Rs* y `sync.Pool` (`three-rs-optimization`)](three-rs-optimization/README.md) | Avanzado | Implementado y probado |
| 4 | [Layout de memoria en CPU: AoS vs SoA y False Sharing (`memory-layout-alignment`)](memory-layout-alignment/README.md) | Avanzado | Implementado y probado |

## Prerrequisitos

- [02 — Estructuras de datos y memoria](../02-data-structures-memory/README.md), [04 — Concurrencia](../04-concurrency/README.md) y [05 — Testing y calidad](../05-testing-quality/README.md).

## Casos de uso

- Selección fundamentada de estructuras de datos, parsers en *streaming* de cero asignaciones y reciclaje controlado de buffers temporales en rutas calientes (*hot paths*).
- Diagnóstico de presión sobre el Garbage Collector, escapes innecesarios al heap, desperdicio de líneas de caché y *false sharing* entre núcleos antes de escalar horizontalmente.

## Pensamiento de arquitectura

La corrección, legibilidad y simplicidad preceden a la microoptimización:
1. Define siempre requisitos medibles antes de optimizar y verifica con tests que la versión optimizada es funcionalmente equivalente a la línea base.
2. Las mayores mejoras provienen primero de **hacer menos trabajo** (algoritmo y *streaming*), después de **reutilizar memoria local** y solo como último paso de **reciclar con `sync.Pool`** (recordando siempre que `sync.Pool` puede ser vaciado por el GC en cualquier ciclo y no es caché persistente).
3. Documenta siempre el entorno de medición y el *trade-off* de complejidad introducido.

## Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
go test -v -cover ./06-performance/...
go test -run '^$' -bench . -benchmem ./06-performance/...
```

## Dependencias externas y fakes

- **Dependencias externas:** Ninguna (`testing`, `go tool pprof`, `go tool trace`, `sync.Pool` y `-gcflags=-m`).
- **Fakes requeridos:** No aplica; las entradas de benchmark se generan en memoria de forma determinista y repetible.

## Secciones relacionadas y referencias

- Relacionado con: [03 — Alineación de structs (`reflection-unsafe-notes`)](../03-types-functions-errors/reflection-unsafe-notes/README.md), [04 — Planificador M:P:G (`scheduler-runtime`)](../04-concurrency/scheduler-runtime/README.md) y [14 — Observabilidad](../14-observability/README.md).
- **Bibliografía:** [Libro 04 — *Efficient Go*](../references/books.md) (Cap. 01–10 completo); [Libro 06 — *100 Go Mistakes*](../references/books.md) (Cap. 04, 10 y 11).
