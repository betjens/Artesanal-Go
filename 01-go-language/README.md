# 01 — Lenguaje Go (`01-go-language`)

> 🌐 **Idioma / Language:** **Español** | [English](README.en.md)

## Objetivo pedagógico

Dominar las construcciones centrales de Go para expresar reglas de control de flujo limpias sin errores de *shadowing* ni copias inadvertidas en `for-range`, manipular texto Unicode/UTF-8 con seguridad y desacoplar comportamiento mediante interfaces implícitas evitando trampas de punteros `nil` tipados.

## Conceptos y orden recomendado

| Orden | Concepto | Nivel | Estado |
|---|---|---|---|
| 1 | [Control de flujo, alcance y `for-range`](control-flow/README.md) | Fundamentos | Implementado y probado |
| 2 | [Strings, runas y UTF-8](strings-runes-utf8/README.md) | Fundamentos / Profundización | Implementado y probado |
| 3 | [Interfaces, composición y trampa de `nil`](interfaces/README.md) | Profundización | Implementado y probado |

## Prerrequisitos

- [00 — Fundamentos](../00-foundations/README.md).

## Casos de uso

- Reglas de negocio deterministas sin anidamiento excesivo (*early return*, etiquetas limpias y `switch` sin expresión).
- Validación y recorte seguro de cadenas multilingües UTF-8 sin corromper secuencias multibyte ni retener buffers gigantes.
- Definición de contratos mínimos entre handlers HTTP, lógica de aplicación y almacenes de datos.

## Pensamiento de arquitectura

En Go las interfaces se satisfacen de manera **implícita**. Esto invierte el flujo tradicional: el paquete consumidor define una interfaz pequeña (1 a 3 métodos) con exactamente lo que necesita, en lugar de depender de una gran interfaz exportada por el proveedor (*interface pollution*). Combinar contratos pequeños con retornos explícitos `nil` evita acoplamientos innecesarios y fallos en tiempo de ejecución.

## Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
go run ./01-go-language/control-flow
go run ./01-go-language/strings-runes-utf8
go run ./01-go-language/interfaces
go test -cover ./01-go-language/...
```

## Dependencias externas y fakes

- **Dependencias externas:** Ninguna.
- **Fakes requeridos:** No aplica (esta sección enseña el mecanismo de interfaces con el que se construyen los fakes del resto del repositorio).

## Secciones relacionadas y referencias

- Relacionado con: [02 — Estructuras de datos y memoria](../02-data-structures-memory/README.md), [03 — Tipos, funciones y errores](../03-types-functions-errors/README.md) y [11 — Desarrollo web](../11-web-development/README.md).
- **Bibliografía:** [Libro 01 — *Learning Go*](../references/books.md) (Cap. 02, 03, 04 y 07); [Libro 06 — *100 Go Mistakes*](../references/books.md) (Cap. 01, 03, 04 y 06); [Libro 07 — *Cloud Native Go*](../references/books.md) (Cap. 2 y 3).
