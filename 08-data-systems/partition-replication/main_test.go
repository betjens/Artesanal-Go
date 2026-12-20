package main

import "testing"

// TestStoreReplicatesWrite comprueba que la escritura se observa en ambas copias.
func TestStoreReplicatesWrite(t *testing.T) {
	store, err := newStore(4)
	if err != nil {
		t.Fatalf("newStore returned error: %v", err)
	}
	store.put("user-17", "Ada")

	primary, primaryFound := store.getPrimary("user-17")
	replica, replicaFound := store.getReplica("user-17")
	if !primaryFound || !replicaFound || primary != replica || primary != "Ada" {
		t.Fatalf("primary=(%q,%t), replica=(%q,%t), want both Ada", primary, primaryFound, replica, replicaFound)
	}
}

// TestPartitionForIsStable comprueba que la misma clave siempre llega a la misma particion.
func TestPartitionForIsStable(t *testing.T) {
	store, err := newStore(4)
	if err != nil {
		t.Fatalf("newStore returned error: %v", err)
	}
	first := store.partitionFor("user-17")
	if second := store.partitionFor("user-17"); first != second {
		t.Fatalf("partition changed from %d to %d", first, second)
	}
}

// TestNewStoreRejectsNoPartitions comprueba que el almacenamiento requiere una particion.
func TestNewStoreRejectsNoPartitions(t *testing.T) {
	if _, err := newStore(0); err != errNoPartitions {
		t.Fatalf("newStore error = %v, want %v", err, errNoPartitions)
	}
}
