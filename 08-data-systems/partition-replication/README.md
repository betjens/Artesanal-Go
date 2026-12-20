# Particionado y replicacion

## Objetivo

El store asigna cada clave a una particion mediante FNV-1a y copia cada escritura a un mapa principal y a una replica local.

## Ejecucion y verificacion

```sh
go run ./08-data-systems/partition-replication
go test ./08-data-systems/partition-replication
```

La salida muestra el numero de particion y el mismo valor en ambas copias.

## Como funciona

El indice de particion es el hash de la clave modulo la cantidad fija de particiones. La escritura actualiza principal y replica antes de retornar; luego las dos lecturas locales coinciden.

## Uso y arquitectura

Particionar divide los datos entre grupos para distribuir almacenamiento o trabajo. Replicar mantiene copias adicionales para disponibilidad o lectura. Este ejemplo solo modela ubicacion y copia: no hay red, fallos, durabilidad ni protocolo de consistencia. Cambiar la cantidad de particiones tambien puede reasignar muchas claves.

## Errores comunes

- Suponer que repartir claves automaticamente replica datos o mejora la disponibilidad.
- Llamar a la simulacion replicacion tolerante a fallas cuando las copias viven en el mismo proceso.
- Confundir una escritura local sincronica con garantias de commit remoto.

## Relacionado

- [Procesamiento batch y stream](../batch-stream/README.md)
- [Simulacion de transacciones](../transaction-simulation/README.md)

## Referencias

- [Particionado de tablas en PostgreSQL](https://www.postgresql.org/docs/current/ddl-partitioning.html)
- [Replicacion en PostgreSQL](https://www.postgresql.org/docs/current/warm-standby.html)
