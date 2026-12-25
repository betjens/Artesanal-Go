# 00 — Fundamentos (`00-foundations`)

> 🌐 **Idioma / Language:** **Español** | [English](README.en.md)

## Objetivo pedagógico

Comprender cómo se organiza un módulo Go, cómo se compila y ejecuta un paquete `main` reproducible, cómo incrustar activos estáticos con `embed.FS`, cómo aislar variantes de compilación con *build tags* y cómo consultar metadatos del binario en tiempo de ejecución.

## Conceptos y orden recomendado

| Orden | Concepto | Nivel | Estado |
|---|---|---|---|
| 1 | [Primer programa Go](first-program/README.md) | Fundamentos | Implementado y probado |
| 2 | [Tooling, `embed.FS` y Build Tags](tooling-embed-tags/README.md) | Profundización | Implementado y probado |

## Prerrequisitos

- Go `1.27` instalado y verificado con `go version`.
- Lectura inicial del [README raíz](../README.md).

## Casos de uso

- **Raíz de composición (`package main`):** puntos de entrada en `cmd/<servicio>/main.go` para demonios HTTP, herramientas CLI y workers de colas que cablean configuración y dependencias sin mezclar lógica de dominio.
- **Empaquetado estático (`embed.FS` + `io/fs.FS`):** distribución de migraciones `.sql`, plantillas HTML y esquemas OpenAPI dentro de un único binario inmutable desplegable en contenedores `FROM scratch` o `distroless`.
- **Variantes de compilación (`//go:build`):** aislamiento de adaptadores dependientes del sistema operativo (Linux vs Windows), ediciones recortadas (`-tags=minimal`) o suites de integración pesadas sin contaminar el binario estándar.
- **Inspección de metadatos (`runtime/debug.ReadBuildInfo`):** exposición automática de la versión del compilador Go, ruta del módulo y *commit* VCS en endpoints `/version` o atributos de arranque de telemetría.

## Pensamiento de arquitectura

El paquete `main` debe actuar exclusivamente como **raíz de composición (*Composition Root*)**: lee configuración del entorno, instancia adaptadores concretos (como un `embed.FS` pasado bajo la interfaz `io/fs.FS`), inyecta dependencias en los paquetes internos y gestiona señales de cierre. Poner lógica de negocio directamente en `main` o abrir archivos por rutas relativas frágiles dificulta tanto la reutilización como las pruebas con `testing/fstest.MapFS`.

## Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
go run ./00-foundations/first-program
go run ./00-foundations/tooling-embed-tags
go run -tags minimal ./00-foundations/tooling-embed-tags
go test -cover ./00-foundations/...
go test -tags minimal ./00-foundations/tooling-embed-tags
```

## Dependencias externas y fakes

- **Dependencias externas:** Ninguna (100 % biblioteca estándar).
- **Fakes utilizados:** `testing/fstest.MapFS` en `tooling-embed-tags` para probar lectura y ausencia de archivos en memoria sin depender del disco.

## Secciones relacionadas y referencias

- Siguiente paso: [01 — Lenguaje Go](../01-go-language/README.md) y [05 — Testing y calidad](../05-testing-quality/README.md).
- **Bibliografía:** [Libro 01 — *Learning Go*](../references/books.md) (Cap. 01, 10, 11 y 15); [Libro 06 — *100 Go Mistakes*](../references/books.md) (Cap. 01 y Cap. 10); [Libro 08 — *Let's Go*](../references/books.md) (Cap. 12).
