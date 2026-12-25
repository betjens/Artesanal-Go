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

- **Pruebas dirigidas por tablas y subtests (`t.Run`):** verificación exhaustiva de matrices de permisos, reglas fiscales y casos límite de validación con aislamiento diagnóstico en pipelines de CI.
- **Fuzzing basado en propiedades (`testing.F`):** descubrimiento automático de entradas UTF-8 anómalas, desbordamientos o violaciones de idempotencia en parsers, normalizadores y decodificadores expuestos a tráfico público.
- **Microbenchmarks de regresiones (`testing.B` + `-benchmem`):** control cuantitativo de latencia (`ns/op`) y asignaciones en el heap (`allocs/op`) al modificar rutas críticas de serialización o formateo.
- **Contratos HTTP en memoria (`net/http/httptest`):** prueba integral de enrutamiento `ServeMux`, cadenas de middlewares, códigos de estado y cuerpos JSON en microsegundos sin abrir sockets TCP reales.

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
