# Simulacion de transacciones

## Objetivo

El ejemplo transfiere dinero entre dos cuentas. Primero valida todas las condiciones y solo despues modifica los dos saldos; un error deja el estado original intacto.

## Ejecucion y verificacion

```sh
go run ./08-data-systems/transaction-simulation
go test ./08-data-systems/transaction-simulation
```

Salida esperada:

```text
balances: alice=70 bob=50
rollback: balances unchanged
```

## Como funciona

La primera transferencia se acepta. La segunda no tiene fondos suficientes y retorna antes de escribir en el mapa.

## Uso y arquitectura

La simulacion explica la propiedad de todo-o-nada en un proceso secuencial. No implementa aislamiento, durabilidad, bloqueos ni rollback ante una falla durante escrituras.

En codigo Go con una base de datos, `database/sql` ofrece `BeginTx`, metodos sobre `sql.Tx`, `Commit` y `Rollback`. Las operaciones de una transaccion deben ejecutarse mediante ese mismo `sql.Tx`.

```go
tx, err := db.BeginTx(ctx, nil)
if err != nil {
    return err
}
defer tx.Rollback()

// Ejecutar las consultas con tx, no con db.
return tx.Commit()
```

## Errores comunes

- Escribir parte del estado antes de validar todas las condiciones.
- Mezclar consultas en `sql.DB` con consultas de `sql.Tx` dentro de la misma transaccion.

## Relacionado

- [Modelo e indice secundario](../../07-data-models-storage/model-index/README.md)

## Referencias

- [Transacciones con database/sql](https://go.dev/doc/database/execute-transactions)
- [Paquete database/sql](https://pkg.go.dev/database/sql)
