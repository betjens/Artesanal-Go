# 03 — Tipos, funciones y errores (`03-types-functions-errors`)

> 🌐 **Idioma / Language:** **Español** | [English](README.en.md)

## Objetivo pedagógico

Modelar invariantes y APIs expresivas en Go mediante tipos definidos, árboles de errores enriquecidos (`%w`, `errors.Join`, `errors.Is`, `errors.As`), funciones de orden superior, *Functional Options*, reglas exactas de `defer`/`recover`, programación genérica con restricciones de tipos y criterios rigurosos sobre reflexión, alineación en `unsafe` y aislamiento de `cgo`.

## Conceptos y orden recomendado

| Orden | Concepto | Nivel | Estado |
|---|---|---|---|
| 1 | [Tipos definidos, error wrapping y errores estructurados](typed-errors/README.md) | Fundamentos / Profundización | Implementado y probado |
| 2 | [Funciones, closures, Functional Options y `defer`/`recover`](functions-closures-defer/README.md) | Profundización | Implementado y probado |
| 3 | [Generics, restricciones y conjuntos de tipos](generics/README.md) | Profundización | Implementado y probado |
| 4 | [Avanzado: Reflexión, `unsafe` (alineación) y notas sobre `cgo`](reflection-unsafe-notes/README.md) | Avanzado | Implementado y probado |

## Prerrequisitos

- [01 — Lenguaje Go](../01-go-language/README.md) y [02 — Estructuras de datos y memoria](../02-data-structures-memory/README.md).

## Casos de uso

- **Árboles de errores enriquecidos y tipos de dominio (`typed-errors`):** validación agregada de payloads REST con `errors.Join`, traducción limpia a códigos HTTP/gRPC vía `errors.Is` / `errors.As` y captura segura de fallos en `Close()` diferido.
- **Constructores extensibles y gestión de ciclo de vida (`functions-closures-defer`):** clientes SDK configurables con *Functional Options*, liberación inmediata de descriptores en lotes por alcance de función y cortafuegos `recover()` en fronteras de workers/handlers.
- **Contenedores y algoritmos verificados en compilación (`generics`):** conjuntos `Set[T comparable]`, cachés tipadas en memoria y agregaciones numéricas reutilizables sobre tipos definidos de negocio (`~int64`, `Cents`) sin coste de `reflect`.
- **Diagnóstico de memoria y bordes de bajo nivel (`reflection-unsafe-notes`):** lectura defensiva de *struct tags* en codecs de infraestructura, compactación de structs masivos en RAM mediante alineación (`unsafe.Sizeof`) y aislamiento estricto de dependencias C (`cgo`).

## Pensamiento de arquitectura

El sistema de tipos de Go prioriza **claridad explícita y verificación en tiempo de compilación**:
1. Usa tipos concretos e interfaces pequeñas para modelar reglas y fronteras del dominio.
2. Envuelve errores con `%w` / `errors.Join` cuando el consumidor deba inspeccionar causas; usa `recover` únicamente como cortafuegos en bordes de subsistema.
3. Incorpora *Generics* cuando eviten duplicación real en contenedores o algoritmos tipados, y trata `reflect`, `unsafe` y `cgo` como herramientas excepcionales de infraestructura con advertencias explícitas.

## Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
go run ./03-types-functions-errors/typed-errors
go run ./03-types-functions-errors/functions-closures-defer
go run ./03-types-functions-errors/generics
go run ./03-types-functions-errors/reflection-unsafe-notes
go test -cover ./03-types-functions-errors/...
```

## Dependencias externas y fakes

- **Dependencias externas:** Ninguna.
- **Fakes utilizados:** `failingWriteCloser` en `typed-errors` para simular fallos deterministas durante `Close()` diferido.

## Secciones relacionadas y referencias

- Relacionado con: [01 — Interfaces](../01-go-language/interfaces/README.md), [06 — Rendimiento](../06-performance/README.md) y [11 — API REST de notas](../11-web-development/notes-api/README.md).
- **Bibliografía:** [Libro 01 — *Learning Go*](../references/books.md) (Cap. 05, 07, 08, 09 y 16); [Libro 04 — *Efficient Go*](../references/books.md) (Cap. 02); [Libro 06 — *100 Go Mistakes*](../references/books.md) (Cap. 01, 03, 05, 06 y 11).
