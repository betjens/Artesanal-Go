# Contador sincronizado

## Objetivo

Varias goroutines incrementan el mismo contador. `sync.Mutex` serializa el acceso al estado; `sync.WaitGroup` permite esperar a que todas terminen.

## Ejecucion y verificacion

```sh
go run ./04-concurrency/safe-counter
go test ./04-concurrency/safe-counter
go test -race ./04-concurrency/safe-counter
```

Salida esperada:

```text
counter: 400
```

## Como funciona

Cada lectura y escritura toma el mismo mutex. El `WaitGroup` coordina el ciclo de vida de las goroutines, pero no protege por si solo el contador.

## Uso y arquitectura

Un mutex resulta adecuado cuando varias goroutines comparten estado mutable. La estructura que posee el estado debe definir y aplicar la sincronizacion.

## Errores comunes

- Incrementar el campo sin bloqueo y crear una data race.
- Olvidar `Done` y dejar que la goroutine principal espere indefinidamente.
- Confundir esperar a las goroutines con proteger la memoria compartida.

## Relacionado

- [Worker pool y cancelacion](../worker-pool/README.md)

## Referencias

- [Modelo de memoria de Go](https://go.dev/ref/mem)
- [Paquete sync](https://pkg.go.dev/sync)
- [Race detector](https://go.dev/doc/articles/race_detector)
