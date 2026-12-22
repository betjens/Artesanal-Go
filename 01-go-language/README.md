# 01 — Lenguaje Go (`01-go-language`)

## Objetivo pedagógico

Dominar las construcciones centrales de Go para expresar reglas de control de flujo limpias y desacoplar comportamiento mediante interfaces implícitas diseñadas desde el consumidor.

## Conceptos y orden recomendado

| Orden | Concepto | Nivel | Estado |
|---|---|---|---|
| 1 | [Control de flujo](control-flow/README.md) | Fundamentos | Implementado y probado |
| 2 | [Interfaces](interfaces/README.md) | Profundización | Implementado y probado |
| 3 | Strings, runas, UTF-8, shadowing y composición de interfaces | Profundización / Avanzado | Planificado (Hito 2) |

## Prerrequisitos

- [00 — Fundamentos](../00-foundations/README.md).

## Casos de uso

- Reglas de negocio deterministas sin anidamiento excesivo (*early return* y `switch` sin expresión).
- Definición de contratos mínimos entre handlers HTTP, lógica de aplicación y almacenes de datos.

## Pensamiento de arquitectura

En Go las interfaces se satisfacen de manera **implícita**. Esto invierte el flujo tradicional: el paquete consumidor define una interfaz de 1 a 3 métodos con exactamente lo que necesita, en lugar de depender de una gran interfaz exportada por el proveedor (*interface pollution*). Así se reduce el acoplamiento y los tests pueden inyectar fakes ligeros sin frameworks de mocking.

## Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
go run ./01-go-language/control-flow
go run ./01-go-language/interfaces
go test -cover ./01-go-language/...
```

## Dependencias externas y fakes

- **Dependencias externas:** Ninguna.
- **Fakes requeridos:** No aplica (esta sección enseña precisamente el mecanismo de interfaces con el que se construyen fakes en secciones posteriores).

## Secciones relacionadas y referencias

- Relacionado con: [02 — Estructuras de datos y memoria](../02-data-structures-memory/README.md), [03 — Tipos, funciones y errores](../03-types-functions-errors/README.md) y [11 — Desarrollo web](../11-web-development/README.md).
- **Bibliografía:** [Libro 01 — *Learning Go*](../references/books.md) (Cap. 02, 04 y 07); [Libro 06 — *100 Go Mistakes*](../references/books.md) (Cap. 01, 03 y 04); [Libro 07 — *Cloud Native Go*](../references/books.md) (Cap. 2 y 3).
