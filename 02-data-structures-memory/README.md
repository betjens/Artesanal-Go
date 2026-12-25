# 02 — Estructuras de datos y memoria (`02-data-structures-memory`)

> 🌐 **Idioma / Language:** **Español** | [English](README.en.md)

## Objetivo pedagógico

Entender con precisión cómo Go representa y pasa valores en memoria: copias de arrays frente a almacenamiento compartido en slices y maps, control de capacidad con expresiones de tres índices (`s[a:b:c]`), prevención de fugas en el Garbage Collector, receptores `nil`, enumeraciones seguras con `iota` y composición mediante *struct embedding*.

## Conceptos y orden recomendado

| Orden | Concepto | Nivel | Estado |
|---|---|---|---|
| 1 | [Arrays, slices, maps y punteros](collections/README.md) | Fundamentos | Implementado y probado |
| 2 | [Capacidad de slices, aliasing y fugas de memoria](slice-internals-leaks/README.md) | Profundización | Implementado y probado |
| 3 | [Punteros, receptores, `iota` y composición por embedding](pointers-structs-embedding/README.md) | Profundización | Implementado y probado |

## Prerrequisitos

- [01 — Lenguaje Go](../01-go-language/README.md).

## Casos de uso

- **Colecciones nativas y fronteras de mutabilidad (`collections`):** hashes criptográficos de tamaño fijo (`[32]byte`), acumulación dinámica de resultados paginados con slices, índices en memoria con `map` + `comma-ok` y mutación explícita mediante punteros `*T`.
- **Prevención de corrupción y fugas en procesos de larga vida (`slice-internals-leaks`):** vistas acotadas `s[a:b:b]` al exponer sub-slices compartidos, copia desacoplada de cabeceras desde tramas de red de 64 KiB, limpieza con `clear()` al desencolar punteros de sesión y serialización JSON `[]` frente a `null`.
- **Modelado seguro de entidades y receptores (`pointers-structs-embedding`):** estructuras recursivas u opciones tolerantes a punteros `nil`, enumeraciones `iota` con centinela `Unknown = 0` inmunes a valores cero accidentales y decoración de interfaces por *embedding* manteniendo `sync.Mutex` encapsulado en privado.

## Pensamiento de arquitectura

Go pasa **todo por valor**, incluidos los encabezados de slice (`ptr`, `len`, `cap`) y los descriptores de `map`. Cuando un paquete recibe o expone un slice o embebe un struct, define un contrato de propiedad y superficie pública: usar copias defensivas (`copy` / `clear`), acotar capacidad con `s[a:b:b]` y reservar el *struct embedding* solo para comportamientos genuinamente públicos evita efectos colaterales entre módulos.

## Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
go run ./02-data-structures-memory/collections
go run ./02-data-structures-memory/slice-internals-leaks
go run ./02-data-structures-memory/pointers-structs-embedding
go test -cover ./02-data-structures-memory/...
```

## Dependencias externas y fakes

- **Dependencias externas:** Ninguna.
- **Fakes requeridos:** No aplica.

## Secciones relacionadas y referencias

- Relacionado con: [03 — Tipos, funciones y errores](../03-types-functions-errors/README.md), [04 — Concurrencia](../04-concurrency/README.md) y [06 — Rendimiento](../06-performance/README.md).
- **Bibliografía:** [Libro 01 — *Learning Go*](../references/books.md) (Cap. 03, 06 y 07); [Libro 04 — *Efficient Go*](../references/books.md) (Cap. 04); [Libro 06 — *100 Go Mistakes*](../references/books.md) (Cap. 01, 02 y 05).
