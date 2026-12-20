# Tipos, funciones y errores

## Objetivo

`Age` es un tipo definido con un método. `NewAge` valida su entrada y devuelve un valor junto con un `error`. En Go, el llamador debe comprobar el error antes de usar el resultado.

## Ejecución y verificación

```sh
go run ./03-types-functions-errors/typed-errors
go test ./03-types-functions-errors/typed-errors
```

Salida esperada:

```text
adult: true
```

## Uso y arquitectura

Un constructor puede proteger invariantes de un tipo. El paquete que define la regla de edad posee su validación; quienes lo usan deciden cómo presentar o propagar el error.

## Errores comunes

- Ignorar el `error` y usar un resultado inválido.
- Devolver errores ambiguos que el llamador no puede distinguir.

## Referencias

- [Tutorial oficial: crear un módulo, manejar errores y probar código](https://go.dev/doc/tutorial/create-module)
- [Go Wiki: Errors](https://go.dev/wiki/Errors)
