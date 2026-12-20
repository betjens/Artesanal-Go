# Arrays, slices y maps

## Objetivo

Comparar un array de longitud fija, un slice redimensionable, un map de pares clave-valor y un puntero. Los arrays se copian al asignarlos. Los slices describen una parte de un array subyacente y pueden compartirlo; `append` puede usar almacenamiento existente o crear otro. Un map distingue una clave ausente con el segundo valor de retorno. Un puntero permite que una función acceda a una variable del llamador.

## Ejecución y verificación

```sh
go run ./02-data-structures-memory/collections
go test ./02-data-structures-memory/collections
```

Salida esperada:

```text
array original: Go
tags: [go slices]
quantity: 3
book stock: 3
```

## Uso y arquitectura

Slices y maps son estructuras habituales para colecciones en memoria. Los punteros sirven cuando una operación debe modificar un valor del llamador. El paquete que posee la colección debe definir las reglas de mutación y validar si una clave ausente es distinta de un valor cero.

## Errores comunes

- Suponer que `append` siempre modifica el mismo array.
- Tratar el valor cero de un map como prueba de que una clave existe; usar la forma `value, ok := m[key]`.

## Referencias

- [Especificación del lenguaje Go: tipos slice y map](https://go.dev/ref/spec#Slice_types)
- [Effective Go: arrays y slices](https://go.dev/doc/effective_go#arrays)
