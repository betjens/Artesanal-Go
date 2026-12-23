// ES: Paquete main que ilustra particionamiento determinista por hash combinado con replicacion primario-secundario por particion.
// EN: Package main illustrating deterministic hash partitioning combined with per-partition primary-replica storage.
package main

import (
	"errors"
	"fmt"
	"hash/fnv"
)

// ES: errNoPartitions indica que el almacen requiere al menos una particion configurada.
// EN: errNoPartitions indicates that the store requires at least one configured partition.
var errNoPartitions = errors.New("partition count must be positive")

// ES: partition mantiene una copia primaria y una replica local para su subconjunto de claves.
// EN: partition maintains a primary map and a local replica for its subset of keys.
type partition struct {
	primary map[string]string
	replica map[string]string
}

// ES: Store distribuye claves entre particiones fijas y replica sincronicamente cada escritura localmente.
// EN: Store distributes keys across fixed partitions and synchronously replicates every write locally.
type Store struct {
	partitions []partition
}

// ES: newStore inicializa un almacen con una cantidad positiva y fija de particiones vacias.
// EN: newStore initializes a store with a positive, fixed number of empty partitions.
func newStore(count int) (*Store, error) {
	if count < 1 {
		return nil, errNoPartitions
	}

	// ES: Reservamos los mapas primario y replica para cada particion independiente.
	// EN: Allocate primary and replica maps for each independent partition.
	store := &Store{partitions: make([]partition, count)}
	for index := range store.partitions {
		store.partitions[index] = partition{
			primary: make(map[string]string),
			replica: make(map[string]string),
		}
	}
	return store, nil
}

// ES: partitionFor enruta deterministicamente una clave a su particion usando hash FNV-1a.
// EN: partitionFor deterministically routes a key to its owning partition using FNV-1a hashing.
func (store *Store) partitionFor(key string) int {
	hash := fnv.New32a()
	_, _ = hash.Write([]byte(key))
	return int(hash.Sum32() % uint32(len(store.partitions)))
}

// ES: put escribe el valor en la copia primaria y en la replica de la particion correspondiente.
// EN: put writes the value to both the primary copy and the replica of the target partition.
func (store *Store) put(key, value string) {
	partition := &store.partitions[store.partitionFor(key)]
	partition.primary[key] = value
	partition.replica[key] = value
}

// ES: getPrimary lee el valor desde la copia primaria asignada a la clave.
// EN: getPrimary reads the value from the primary copy assigned to the key.
func (store *Store) getPrimary(key string) (string, bool) {
	partition := &store.partitions[store.partitionFor(key)]
	value, found := partition.primary[key]
	return value, found
}

// ES: getReplica lee el valor desde la copia secundaria asignada a la clave.
// EN: getReplica reads the value from the secondary replica assigned to the key.
func (store *Store) getReplica(key string) (string, bool) {
	partition := &store.partitions[store.partitionFor(key)]
	value, found := partition.replica[key]
	return value, found
}

// ES: main escribe una clave en un almacen de 4 particiones y muestra el valor en primario y replica.
// EN: main writes a key into a 4-partition store and displays the value from both primary and replica.
func main() {
	// ES: Inicializamos el cluster particionado y verificamos la escritura replicada de user-17.
	// EN: Initialize the partitioned store and verify the replicated write for user-17.
	store, err := newStore(4)
	if err != nil {
		fmt.Println("create store:", err)
		return
	}
	store.put("user-17", "Ada")
	primary, _ := store.getPrimary("user-17")
	replica, _ := store.getReplica("user-17")
	fmt.Printf("partition=%d primary=%s replica=%s\n", store.partitionFor("user-17"), primary, replica)
}
