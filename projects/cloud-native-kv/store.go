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
	wal        *walLog
}

// newStore crea particiones locales en memoria con una copia primaria y una replica.
func newStore(count int) *store {
	storage, _ := newStoreWithWAL(count, "")
	return storage
}

// newStoreWithWAL crea particiones locales y, si walPath no esta vacio, reproduce y activa el WAL.
func newStoreWithWAL(count int, walPath string) (*store, error) {
	if count < 1 {
		count = 1
	}
	result := &store{partitions: make([]partition, count)}
	for index := range result.partitions {
		result.partitions[index] = partition{primary: make(map[string]string), replica: make(map[string]string)}
	}
	if walPath == "" {
		return result, nil
	}
	wal, records, err := openWAL(walPath)
	if err != nil {
		return nil, err
	}
	for _, record := range records {
		part := &result.partitions[result.partitionFor(record.Key)]
		switch record.Op {
		case walOpPut:
			part.primary[record.Key] = record.Value
			part.replica[record.Key] = record.Value
		case walOpDelete:
			delete(part.primary, record.Key)
			delete(part.replica, record.Key)
		}
	}
	result.wal = wal
	return result, nil
}

// partitionFor asigna siempre la misma clave a la misma particion.
func (storage *store) partitionFor(key string) int {
	hash := fnv.New64a()
	_, _ = hash.Write([]byte(key))
	return int(hash.Sum64() % uint64(len(storage.partitions)))
}

// put registra la operacion en el WAL (si esta activo) y actualiza primario y replica.
func (storage *store) put(key, value string) error {
	part := &storage.partitions[storage.partitionFor(key)]
	part.mu.Lock()
	defer part.mu.Unlock()
	if storage.wal != nil {
		if err := storage.wal.append(walRecord{Op: walOpPut, Key: key, Value: value}); err != nil {
			return err
		}
	}
	part.primary[key] = value
	part.replica[key] = value
	return nil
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

// delete registra la baja en el WAL (si esta activo) y elimina la clave de ambas copias locales.
func (storage *store) delete(key string) error {
	part := &storage.partitions[storage.partitionFor(key)]
	part.mu.Lock()
	defer part.mu.Unlock()
	_, primaryFound := part.primary[key]
	_, replicaFound := part.replica[key]
	if !primaryFound && !replicaFound {
		return errKeyNotFound
	}
	if storage.wal != nil {
		if err := storage.wal.append(walRecord{Op: walOpDelete, Key: key}); err != nil {
			return err
		}
	}
	delete(part.primary, key)
	delete(part.replica, key)
	return nil
}

// close cierra el archivo de WAL cuando la persistencia esta habilitada.
func (storage *store) close() error {
	if storage.wal == nil {
		return nil
	}
	return storage.wal.close()
}
