# Modelo e indice secundario

## Objetivo

`Product` es el modelo. `Catalog.byID` guarda la copia principal y `Catalog.byName` permite encontrar el ID por nombre sin recorrer todos los productos.

## Ejecucion y verificacion

```sh
go run ./07-data-models-storage/model-index
go test ./07-data-models-storage/model-index
```

Salida esperada:

```text
product: coffee (500 cents)
```

## Como funciona

Al insertar o renombrar un producto, el catalogo actualiza el modelo y el indice. Si el nombre ya pertenece a otro ID, rechaza la escritura antes de cambiar cualquiera de las estructuras.

## Uso y arquitectura

Un indice secundario ayuda a resolver consultas frecuentes por un campo que no es la clave principal. A cambio, cada insercion, cambio y eliminacion debe mantenerlo sincronizado y consume memoria adicional.

Esta implementacion es local y no es segura para acceso concurrente. Una base de datos real persiste el indice y administra sus cambios como parte de sus operaciones.

## Errores comunes

- Actualizar la tabla principal y olvidar el indice secundario.
- Agregar indices para consultas que casi no se ejecutan sin medir el coste de escritura.

## Relacionado

- [Transacciones](../../08-data-systems/transaction-simulation/README.md)

## Referencias

- [Indices en PostgreSQL](https://www.postgresql.org/docs/current/indexes.html)
- [Acceso a bases relacionales desde Go](https://go.dev/doc/database/)
