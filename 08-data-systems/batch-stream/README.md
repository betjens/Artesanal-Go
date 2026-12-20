# Procesamiento batch y stream

## Objetivo

Aplicar los mismos eventos desde una lista finita o desde un canal. Ambos metodos acumulan cambios por clave y deben producir el mismo estado.

## Ejecucion y verificacion

```sh
go run ./08-data-systems/batch-stream
go test ./08-data-systems/batch-stream
```

Salida esperada:

```text
orders: batch=5 stream=5
```

## Como funciona

`processBatch` recorre un slice disponible por completo. `processStream` consume el canal hasta que el productor lo cierra, por lo que puede procesar eventos a medida que llegan.

## Uso y arquitectura

Batch sirve cuando se dispone de un conjunto acotado y se acepta esperar a procesarlo. Stream es util cuando importa reaccionar a eventos continuos. El ejemplo mantiene todo el estado en memoria y no define retencion, reintentos ni persistencia.

## Errores comunes

- Olvidar cerrar el canal y dejar al consumidor esperando.
- Tratar el procesamiento de eventos como exactamente una vez sin definir persistencia e idempotencia.

## Relacionado

- [Particionado y replicacion](../partition-replication/README.md)

## Referencias

- [Canales en A Tour of Go](https://go.dev/tour/concurrency/2)
- [Acceso a bases relacionales desde Go](https://go.dev/doc/database/)
