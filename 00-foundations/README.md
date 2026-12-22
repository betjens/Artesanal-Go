# 00 — Fundamentos (`00-foundations`)

## Objetivo pedagógico

Comprender cómo se organiza un módulo Go, cómo se compila y ejecuta un paquete `main` reproducible y qué herramientas del ecosistema estándar intervienen desde el primer binario.

## Conceptos y orden recomendado

| Orden | Concepto | Nivel | Estado |
|---|---|---|---|
| 1 | [Primer programa Go](first-program/README.md) | Fundamentos | Implementado y probado |
| 2 | Tooling, `embed.FS` y build tags | Profundización | Planificado (Hito 2) |

## Prerrequisitos

- Go `1.27` instalado y verificado con `go version`.
- Lectura inicial del [README raíz](../README.md).

## Casos de uso

- Puntos de entrada (`cmd/` o paquetes `main`) de herramientas CLI, workers y microservicios HTTP.
- Verificación rápida del toolchain y estructura de módulos antes de construir paquetes de dominio.

## Pensamiento de arquitectura

El paquete `main` debe actuar exclusivamente como **raíz de composición (Composition Root)**: lee configuración del entorno, instancia adaptadores concretos, inyecta dependencias en los paquetes internos y gestiona señales de cierre. Poner lógica de negocio directamente en `main` impide reutilizarla y dificulta las pruebas unitarias.

## Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
go run ./00-foundations/first-program
go test -cover ./00-foundations/...
```

## Dependencias externas y fakes

- **Dependencias externas:** Ninguna (100 % biblioteca estándar).
- **Fakes requeridos:** No aplica; no interactúa con servicios externos.

## Secciones relacionadas y referencias

- Siguiente paso: [01 — Lenguaje Go](../01-go-language/README.md) y [05 — Testing y calidad](../05-testing-quality/README.md).
- **Bibliografía:** [Libro 01 — *Learning Go*](../references/books.md) (Cap. 01 y Cap. 10–11); [Libro 06 — *100 Go Mistakes*](../references/books.md) (Cap. 01: organización de proyecto).
