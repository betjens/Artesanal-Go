# Quorum

## Objetivo

El ejemplo calcula si una cantidad de confirmaciones alcanza una mayoria estricta del conjunto de miembros.

## Ejecucion y verificacion

```sh
go run ./09-distributed-systems/quorum
go test ./09-distributed-systems/quorum
```

Salida esperada:

```text
3 of 5: true
2 of 5: false
```

## Como funciona

Para `n` miembros, la mayoria requiere `n/2 + 1` confirmaciones. La cantidad de confirmaciones tampoco puede exceder el total.

## Uso y arquitectura

Los quorums son umbrales de coordinacion usados por mecanismos de consenso y replicacion. Este ejemplo solo calcula el umbral: no implementa consenso, eleccion de lider, orden de comandos, fallas de red ni recuperacion.

## Errores comunes

- Presentar una votacion por mayoria como un protocolo de consenso completo.
- No definir membresia y supuestos de fallas antes de razonar sobre seguridad.
- Aceptar una cantidad de votos mayor que la cantidad de miembros.

## Relacionado

- [Particionado y replicacion](../../08-data-systems/partition-replication/README.md)
- [Descubrimiento y round-robin](../service-discovery/README.md)

## Referencias

- [Replicacion sincrona y asincrona en PostgreSQL](https://www.postgresql.org/docs/current/warm-standby.html)
