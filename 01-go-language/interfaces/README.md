# Interfaces

## Objetivo

Una interfaz describe un conjunto de métodos. `Rectangle` satisface `Measurable` porque define `Area`; no necesita declarar explícitamente esa relación.

## Ejecución y verificación

```sh
go run ./01-go-language/interfaces
go test ./01-go-language/interfaces
```

Salida esperada: `area: 12`.

## Uso y arquitectura

Una interfaz pequeña permite que una función dependa de la operación que necesita. Conviene definirla junto al código que la consume y añadirla cuando haya más de una implementación o facilite una prueba concreta.

## Errores comunes

- Crear interfaces amplias antes de tener una necesidad real.
- Usar una interfaz cuando una función concreta ya expresa la dependencia suficiente.

## Relacionado

- [Tipos, funciones y errores](../../03-types-functions-errors/typed-errors/README.md)

## Referencias

- [A Tour of Go: interfaces](https://go.dev/tour/methods/9)
- [Especificación del lenguaje Go](https://go.dev/ref/spec#Interface_types)
