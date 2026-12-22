package main

import (
	"errors"
	"fmt"
	"sync"
)

// IsolationLevel selecciona entre Snapshot Isolation puro y Serializable Snapshot Isolation (SSI).
type IsolationLevel int

const (
	IsolationSnapshot IsolationLevel = iota
	IsolationSerializable
)

// ErrSerializationConflict indica que otra transaccion concurrente invalido el conjunto escrito o leido.
var ErrSerializationConflict = errors.New("serialization conflict: retry transaction")

type versionedValue struct {
	commitSeq uint64
	value     string
}

// MVCCStore conserva versiones inmutables ordenadas por secuencia de commit.
type MVCCStore struct {
	mu        sync.Mutex
	commitSeq uint64
	versions  map[string][]versionedValue
}

// NewMVCCStore crea un motor transaccional MVCC en memoria.
func NewMVCCStore() *MVCCStore {
	return &MVCCStore{versions: make(map[string][]versionedValue)}
}

// Tx representa una transaccion ejecutandose sobre una instantanea fija `snapshotSeq`.
type Tx struct {
	store       *MVCCStore
	isolation   IsolationLevel
	snapshotSeq uint64
	readSet     map[string]struct{}
	writeSet    map[string]string
	closed      bool
}

// Begin inicia una transaccion tomando el ultimo numero de secuencia confirmado como foto consistente.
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

// Get lee primero las escrituras propias de la transaccion y luego la version <= snapshotSeq.
func (tx *Tx) Get(key string) (string, bool) {
	tx.readSet[key] = struct{}{}
	if ownVal, ok := tx.writeSet[key]; ok {
		return ownVal, true
	}

	tx.store.mu.Lock()
	defer tx.store.mu.Unlock()
	history := tx.store.versions[key]
	for i := len(history) - 1; i >= 0; i-- {
		if history[i].commitSeq <= tx.snapshotSeq {
			return history[i].value, true
		}
	}
	return "", false
}

// Set registra una escritura pendiente en el buffer privado de la transaccion.
func (tx *Tx) Set(key, value string) {
	tx.writeSet[key] = value
}

// Commit valida conflictos write-write (Snapshot) y read-write (Serializable) antes de publicar una nueva version.
func (tx *Tx) Commit() error {
	if tx.closed {
		return errors.New("transaction already closed")
	}
	tx.closed = true
	if len(tx.writeSet) == 0 {
		return nil
	}

	tx.store.mu.Lock()
	defer tx.store.mu.Unlock()

	// 1. First-Committer-Wins sobre writeSet: previene Lost Updates en ambos niveles.
	for key := range tx.writeSet {
		if tx.store.modifiedSince(key, tx.snapshotSeq) {
			return ErrSerializationConflict
		}
	}

	// 2. En IsolationSerializable, aborta tambien si alguna clave LEIDA cambio desde nuestra foto (previene Write Skew).
	if tx.isolation == IsolationSerializable {
		for key := range tx.readSet {
			if tx.store.modifiedSince(key, tx.snapshotSeq) {
				return ErrSerializationConflict
			}
		}
	}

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

func (store *MVCCStore) modifiedSince(key string, snapshot uint64) bool {
	history := store.versions[key]
	if len(history) == 0 {
		return false
	}
	return history[len(history)-1].commitSeq > snapshot
}

func main() {
	store := NewMVCCStore()
	seed := store.Begin(IsolationSerializable)
	seed.Set("doctor:alice", "on-call")
	seed.Set("doctor:bob", "on-call")
	_ = seed.Commit()

	tx1 := store.Begin(IsolationSerializable)
	tx2 := store.Begin(IsolationSerializable)
	_, _ = tx1.Get("doctor:alice")
	_, _ = tx1.Get("doctor:bob")
	_, _ = tx2.Get("doctor:alice")
	_, _ = tx2.Get("doctor:bob")

	tx1.Set("doctor:alice", "off")
	tx2.Set("doctor:bob", "off")
	err1 := tx1.Commit()
	err2 := tx2.Commit()
	fmt.Printf("tx1-err=%v tx2-conflict=%t\n", err1, errors.Is(err2, ErrSerializationConflict))
}
