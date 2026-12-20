package main

import (
	"errors"
	"hash/fnv"
	"sync"
)

var errKeyNotFound = errors.New("key not found")

type partition struct {
	mu      sync.RWMutex
	primary map[string]string
	replica map[string]string
}

type store struct {
	partitions []partition
}

// newStore crea particiones locales con una copia primaria y una replica.
func newStore(count int) *store {
	if count < 1 {
		count = 1
	}
	result := &store{partitions: make([]partition, count)}
	for index := range result.partitions {
		result.partitions[index] = partition{primary: make(map[string]string), replica: make(map[string]string)}
	}
	return result
}

// partitionFor asigna siempre la misma clave a la misma particion.
func (storage *store) partitionFor(key string) int {
	hash := fnv.New64a()
	_, _ = hash.Write([]byte(key))
	return int(hash.Sum64() % uint64(len(storage.partitions)))
}

// put guarda el valor en la copia primaria y en la replica local.
func (storage *store) put(key, value string) {
	part := &storage.partitions[storage.partitionFor(key)]
	part.mu.Lock()
	defer part.mu.Unlock()
	part.primary[key] = value
	part.replica[key] = value
}

// get lee primero la copia primaria y usa la replica si falta.
func (storage *store) get(key string) (string, error) {
	part := &storage.partitions[storage.partitionFor(key)]
	part.mu.RLock()
	defer part.mu.RUnlock()
	if value, found := part.primary[key]; found {
		return value, nil
	}
	if value, found := part.replica[key]; found {
		return value, nil
	}
	return "", errKeyNotFound
}

// delete elimina la clave de ambas copias locales.
func (storage *store) delete(key string) error {
	part := &storage.partitions[storage.partitionFor(key)]
	part.mu.Lock()
	defer part.mu.Unlock()
	_, primaryFound := part.primary[key]
	_, replicaFound := part.replica[key]
	if !primaryFound && !replicaFound {
		return errKeyNotFound
	}
	delete(part.primary, key)
	delete(part.replica, key)
	return nil
}
