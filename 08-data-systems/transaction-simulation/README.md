# Simulación de transacciones (`transaction-simulation`)

> 🌐 **Idioma / Language:** **Español** | [English](README.en.md)

## 1. Definición y por qué existe

Una **transacción** agrupa varias lecturas y escrituras en una única unidad lógica de trabajo para que, ante errores o fallos intermedios, el sistema no quede en un estado parcialmente mutado (por ejemplo, debitar dinero a `alice` sin acreditárselo a `bob`). Esta unidad ilustra la invariante de **atomicidad (*todo o nada*)** en memoria y muestra cómo se traduce al contrato real `sql.Tx` de `database/sql` en Go.

## 2. Modelo mental y cómo funciona

En [main.go](main.go), `transfer(balances, from, to, amount)`:
1. **Validación completa previa a efectos secundarios:** verifica que `amount > 0`, que ambas cuentas existan y que `fromBalance >= amount` **antes** de realizar ninguna escritura en el mapa.
2. **Aplicación atómica secuencial:** solo cuando todas las precondiciones se cumplen actualiza ambos saldos; cualquier error previo devuelve el control dejando `balances` intacto.

## 3. Casos de uso

- **Validación previa *todo-o-nada* en operaciones financieras:** transferencias entre cuentas contables, canje de puntos + emisión de cupón o reserva de stock + creación de pedido donde ningún saldo parcial puede mutar si falla una precondición.
- **Ciclo transaccional seguro con `*sql.Tx` y `defer tx.Rollback()`:** repositorios PostgreSQL/MySQL en Go que ejecutan múltiples sentencias `tx.ExecContext` sobre la misma conexión transaccional garantizando liberación automática de bloqueos ante cualquier retorno temprano por error.
- **Acotación estricta del borde transaccional:** servicios de *checkout* que confirman o abortan la transacción local rápidamente en milisegundos sin mantener conexiones `*sql.Tx` retenidas durante llamadas HTTP lentas a pasarelas externas.

## 4. Pensamiento arquitectónico, `database/sql` y límites frente a ACID

Esta simulación secuencial explica únicamente la **validación todo-o-nada en un hilo único**. **No** implementa las cuatro garantías **ACID** completas de un motor transaccional:
- **Atomicidad ante fallo a mitad de escrituras:** si la segunda escritura pudiese fallar (p. ej. error de red/disco), se requiere un *undo log* o copia transaccional para revertir la primera.
- **Aislamiento (*Isolation*):** dos goroutines ejecutando `transfer` en paralelo sufrirían *lost updates* y carreras sobre el `map` si no hay control de concurrencia (cerrojos 2PL o aislamiento por snapshots MVCC).
- **Durabilidad:** un `map` en RAM se pierde al terminar el proceso.

### Patrón idiomático en Go con `database/sql`

Cuando trabajas contra una base SQL real (o un adaptador transaccional), todas las sentencias deben ejecutarse sobre el mismo `*sql.Tx` y protegerse con `defer tx.Rollback()` (que es seguro e inocuo si `tx.Commit()` ya tuvo éxito):

```go
tx, err := db.BeginTx(ctx, nil)
if err != nil {
    return err
}
defer tx.Rollback()

// IMPORTANTE: usar `tx.ExecContext(ctx, ...)`, NUNCA `db.ExecContext(ctx, ...)` aquí dentro.
if err := debitAccount(ctx, tx, from, amount); err != nil {
    return err
}
if err := creditAccount(ctx, tx, to, amount); err != nil {
    return err
}
return tx.Commit()
```

## 5. Incorrecto vs Correcto (*Bad vs Good*)

```go
// INCORRECTO 1 (en memoria): mutar parte del estado antes de terminar las validaciones.
balances[from] -= amount
if _, ok := balances[to]; !ok {
    return ErrAccountNotFound // ¡El dinero de `from` desapareció sin acreditarse a `to`!
}

// INCORRECTO 2 (en database/sql): mezclar `db.Query` dentro de un `tx` abierto
// ejecuta esa consulta en otra conexión del pool, fuera de la transacción y propensa a deadlocks.
```

### Errores frecuentes
- Olvidar `defer tx.Rollback()`, dejando transacciones abiertas en el pool de conexiones cuando ocurre un retorno temprano por error.
- Mantener transacciones abiertas mientras se llama a APIs HTTP externas lentas, agotando el pool de conexiones y bloqueando filas.

## 6. Cuándo usarlo / Cuándo evitarlo

- **Usar transacciones:** siempre que una invariante de negocio abarque múltiples escrituras o requiera leer y escribir sin interferencia concurrente.
- **Evitar transacciones distribuidas (2PC) entre microservicios distintos** cuando puedan resolverse dentro de un mismo límite transaccional o mediante eventos idempotentes/sagas.

## 7. Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
go run ./08-data-systems/transaction-simulation
go test -v -cover ./08-data-systems/transaction-simulation
```

Salida esperada:

```text
balances: alice=70 bob=50
rollback: balances unchanged
```

## 8. Relacionado y referencias bibliográficas

- **Prerrequisito:** [Tipos definidos y errores](../../03-types-functions-errors/typed-errors/README.md) y [Modelo e índice secundario](../../07-data-models-storage/model-index/README.md).
- **Siguiente paso:** [Procesamiento batch y stream](../batch-stream/README.md).
- **Libros de referencia ([catálogo](../../references/books.md)):**
  - **Libro 05 — *Designing Data-Intensive Applications***: Cap. 08 (*Transactions & Consistency*: ACID properties, multi-object transactions, isolation anomalies).
  - **Libro 08 — *Let's Go***: Cap. 3 (*Transactions and other details* con `database/sql`).
  - **Libro 06 — *100 Go Mistakes***: Cap. 09 (*SQL connection pools & resource cleanup*).
