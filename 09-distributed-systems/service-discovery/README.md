# Descubrimiento de servicios y round-robin

## Objetivo

`Registry` conserva una lista local de destinos. `Next` los entrega por turnos y un mutex protege registro, baja y seleccion concurrente.

## Ejecucion y verificacion

```sh
go run ./09-distributed-systems/service-discovery
go test ./09-distributed-systems/service-discovery
```

Salida esperada:

```text
route: service-a
route: service-b
route: service-a
```

## Uso y arquitectura

El registro responde que destinos conoce; round-robin elige uno de ellos. En un servicio real, el registro tambien necesita origen de datos, expiracion o health checks. Este ejemplo no envia trafico ni comprueba disponibilidad.

## Errores comunes

- Tratar una direccion registrada como un servicio necesariamente saludable.
- Usar round-robin sin considerar carga, peso o capacidad.
- Actualizar una lista compartida sin sincronizacion.

## Relacionado

- [Quorum](../quorum/README.md)
- [Particionado y replicacion](../../08-data-systems/partition-replication/README.md)

## Referencias

- [Effective Go: sincronizacion](https://go.dev/doc/effective_go#sharing)
- [Paquete sync](https://pkg.go.dev/sync)
