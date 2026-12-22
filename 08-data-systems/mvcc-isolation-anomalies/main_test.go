package main

import (
	"errors"
	"testing"
)

// TestSnapshotReadsAndLostUpdatePrevention verifica fotos consistentes y prevencion de Lost Updates.
func TestSnapshotReadsAndLostUpdatePrevention(t *testing.T) {
	store := NewMVCCStore()
	initTx := store.Begin(IsolationSnapshot)
	initTx.Set("counter", "10")
	if err := initTx.Commit(); err != nil {
		t.Fatal(err)
	}

	tx1 := store.Begin(IsolationSnapshot)
	tx2 := store.Begin(IsolationSnapshot)

	v1, _ := tx1.Get("counter")
	v2, _ := tx2.Get("counter")
	if v1 != "10" || v2 != "10" {
		t.Fatalf("snapshots = %q, %q", v1, v2)
	}

	// Ambas transacciones intentan actualizar la MISMA clave concurrentemente (Lost Update scenario).
	tx1.Set("counter", "11")
	tx2.Set("counter", "12")
	if err := tx1.Commit(); err != nil {
		t.Fatalf("first committer failed: %v", err)
	}
	if err := tx2.Commit(); !errors.Is(err, ErrSerializationConflict) {
		t.Fatalf("second committer on same key error = %v, want ErrSerializationConflict", err)
	}
}

// TestWriteSkewOccursInSnapshotIsolationButIsPreventedInSerializable demuestra la anomalia Write Skew (DDIA Cap. 08).
func TestWriteSkewOccursInSnapshotIsolationButIsPreventedInSerializable(t *testing.T) {
	runShiftLeaveScenario := func(level IsolationLevel) (err1, err2 error, alice, bob string) {
		store := NewMVCCStore()
		seed := store.Begin(level)
		seed.Set("doctor:alice", "on")
		seed.Set("doctor:bob", "on")
		_ = seed.Commit()

		// Regla de negocio: siempre debe quedar >= 1 medico de guardia ("on").
		txAlice := store.Begin(level)
		txBob := store.Begin(level)

		a1, _ := txAlice.Get("doctor:alice")
		b1, _ := txAlice.Get("doctor:bob")
		if a1 == "on" && b1 == "on" {
			txAlice.Set("doctor:alice", "off") // Escribe en clave distinta a txBob!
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

	// 1. Bajo Snapshot Isolation puro, AMBAS transacciones hacen commit (claves escritas disjuntas) -> 0 medicos de guardia!
	e1, e2, aliceSI, bobSI := runShiftLeaveScenario(IsolationSnapshot)
	if e1 != nil || e2 != nil || aliceSI != "off" || bobSI != "off" {
		t.Fatalf("expected Write Skew under Snapshot Isolation, got errs=(%v,%v) states=(%s,%s)", e1, e2, aliceSI, bobSI)
	}

	// 2. Bajo Serializable (SSI), la segunda transaccion detecta que su readSet fue invalidado y aborta!
	e1, e2, aliceSer, bobSer := runShiftLeaveScenario(IsolationSerializable)
	if e1 != nil || !errors.Is(e2, ErrSerializationConflict) {
		t.Fatalf("expected SSI conflict on second tx, got errs=(%v,%v)", e1, e2)
	}
	if aliceSer != "off" || bobSer != "on" {
		t.Fatalf("invariant broken under SSI: alice=%s bob=%s", aliceSer, bobSer)
	}
}
