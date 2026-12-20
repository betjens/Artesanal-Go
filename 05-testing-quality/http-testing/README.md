# Pruebas HTTP

## Objetivo

Probar un handler HTTP junto con el mux y la regla de saludo. `httptest.NewRequest` y `httptest.NewRecorder` ejecutan el flujo en memoria, sin abrir un puerto.

## Ejecucion y verificacion

```sh
go run ./05-testing-quality/http-testing
go test ./05-testing-quality/http-testing
```

Al ejecutar el programa, el servidor escucha en `localhost:8080`. Prueba la ruta con `GET /hello?name=Ada`; la respuesta es `Hello, Ada`.

## Uso y arquitectura

Separar la regla `greet` del manejo HTTP deja la regla simple y permite probar el endpoint en el limite de transporte. La prueba ensambla mux, validacion y regla, por lo que comprueba la integracion entre esas partes.

## Errores comunes

- Probar solo la funcion de dominio y dejar sin verificar status y rutas HTTP.
- Abrir un puerto real en un test que puede usar los helpers de `httptest`.

## Relacionado

- [Flujo de pruebas y calidad](../quality-workflow/README.md)

## Referencias

- [httptest](https://pkg.go.dev/net/http/httptest)
- [Testing en Go](https://go.dev/doc/tutorial/add-a-test)
