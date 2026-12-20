# Worker pool y cancelacion

## Objetivo

Un numero fijo de workers recibe trabajos por un canal, calcula un resultado y lo entrega por otro canal. `context.Context` permite detener workers; `WaitGroup` cierra la salida cuando todos terminan.

## Ejecucion y verificacion

```sh
go run ./04-concurrency/worker-pool
go test ./04-concurrency/worker-pool
go test -race ./04-concurrency/worker-pool
```

Salida esperada:

```text
jobs: 4 result-sum: 20
```

El orden de resultados puede variar; la cantidad y suma permanecen iguales.

## Como funciona

La entrada se cierra al terminar de publicar trabajos. Los workers revisan el contexto al esperar una entrada y al intentar enviar un resultado. La goroutine coordinadora espera a todos antes de cerrar la salida.

## Uso y arquitectura

Un worker pool limita cuantas tareas se ejecutan a la vez. El llamador mantiene la responsabilidad de cerrar la entrada, consumir resultados o cancelar el contexto si deja de consumir.

Las goroutines son multiplexadas por el runtime sobre threads del sistema operativo. `GOMAXPROCS` limita cuantas CPUs pueden ejecutar codigo Go simultaneamente; no limita el numero de goroutines.

## Errores comunes

- No cerrar el canal de trabajos y dejar workers esperando para siempre.
- Dejar de leer resultados sin cancelar: los workers pueden quedar bloqueados al enviar y filtrarse.
- Crear una goroutine por cada trabajo cuando se necesita limitar concurrencia.
- Esperar datos de un canal que ningun productor puede enviar, provocando un deadlock.

## Relacionado

- [Contador sincronizado](../safe-counter/README.md)

## Referencias

- [Effective Go: goroutines y canales](https://go.dev/doc/effective_go#goroutines)
- [Context](https://pkg.go.dev/context)
- [runtime.GOMAXPROCS](https://pkg.go.dev/runtime#GOMAXPROCS)
