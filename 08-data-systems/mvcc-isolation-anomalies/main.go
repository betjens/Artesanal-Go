// ES: Paquete main que implementa un almacen transaccional MVCC comparando Snapshot Isolation frente a Serializable (SSI).
// EN: Package main implementing an MVCC transactional store comparing Snapshot Isolation against Serializable (SSI).
package main

import (
	"errors"
	"fmt"
	"slices"
	"sync"
)

// ES: IsolationLevel selecciona entre Snapshot Isolation puro y Serializable Snapshot Isolation (SSI).
// EN: IsolationLevel selects between pure Snapshot Isolation and Serializable Snapshot Isolation (SSI).
type IsolationLevel int

const (
	// ES: IsolationSnapshot detecta conflictos write-write (First-Committer-Wins) pero permite anomalias Write Skew.
	// EN: IsolationSnapshot detects write-write conflicts (First-Committer-Wins) but allows Write Skew anomalies.
	IsolationSnapshot IsolationLevel = iota
	// ES: IsolationSerializable aborta tambien cuando el readSet fue modificado concurrentemente, previniendo Write Skew.
	// EN: IsolationSerializable also aborts when the readSet was concurrently modified, preventing Write Skew.
	IsolationSerializable
)

// ES: ErrSerializationConflict indica que otra transaccion concurrente invalido el conjunto leido o escrito.
// EN: ErrSerializationConflict indicates that a concurrent transaction invalidated the read or write set.
var ErrSerializationConflict = errors.New("serialization conflict: retry transaction")

// ES: versionedValue asocia un valor inmutable con el numero de secuencia en que hizo commit.
// EN: versionedValue pairs an immutable value with the commit sequence number when it was published.
type versionedValue struct {
	commitSeq uint64
	value     string
}

// ES: MVCCStore conserva cadenas de versiones inmutables por clave ordenadas por secuencia de commit.
// EN: MVCCStore maintains per-key immutable version chains ordered by commit sequence.
type MVCCStore struct {
	mu        sync.Mutex
	commitSeq uint64
	versions  map[string][]versionedValue
}

// ES: NewMVCCStore crea un motor transaccional MVCC vacio en memoria.
// EN: NewMVCCStore creates an empty in-memory MVCC transactional engine.
func NewMVCCStore() *MVCCStore {
	return &MVCCStore{versions: make(map[string][]versionedValue)}
}

// ES: Tx representa una transaccion en curso ejecutandose sobre una instantanea fija snapshotSeq.
// EN: Tx represents an in-flight transaction executing against a fixed snapshotSeq point-in-time view.
type Tx struct {
	store       *MVCCStore
	isolation   IsolationLevel
	snapshotSeq uint64
	readSet     map[string]struct{}
	writeSet    map[string]string
	closed      bool
}

// ES: Begin inicia una nueva transaccion fijando el ultimo numero de secuencia confirmado como instantanea consistente.
// EN: Begin starts a new transaction pinning the latest committed sequence number as its consistent snapshot.
func (store *MVCCStore) Begin(level IsolationLevel) *Tx {
	store.mu.Lock()
	defer store.mu.Unlock()
	return &Tx{
		store:       store,
		isolation:   level,
		snapshotSeq: store.commitSeq,
		readSet:     make(map[string]struct{}),
		writeSet:    make(map[string]string),
	}
}

// ES: Get registra la clave en readSet, lee primero escrituras propias y luego la version mas reciente <= snapshotSeq.
// EN: Get records the key in readSet, checks own uncommitted writes first, and then finds the latest version <= snapshotSeq.
func (tx *Tx) Get(key string) (string, bool) {
	// ES: Registramos la dependencia de lectura y verificamos si la transaccion ya modifico esta clave.
	// EN: Record the read dependency and check whether this transaction already buffered a write for the key.
	tx.readSet[key] = struct{}{}
	if ownVal, ok := tx.writeSet[key]; ok {
		return ownVal, true
	}

	// ES: Buscamos hacia atras en el historial MVCC la ultima version visible para nuestra instantanea.
	// EN: Scan backward through MVCC history for the latest version visible to our snapshot.
	tx.store.mu.Lock()
	defer tx.store.mu.Unlock()
	history := tx.store.versions[key]
	for _, h := range slices.Backward(history) {
		if h.commitSeq <= tx.snapshotSeq {
			return h.value, true
		}
	}
	return "", false
}

// ES: Set almacena una escritura pendiente en el buffer aislado de la transaccion.
// EN: Set buffers a pending write inside the transaction's isolated write set.
func (tx *Tx) Set(key, value string) {
	tx.writeSet[key] = value
}

// ES: Commit valida conflictos write-write (Snapshot) y read-write (Serializable) antes de publicar nuevas versiones.
// EN: Commit validates write-write (Snapshot) and read-write (Serializable) conflicts before publishing new versions.
func (tx *Tx) Commit() error {
	// ES: Evitamos doble cierre y finalizamos rapido para transacciones de solo lectura.
	// EN: Guard against double close and fast-path read-only transactions.
	if tx.closed {
		return errors.New("transaction already closed")
	}
	tx.closed = true
	if len(tx.writeSet) == 0 {
		return nil
	}

	tx.store.mu.Lock()
	defer tx.store.mu.Unlock()

	// ES: 1. Regla First-Committer-Wins sobre writeSet: previene Lost Updates en ambos niveles de aislamiento.
	// EN: 1. First-Committer-Wins rule on writeSet: prevents Lost Updates across both isolation levels.
	for key := range tx.writeSet {
		if tx.store.modifiedSince(key, tx.snapshotSeq) {
			return ErrSerializationConflict
		}
	}

	// ES: 2. En IsolationSerializable, abortamos tambien si alguna clave leida cambio desde nuestra instantanea (Write Skew).
	// EN: 2. Under IsolationSerializable, also abort if any key in readSet changed since our snapshot (Write Skew).
	if tx.isolation == IsolationSerializable {
		for key := range tx.readSet {
			if tx.store.modifiedSince(key, tx.snapshotSeq) {
				return ErrSerializationConflict
			}
		}
	}

	// ES: Publicamos atomicamente todas las escrituras bajo un nuevo numero de secuencia global.
	// EN: Atomically publish all buffered writes under a new global commit sequence number.
	tx.store.commitSeq++
	seq := tx.store.commitSeq
	for key, val := range tx.writeSet {
		tx.store.versions[key] = append(tx.store.versions[key], versionedValue{
			commitSeq: seq,
			value:     val,
		})
	}
	return nil
}

// ES: modifiedSince informa si la clave recibio algun commit posterior a la instantanea indicada.
// EN: modifiedSince reports whether the key received any commit newer than the given snapshot sequence.
func (store *MVCCStore) modifiedSince(key string, snapshot uint64) bool {
	history := store.versions[key]
	if len(history) == 0 {
		return false
	}
	return history[len(history)-1].commitSeq > snapshot
}

// ES: main reproduce el escenario clasico de guardias medicas donde SSI bloquea la anomalia Write Skew.
// EN: main reproduces the classic on-call doctors scenario where SSI prevents the Write Skew anomaly.
func main() {
	// ES: Sembramos dos medicos activos en la guardia inicial.
	// EN: Seed two active on-call doctors for the initial shift.
	store := NewMVCCStore()
	seed := store.Begin(IsolationSerializable)
	seed.Set("doctor:alice", "on-call")
	seed.Set("doctor:bob", "on-call")
	_ = seed.Commit()

	// ES: Dos transacciones concurrentes leen ambos estados e intentan darse de baja simultaneamente.
	// EN: Two concurrent transactions read both states and attempt to go off-call simultaneously.
	tx1 := store.Begin(IsolationSerializable)
	tx2 := store.Begin(IsolationSerializable)
	_, _ = tx1.Get("doctor:alice")
	_, _ = tx1.Get("doctor:bob")
	_, _ = tx2.Get("doctor:alice")
	_, _ = tx2.Get("doctor:bob")

	// ES: El primer commit triunfa y el segundo es rechazado por conflicto de serializacion SSI.
	// EN: The first commit succeeds while the second is rejected due to an SSI serialization conflict.
	tx1.Set("doctor:alice", "off")
	tx2.Set("doctor:bob", "off")
	err1 := tx1.Commit()
	err2 := tx2.Commit()
	fmt.Printf("tx1-err=%v tx2-conflict=%t\n", err1, errors.Is(err2, ErrSerializationConflict))
}
