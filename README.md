# Artesanal Go

Repositorio de aprendizaje práctico sobre Go y backend. Cada dominio reúne explicaciones y ejemplos ejecutables; los proyectos integran conceptos cuando corresponda.

## Requisitos

- Go 1.27
- GNU Make para los comandos de desarrollo

## Inicio

```sh
go test ./...
```

Comandos disponibles:

```sh
make help
make fmt
make vet
make test
make test-race
make coverage
make bench
make check
```

## Estructura

- `00-foundations` a `03-types-functions-errors`: fundamentos del lenguaje y sus tipos.
- `04-concurrency` a `06-performance`: concurrencia, calidad y rendimiento.
- `07-data-models-storage` a `10-networking-communication`: datos, sistemas distribuidos y redes.
- `11-web-development` a `15-configuration-deployment`: backend, seguridad, resiliencia y operación.
- `projects`: aplicaciones que combinan conceptos.
- `references`: fuentes bibliográficas.

Los conceptos se organizan por dominio. Cada concepto tendrá documentación propia y ejemplos solo cuando ayuden a explicar su comportamiento.
