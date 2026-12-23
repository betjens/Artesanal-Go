// ES: Pruebas unitarias de lecturas por instantanea MVCC, prevencion de Lost Updates y deteccion de Write Skew en SSI.
// EN: Unit tests for MVCC snapshot reads, Lost Update prevention, and Write Skew detection under SSI.
package main

import (
	"errors"
	"testing"
)

// ES: TestSnapshotReadsAndLostUpdatePrevention verifica instantaneas consistentes y bloqueo de actualizaciones perdidas.
// EN: TestSnapshotReadsAndLostUpdatePrevention verifies consistent snapshots and prevention of lost updates.
func TestSnapshotReadsAndLostUpdatePrevention(t *testing.T) {
	// ES: Inicializamos un contador confirmado con valor 10.
	// EN: Initialize a committed counter with value 10.
	store := NewMVCCStore()
	initTx := store.Begin(IsolationSnapshot)
	initTx.Set("counter", "10")
	if err := initTx.Commit(); err != nil {
		t.Fatal(err)
	}

	// ES: Abrimos dos transacciones concurrentes que observan la misma foto consistente.
	// EN: Open two concurrent transactions observing the exact same consistent snapshot.
	tx1 := store.Begin(IsolationSnapshot)
	tx2 := store.Begin(IsolationSnapshot)

	v1, _ := tx1.Get("counter")
	v2, _ := tx2.Get("counter")
	if v1 != "10" || v2 != "10" {
		t.Fatalf("snapshots = %q, %q", v1, v2)
	}

	// ES: Ambas transacciones intentan modificar la misma clave; solo la primera puede confirmar (First-Committer-Wins).
	// EN: Both transactions attempt to modify the same key; only the first committer succeeds (First-Committer-Wins).
	tx1.Set("counter", "11")
	tx2.Set("counter", "12")
	if err := tx1.Commit(); err != nil {
		t.Fatalf("first committer failed: %v", err)
	}
	if err := tx2.Commit(); !errors.Is(err, ErrSerializationConflict) {
		t.Fatalf("second committer on same key error = %v, want ErrSerializationConflict", err)
	}
}

// ES: TestWriteSkewOccursInSnapshotIsolationButIsPreventedInSerializable demuestra Write Skew en SI y su prevencion en SSI.
// EN: TestWriteSkewOccursInSnapshotIsolationButIsPreventedInSerializable demonstrates Write Skew under SI and its prevention under SSI.
func TestWriteSkewOccursInSnapshotIsolationButIsPreventedInSerializable(t *testing.T) {
	// ES: Definimos el escenario donde siempre debe permanecer al menos 1 medico de guardia activo.
	// EN: Define the shift-leave scenario where at least 1 doctor must remain on call at all times.
	runShiftLeaveScenario := func(level IsolationLevel) (err1, err2 error, alice, bob string) {
		store := NewMVCCStore()
		seed := store.Begin(level)
		seed.Set("doctor:alice", "on")
		seed.Set("doctor:bob", "on")
		_ = seed.Commit()

		txAlice := store.Begin(level)
		txBob := store.Begin(level)

		// ES: Alice y Bob ven a ambos activos en su foto y actualizan claves disjuntas.
		// EN: Alice and Bob see both doctors active in their snapshot and update disjoint keys.
		a1, _ := txAlice.Get("doctor:alice")
		b1, _ := txAlice.Get("doctor:bob")
		if a1 == "on" && b1 == "on" {
			txAlice.Set("doctor:alice", "off")
		}

		a2, _ := txBob.Get("doctor:alice")
		b2, _ := txBob.Get("doctor:bob")
		if a2 == "on" && b2 == "on" {
			txBob.Set("doctor:bob", "off")
		}

		err1 = txAlice.Commit()
		err2 = txBob.Commit()

		check := store.Begin(level)
		alice, _ = check.Get("doctor:alice")
		bob, _ = check.Get("doctor:bob")
		return err1, err2, alice, bob
	}

	// ES: 1. Bajo Snapshot Isolation puro, ambas transacciones confirman sobre claves distintas dejando 0 medicos de guardia.
	// EN: 1. Under pure Snapshot Isolation, both transactions commit on disjoint keys leaving 0 doctors on call.
	e1, e2, aliceSI, bobSI := runShiftLeaveScenario(IsolationSnapshot)
	if e1 != nil || e2 != nil || aliceSI != "off" || bobSI != "off" {
		t.Fatalf("expected Write Skew under Snapshot Isolation, got errs=(%v,%v) states=(%s,%s)", e1, e2, aliceSI, bobSI)
	}

	// ES: 2. Bajo Serializable (SSI), la segunda transaccion detecta que su readSet quedo obsoleto y aborta.
	// EN: 2. Under Serializable (SSI), the second transaction detects its readSet was invalidated and aborts.
	e1, e2, aliceSer, bobSer := runShiftLeaveScenario(IsolationSerializable)
	if e1 != nil || !errors.Is(e2, ErrSerializationConflict) {
		t.Fatalf("expected SSI conflict on second tx, got errs=(%v,%v)", e1, e2)
	}
	if aliceSer != "off" || bobSer != "on" {
		t.Fatalf("invariant broken under SSI: alice=%s bob=%s", aliceSer, bobSer)
	}
}
