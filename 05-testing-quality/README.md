# 05 — Testing y calidad (`05-testing-quality`)

> 🌐 **Idioma / Language:** **Español** | [English](README.en.md)

## Objetivo pedagógico

Construir una red de verificación determinista y rápida utilizando únicamente el paquete `testing` y `net/http/httptest`: pruebas dirigidas por tablas, subtests, pruebas HTTP en memoria, fuzzing basado en propiedades, benchmarks y análisis estático.

## Conceptos y orden recomendado

| Orden | Concepto | Nivel | Estado |
|---|---|---|---|
| 1 | [Flujo de pruebas y calidad](quality-workflow/README.md) | Fundamentos / Profundización | Implementado y probado |
| 2 | [Pruebas HTTP en memoria](http-testing/README.md) | Profundización | Implementado y probado |

## Prerrequisitos

- [01 — Lenguaje Go](../01-go-language/README.md) y [03 — Tipos, funciones y errores](../03-types-functions-errors/README.md).

## Casos de uso

- Validación exhaustiva de parsers, normalizadores y reglas de negocio mediante tablas de casos límite y fuzzing.
- Pruebas de integración rápida de rutas HTTP, middlewares, códigos de estado y serialización sin abrir puertos TCP reales ni depender de la red del sistema operativo.

## Pensamiento de arquitectura

La facilidad de prueba es un indicador directo del desacoplamiento arquitectónico. Separar las reglas puras del adaptador HTTP y utilizar interfaces pequeñas permite verificar el 95 % de los escenarios en milisegundos con `httptest.NewRecorder` y fakes deterministas, reservando las pruebas de proceso completo para validar el ensamblaje final.

## Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
go test -cover ./05-testing-quality/...
go test -run '^$' -fuzz FuzzNormalizeLabel -fuzztime 2s ./05-testing-quality/quality-workflow
go test -run '^$' -bench . -benchmem ./05-testing-quality/quality-workflow
```

## Dependencias externas y fakes

- **Dependencias externas:** Ninguna (usa `testing` y `net/http/httptest` de la biblioteca estándar).
- **Fakes requeridos:** `httptest.ResponseRecorder` actúa como consumidor HTTP controlado en memoria.

## Secciones relacionadas y referencias

- Relacionado con: [06 — Rendimiento](../06-performance/README.md), [11 — Desarrollo web](../11-web-development/README.md) y [15 — Configuración y despliegue](../15-configuration-deployment/README.md).
- **Bibliografía:** [Libro 01 — *Learning Go*](../references/books.md) (Cap. 11 y 15); [Libro 04 — *Efficient Go*](../references/books.md) (Cap. 06 y 07); [Libro 06 — *100 Go Mistakes*](../references/books.md) (Cap. 10); [Libro 08 — *Let's Go*](../references/books.md) (Cap. 13).
