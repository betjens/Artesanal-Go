# Flujo de pruebas y calidad

## Objetivo

Este paquete muestra tests unitarios con tabla y subtests, un objetivo de fuzzing y un benchmark sobre una funcion determinista. Cada prueba comprueba un comportamiento observable.

## Ejecucion y verificacion

```sh
go run ./05-testing-quality/quality-workflow
go test ./05-testing-quality/quality-workflow
go test -fuzz=FuzzNormalizeLabel -fuzztime=2s ./05-testing-quality/quality-workflow
go test -bench=. -benchmem ./05-testing-quality/quality-workflow
```

Salida del programa:

```text
artesanal go
```

## Como funciona

- El test de tabla cubre entradas normales, vacias y ya normalizadas.
- El fuzz test verifica que la funcion conserva su contrato para entradas generadas y que aplicar la normalizacion dos veces no cambia el resultado.
- El benchmark repite la misma operacion para medir tiempo y asignaciones; no demuestra rendimiento de una aplicacion completa.

## Uso y arquitectura

Los tests unitarios son adecuados para reglas deterministas que no necesitan red, disco ni servicios externos. La funcion medida queda aislada para que el resultado no dependa de infraestructura.

## Flujo de calidad

- `make test`: tests normales.
- `make test-race`: detector de carreras.
- `make coverage`: cobertura por paquete.
- `make bench`: benchmarks.
- `make vet`: analisis estatico de Go.
- `make check`: formato, vet y tests.

`make test-race` requiere CGO habilitado y un compilador C en Windows y Linux. [Requisitos oficiales del detector de carreras](https://go.dev/doc/articles/race_detector#Requirements).

## Errores comunes

- Tratar cobertura como prueba de que todos los casos son correctos.
- Comparar benchmarks de ejecuciones distintas sin controlar el entorno.
- Usar fuzzing sin una propiedad verificable para la salida.

## Relacionado

- [Pruebas HTTP](../http-testing/README.md)

## Referencias

- [Testing en Go](https://go.dev/doc/tutorial/add-a-test)
- [Fuzzing en Go](https://go.dev/doc/security/fuzz/)
- [Go test](https://pkg.go.dev/cmd/go#hdr-Test_packages)
