# Aislamiento MVCC, Lost Updates y Write Skew (`mvcc-isolation-anomalies`)

> 🌐 **Idioma / Language:** **Español** | [English](README.en.md)

## 1. Definición y por qué existe

La simulación básica [transaction-simulation](../transaction-simulation/README.md) cubría la validación secuencial *todo-o-nada*, pero en bases de datos reales decenas de transacciones se ejecutan **al mismo tiempo**. Según **Libro 05 (*Designing Data-Intensive Applications*, Cap. 08)**, los motores modernos utilizan **MVCC (*Multi-Version Concurrency Control*)** para que los lectores observen una instantánea consistente sin bloquear a los escritores, diferenciando niveles de aislamiento frente a anomalías concurrentes como **Lost Updates** y **Write Skew**.

## 2. Modelo mental y cómo funciona

En [main.go](main.go) y [main_test.go](main_test.go):
1. **Instantáneas MVCC (`Begin`, `Get`):**
   - Cada `Commit` incrementa un número de secuencia monotónico `commitSeq` y **añade** una nueva versión `{commitSeq, value}` sin sobrescribir las anteriores.
   - Una transacción iniciada en `snapshotSeq = 5` ignora cualquier versión con `commitSeq > 5`: ve el mundo congelado exactamente en el instante `5` sin tomar bloqueos de lectura.
2. **Prevención de *Lost Updates* (*First-Committer-Wins*):**
   - Dos transacciones leen `counter = 10` en `snapshotSeq = 1` e intentan escribir `11` y `12` sobre la **misma clave**.
   - Al hacer `Commit`, `IsolationSnapshot` comprueba si alguna clave del `writeSet` recibió una versión `> snapshotSeq`: la primera gana (`commitSeq = 2`) y la segunda aborta con `ErrSerializationConflict` para que el llamador reintente leyendo `11`.
3. **La anomalía *Write Skew* y por qué *Snapshot Isolation* NO basta:**
   - Escenario clásico de *DDIA Cap. 08*: `doctor:alice = on` y `doctor:bob = on`, con la invariante *"al menos 1 médico debe quedar de guardia"*.
   - `txAlice` y `txBob` leen **ambas claves** en el mismo snapshot (ven 2 médicos activos). `txAlice` escribe `doctor:alice = off` y `txBob` escribe `doctor:bob = off`.
   - Como sus `writeSet` son **disjuntos** (`alice` vs `bob`), *Snapshot Isolation* puro permite que **ambas hagan commit**, violando la regla de negocio (quedan `0` médicos de guardia).
   - **`IsolationSerializable` (modelo SSI):** rastrea también el `readSet`. Cuando `txBob` intenta confirmar, detecta que una clave de la que dependía su premisa (`doctor:alice`) cambió desde `snapshotSeq`, abortando con `ErrSerializationConflict` y preservando la invariante.

## 3. Casos de uso

- **Lecturas consistentes sin bloqueo mediante instantáneas MVCC (`snapshotSeq`):** generación de extractos bancarios mensuales, auditorías multi-tabla y backups lógicos consistentes que leen un punto fijo en el tiempo sin bloquear las escrituras transaccionales en curso.
- **Prevención de *Lost Updates* (*First-Committer-Wins* en `IsolationSnapshot`):** actualización concurrente del saldo de un monedero, canje de cupones promocionales o edición simultánea de un documento donde el segundo escritor debe recibir conflicto y reintentar sobre el valor nuevo.
- **Protección contra *Write Skew* con `IsolationSerializable` (SSI):** invariantes de negocio que dependen de múltiples filas leídas (turnos médicos mínimos de guardia, reservas de salas/vuelos sin solapamiento horario o límites de crédito compartidos entre tarjetas adicionales), combinadas con bucle de reintento ante `ErrSerializationConflict` (`SQLSTATE 40001`).

## 4. Pensamiento arquitectónico, límites y trade-offs

- **Optimista (SSI) vs Pesimista (`SELECT ... FOR UPDATE` / 2PL):** SSI no bloquea lectores y rinde excelente bajo baja o moderada contención, pero exige que la capa de aplicación esté preparada para **reintentar la transacción completa** cuando recibe un error de serialización (`SQLSTATE 40001` en PostgreSQL).
- **Límites de la simulación en memoria:** un motor MVCC de producción incluye además recolección de versiones obsoletas (*vacuuming* cuando ninguna transacción activa tiene `snapshotSeq` antiguo), detección de *phantoms* sobre predicados de rango (*index-range locks*) y un WAL durable en disco.

## 5. Incorrecto vs Correcto (*Bad vs Good*)

```go
// INCORRECTO: ejecutar un ciclo Read-Check-Write sobre múltiples filas bajo Read Committed o Snapshot Isolation
// asumiendo que "como está dentro de una transacción SQL" no puede violarse la invariante cruzada (Write Skew!).

// CORRECTO: usar aislamiento SERIALIZABLE (o materializar/bloquear explícitamente el recurso compartido)
// y manejar el error ErrSerializationConflict reintentando la transacción desde Begin().
```

### Errores frecuentes
- Confiar en que `REPEATABLE READ` de PostgreSQL (que implementa *Snapshot Isolation*) impide *Write Skew* (en PostgreSQL debes pedir `ISOLATION LEVEL SERIALIZABLE` explícitamente para activar SSI).
- No limpiar ni limitar transacciones abiertas de larga duración, impidiendo que un motor MVCC recolecte versiones antiguas.

## 6. Cuándo usarlo / Cuándo evitarlo

- **Usar *Snapshot Isolation*:** para lecturas/reportes consistentes y actualizaciones sobre una única fila con detección de *lost updates*.
- **Usar *Serializable (SSI)*:** siempre que una decisión de escritura dependa de una premisa leída sobre **otras** filas que podrían mutar concurrentemente.

## 7. Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
go run ./08-data-systems/mvcc-isolation-anomalies
go test -v -cover ./08-data-systems/mvcc-isolation-anomalies
```

Salida esperada:

```text
tx1-err=<nil> tx2-conflict=true
```

## 8. Relacionado y referencias bibliográficas

- **Prerrequisito:** [Simulación de transacciones](../transaction-simulation/README.md).
- **Siguiente paso:** [Replicación asíncrona, lag y conflictos](../async-replication-conflicts/README.md).
- **Libros de referencia ([catálogo](../../references/books.md)):**
  - **Libro 05 — *Designing Data-Intensive Applications***: Cap. 08 (*Snapshot Isolation and Repeatable Read, Preventing Lost Updates, Write Skew and Phantoms, Serializable Snapshot Isolation*).
