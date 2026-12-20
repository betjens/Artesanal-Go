# Control de flujo

## Objetivo

Este ejemplo presenta constantes, funciones, `for`, `switch` y retornos. En Go, `for` es la única estructura de repetición y `switch` no continúa automáticamente al siguiente caso.

## Ejecución y verificación

```sh
go run ./01-go-language/control-flow
go test ./01-go-language/control-flow
```

Salida esperada:

```text
sum: 15
result: pass
```

## Uso y arquitectura

El control de flujo expresa reglas locales. Mantener cada función enfocada hace que sus límites y casos se puedan probar sin depender de infraestructura externa.

## Errores comunes

- Olvidar un caso límite en una condición o `switch`.
- Escribir funciones que mezclan cálculo, entrada/salida y reglas del dominio.

## Referencias

- [Effective Go](https://go.dev/doc/effective_go)
- [Especificación del lenguaje Go](https://go.dev/ref/spec)
