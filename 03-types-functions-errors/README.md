# 03 — Tipos, funciones y errores (`03-types-functions-errors`)

## Objetivo pedagógico

Modelar invariantes del dominio con tipos definidos, constructores validadores y errores como valores explícitos que el llamador puede inspeccionar y manejar con precisión.

## Conceptos y orden recomendado

| Orden | Concepto | Nivel | Estado |
|---|---|---|---|
| 1 | [Tipos definidos y errores centinela](typed-errors/README.md) | Fundamentos | Implementado y probado |
| 2 | Funciones, closures, Functional Options y `defer` / `panic` / `recover` | Profundización | Planificado (Hito 2) |
| 3 | Error wrapping (`%w`, `errors.Is`, `errors.As`, `errors.Join`) y Generics | Profundización / Avanzado | Planificado (Hito 2) |

## Prerrequisitos

- [01 — Lenguaje Go](../01-go-language/README.md) y [02 — Estructuras de datos y memoria](../02-data-structures-memory/README.md).

## Casos de uso

- Value Objects del dominio (edad, moneda, identificadores, estados) que impiden construir estados inválidos.
- Traducción de errores de dominio a códigos HTTP (`400`, `404`, `409`, `500`) en fronteras de transporte sin acoplar el dominio a `net/http`.

## Pensamiento de arquitectura

Tratar los errores como valores de retorno ordinarios obliga a diseñar contratos honestos en cada límite entre capas. Los paquetes de dominio definen errores semánticos (centinelas o tipos estructurados); la capa de transporte los inspecciona con `errors.Is` / `errors.As` para decidir qué respuesta devolver sin filtrar trazas internas ni secretos al exterior.

## Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
go run ./03-types-functions-errors/typed-errors
go test -cover ./03-types-functions-errors/...
```

## Dependencias externas y fakes

- **Dependencias externas:** Ninguna.
- **Fakes requeridos:** No aplica.

## Secciones relacionadas y referencias

- Relacionado con: [01 — Interfaces](../01-go-language/interfaces/README.md), [11 — API REST de notas](../11-web-development/notes-api/README.md) y [13 — Resiliencia](../13-resilience-scalability/README.md).
- **Bibliografía:** [Libro 01 — *Learning Go*](../references/books.md) (Cap. 05, 07, 08 y 09); [Libro 06 — *100 Go Mistakes*](../references/books.md) (Cap. 01, 05 y 06).
