package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestPartitionAssignmentAndReplicaRead verifica particion estable y lectura redundante.
func TestPartitionAssignmentAndReplicaRead(t *testing.T) {
	storage := newStore(8)
	key := "customer-42"
	if storage.partitionFor(key) != storage.partitionFor(key) {
		t.Fatal("same key was assigned to different partitions")
	}
	if err := storage.put(key, "active"); err != nil {
		t.Fatal(err)
	}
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

// TestDeleteRemovesBothCopies comprueba eliminacion y respuesta posterior.
func TestDeleteRemovesBothCopies(t *testing.T) {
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

// TestWALPersistenceReplayAndDelete verifica escritura JSONL, cierre, reapertura y delete reproducido.
func TestWALPersistenceReplayAndDelete(t *testing.T) {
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

// TestWALRejectsCorruptLog comprueba que un archivo WAL invalido falla al iniciar.
func TestWALRejectsCorruptLog(t *testing.T) {
	walPath := filepath.Join(t.TempDir(), "corrupt.wal.jsonl")
	if err := os.WriteFile(walPath, []byte(`{"op":"unknown","key":"k"}`+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := newStoreWithWAL(2, walPath); err == nil {
		t.Fatal("expected error when opening corrupt WAL")
	}
}
