// ES: Pruebas unitarias de enrutamiento estable por particion y replicacion primario-secundario.
// EN: Unit tests for stable partition routing and primary-replica synchronization.
package main

import "testing"

// ES: TestStoreReplicatesWrite comprueba que una escritura queda disponible tanto en primario como en replica.
// EN: TestStoreReplicatesWrite verifies that a write becomes available on both primary and replica copies.
func TestStoreReplicatesWrite(t *testing.T) {
	// ES: Creamos un store de 4 particiones y almacenamos un usuario de prueba.
	// EN: Create a 4-partition store and insert a test user.
	store, err := newStore(4)
	if err != nil {
		t.Fatalf("newStore returned error: %v", err)
	}
	store.put("user-17", "Ada")

	// ES: Validamos que ambas copias devuelvan exactamente el mismo valor.
	// EN: Validate that both copies return the exact same value.
	primary, primaryFound := store.getPrimary("user-17")
	replica, replicaFound := store.getReplica("user-17")
	if !primaryFound || !replicaFound || primary != replica || primary != "Ada" {
		t.Fatalf("primary=(%q,%t), replica=(%q,%t), want both Ada", primary, primaryFound, replica, replicaFound)
	}
}

// ES: TestPartitionForIsStable comprueba que la misma clave se asigna siempre a la misma particion.
// EN: TestPartitionForIsStable verifies that the same key always maps to the exact same partition.
func TestPartitionForIsStable(t *testing.T) {
	// ES: Invocamos partitionFor repetidamente para confirmar determinismo de FNV-1a.
	// EN: Invoke partitionFor repeatedly to confirm FNV-1a determinism.
	store, err := newStore(4)
	if err != nil {
		t.Fatalf("newStore returned error: %v", err)
	}
	first := store.partitionFor("user-17")
	if second := store.partitionFor("user-17"); first != second {
		t.Fatalf("partition changed from %d to %d", first, second)
	}
}

// ES: TestNewStoreRejectsNoPartitions comprueba que no se puede crear un almacen con cero particiones.
// EN: TestNewStoreRejectsNoPartitions verifies that creating a store with zero partitions is rejected.
func TestNewStoreRejectsNoPartitions(t *testing.T) {
	if _, err := newStore(0); err != errNoPartitions {
		t.Fatalf("newStore error = %v, want %v", err, errNoPartitions)
	}
}
