package main

import "testing"

// TestPartitionAssignmentAndReplicaRead verifica particion estable y lectura redundante.
func TestPartitionAssignmentAndReplicaRead(t *testing.T) {
	storage := newStore(8)
	key := "customer-42"
	if storage.partitionFor(key) != storage.partitionFor(key) {
		t.Fatal("same key was assigned to different partitions")
	}
	storage.put(key, "active")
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
	storage.put("key", "value")
	if err := storage.delete("key"); err != nil {
		t.Fatal(err)
	}
	if _, err := storage.get("key"); err != errKeyNotFound {
		t.Fatalf("get after delete error = %v", err)
	}
}
