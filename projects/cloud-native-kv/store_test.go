// ES: Pruebas unitarias de particionado, lectura desde réplica y recuperación mediante WAL JSONL.
// EN: Unit tests for hash partitioning, replica fallback reads, and JSONL WAL crash recovery.
package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// ES: TestPartitionAssignmentAndReplicaRead verifica partición estable y lectura redundante ante pérdida primaria.
// EN: TestPartitionAssignmentAndReplicaRead verifies stable partitioning and fallback reads when primary data is lost.
func TestPartitionAssignmentAndReplicaRead(t *testing.T) {
	// ES: Comprueba que la función hash asigna consistentemente la misma partición a una clave.
	// EN: Confirm that the hash function consistently maps a key to the same partition.
	storage := newStore(8)
	key := "customer-42"
	if storage.partitionFor(key) != storage.partitionFor(key) {
		t.Fatal("same key was assigned to different partitions")
	}
	if err := storage.put(key, "active"); err != nil {
		t.Fatal(err)
	}

	// ES: Verifica ambas copias, borra la primaria simulando degradación y lee desde la réplica.
	// EN: Verify both local copies, delete the primary to simulate degradation, and read from replica.
	part := &storage.partitions[storage.partitionFor(key)]
	if part.primary[key] != "active" || part.replica[key] != "active" {
		t.Fatal("write did not update both local copies")
	}
	delete(part.primary, key)
	value, err := storage.get(key)
	if err != nil || value != "active" {
		t.Fatalf("replica read = %q, %v", value, err)
	}
}

// ES: TestDeleteRemovesBothCopies comprueba que delete limpia primario y réplica devolviendo errKeyNotFound.
// EN: TestDeleteRemovesBothCopies verifies that delete clears both primary and replica copies.
func TestDeleteRemovesBothCopies(t *testing.T) {
	// ES: Inserta, elimina y verifica que una lectura posterior devuelva errKeyNotFound.
	// EN: Insert, delete, and verify that a subsequent lookup returns errKeyNotFound.
	storage := newStore(2)
	if err := storage.put("key", "value"); err != nil {
		t.Fatal(err)
	}
	if err := storage.delete("key"); err != nil {
		t.Fatal(err)
	}
	if _, err := storage.get("key"); err != errKeyNotFound {
		t.Fatalf("get after delete error = %v", err)
	}
}

// ES: TestWALPersistenceReplayAndDelete verifica escritura JSONL, bloqueo tras cierre y reconstrucción exacta.
// EN: TestWALPersistenceReplayAndDelete verifies JSONL persistence, post-close rejection, and exact replay.
func TestWALPersistenceReplayAndDelete(t *testing.T) {
	// ES: Ejecuta una secuencia de escrituras, sobrescritura y borrado sobre un almacén con WAL activo.
	// EN: Execute a sequence of puts, an overwrite, and a delete on a WAL-enabled store.
	walPath := filepath.Join(t.TempDir(), "kv.wal.jsonl")
	storage, err := newStoreWithWAL(4, walPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := storage.put("alpha", "v1"); err != nil {
		t.Fatal(err)
	}
	if err := storage.put("beta", "temp"); err != nil {
		t.Fatal(err)
	}
	if err := storage.put("alpha", "v2"); err != nil {
		t.Fatal(err)
	}
	if err := storage.delete("beta"); err != nil {
		t.Fatal(err)
	}

	// ES: Cierra el almacén, comprueba errWALClosed e inspecciona las operaciones JSONL en disco.
	// EN: Close the store, assert errWALClosed on further writes, and inspect the on-disk JSONL records.
	if err := storage.close(); err != nil {
		t.Fatal(err)
	}
	if err := storage.put("after-close", "nope"); !errors.Is(err, errWALClosed) {
		t.Fatalf("put after close error = %v, want %v", err, errWALClosed)
	}

	raw, err := os.ReadFile(walPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"op":"put"`) || !strings.Contains(string(raw), `"op":"delete"`) {
		t.Fatalf("unexpected WAL content: %s", raw)
	}

	// ES: Reabre el almacén desde el mismo WAL y verifica el estado final en primario y réplica.
	// EN: Reopen the store from the same WAL and verify the reconstructed primary and replica state.
	reopened, err := newStoreWithWAL(4, walPath)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := reopened.close(); err != nil {
			t.Fatal(err)
		}
	}()

	value, err := reopened.get("alpha")
	if err != nil || value != "v2" {
		t.Fatalf("replayed alpha = %q, %v", value, err)
	}
	part := &reopened.partitions[reopened.partitionFor("alpha")]
	if part.primary["alpha"] != "v2" || part.replica["alpha"] != "v2" {
		t.Fatalf("replayed copies = primary:%q replica:%q", part.primary["alpha"], part.replica["alpha"])
	}
	if _, err := reopened.get("beta"); !errors.Is(err, errKeyNotFound) {
		t.Fatalf("replayed deleted key error = %v, want %v", err, errKeyNotFound)
	}
}

// ES: TestWALRejectsCorruptLog comprueba que una entrada WAL con operación desconocida aborte el arranque.
// EN: TestWALRejectsCorruptLog verifies that a WAL entry with an unknown operation aborts startup.
func TestWALRejectsCorruptLog(t *testing.T) {
	walPath := filepath.Join(t.TempDir(), "corrupt.wal.jsonl")
	if err := os.WriteFile(walPath, []byte(`{"op":"unknown","key":"k"}`+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := newStoreWithWAL(2, walPath); err == nil {
		t.Fatal("expected error when opening corrupt WAL")
	}
}
