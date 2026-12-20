package main

import (
	"errors"
	"fmt"
	"hash/fnv"
)

// errNoPartitions indica que el store requiere al menos una particion.
var errNoPartitions = errors.New("partition count must be positive")

// partition mantiene un mapa principal y una replica local.
type partition struct {
	primary map[string]string
	replica map[string]string
}

// Store distribuye claves entre particiones y replica cada escritura localmente.
type Store struct {
	partitions []partition
}

// newStore crea una cantidad fija de particiones vacias.
func newStore(count int) (*Store, error) {
	if count < 1 {
		return nil, errNoPartitions
	}

	store := &Store{partitions: make([]partition, count)}
	for index := range store.partitions {
		store.partitions[index] = partition{
			primary: make(map[string]string),
			replica: make(map[string]string),
		}
	}
	return store, nil
}

// partitionFor asigna la misma clave a la misma particion usando FNV-1a.
func (store *Store) partitionFor(key string) int {
	hash := fnv.New32a()
	_, _ = hash.Write([]byte(key))
	return int(hash.Sum32() % uint32(len(store.partitions)))
}

// put escribe primero en el mapa principal y luego en la replica de la particion.
func (store *Store) put(key, value string) {
	partition := &store.partitions[store.partitionFor(key)]
	partition.primary[key] = value
	partition.replica[key] = value
}

// getPrimary lee el valor de la copia principal asignada a la clave.
func (store *Store) getPrimary(key string) (string, bool) {
	partition := &store.partitions[store.partitionFor(key)]
	value, found := partition.primary[key]
	return value, found
}

// getReplica lee el valor de la copia secundaria asignada a la clave.
func (store *Store) getReplica(key string) (string, bool) {
	partition := &store.partitions[store.partitionFor(key)]
	value, found := partition.replica[key]
	return value, found
}

// main muestra la particion elegida y el valor disponible en ambas copias.
func main() {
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
