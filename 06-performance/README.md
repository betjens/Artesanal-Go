# 06 — Rendimiento (`06-performance`)

## Objetivo pedagógico

Evaluar y optimizar software Go con rigor empírico: distinguir complejidad asintótica (Big-O) de mediciones reales, medir asignaciones de memoria y localidad de caché de CPU, e inspeccionar decisiones del compilador y runtime con `pprof`, escape analysis y `go tool trace`.

## Conceptos y orden recomendado

| Orden | Concepto | Nivel | Estado |
|---|---|---|---|
| 1 | [Experimentos de rendimiento](experiments/README.md) | Profundización / Avanzado | Implementado y probado |
| 2 | Trampas de benchmarks, método *Three Rs* (`sync.Pool`, streaming) y alineación/false sharing | Avanzado | Planificado (Hito 4) |

## Prerrequisitos

- [02 — Estructuras de datos y memoria](../02-data-structures-memory/README.md) y [05 — Testing y calidad](../05-testing-quality/README.md).

## Casos de uso

- Selección fundamentada de estructuras de datos y estrategias de construcción de texto/bytes en rutas críticas (*hot paths*).
- Diagnóstico de presión sobre el Garbage Collector, escapes innecesarios al heap y cuellos de botella de CPU antes de escalar horizontalmente.

## Pensamiento de arquitectura

La corrección, legibilidad y simplicidad preceden a la microoptimización. En arquitectura de servicios, las mayores ganancias provienen primero de **hacer menos trabajo** y elegir el algoritmo adecuado, y solo después de reducir asignaciones en rutas demostradas como críticas por perfiles (`pprof`). Toda optimización introduce un *trade-off* (por ejemplo, `map` reduce tiempo de $O(n^2)$ a $O(n)$ a cambio de asignaciones en memoria) que debe quedar respaldado por mediciones reproducibles.

## Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
go test -cover ./06-performance/...
go test -run '^$' -bench . -benchmem -count 3 ./06-performance/experiments
```

## Dependencias externas y fakes

- **Dependencias externas:** Ninguna (`testing`, `go tool pprof`, `go tool trace` y flags del compilador `-gcflags=-m`).
- **Fakes requeridos:** No aplica.

## Secciones relacionadas y referencias

- Relacionado con: [02 — Estructuras de datos y memoria](../02-data-structures-memory/README.md), [05 — Testing y calidad](../05-testing-quality/README.md) y [14 — Observabilidad](../14-observability/README.md).
- **Bibliografía:** [Libro 04 — *Efficient Go*](../references/books.md) (Cap. 01–10); [Libro 06 — *100 Go Mistakes*](../references/books.md) (Cap. 04, 10 y 11).
