// ES: Almacén clave-valor particionado por hash FNV-1a con réplica local y soporte de WAL.
// EN: FNV-1a hash-partitioned key-value store with local replica redundancy and WAL support.
package main

import (
	"errors"
	"hash/fnv"
	"sync"
)

// ES: errKeyNotFound indica que la clave solicitada no existe ni en primario ni en réplica.
// EN: errKeyNotFound indicates that the requested key is absent from both primary and replica maps.
var errKeyNotFound = errors.New("key not found")

// ES: partition aísla un subconjunto de claves con cerrojo propio y mapas primario/réplica.
// EN: partition isolates a key shard with its own lock and redundant primary/replica maps.
type partition struct {
	mu      sync.RWMutex
	primary map[string]string
	replica map[string]string
}

// ES: store administra las particiones en memoria y el registro write-ahead opcional.
// EN: store manages the in-memory partitions and the optional write-ahead log.
type store struct {
	partitions []partition
	wal        *walLog
}

// ES: newStore crea particiones locales exclusivamente en memoria sin archivo WAL.
// EN: newStore creates purely in-memory local partitions without a backing WAL file.
func newStore(count int) *store {
	storage, _ := newStoreWithWAL(count, "")
	return storage
}

// ES: newStoreWithWAL inicializa las particiones y reproduce las entradas previas si walPath está activo.
// EN: newStoreWithWAL initializes partitions and replays prior records whenever walPath is enabled.
func newStoreWithWAL(count int, walPath string) (*store, error) {
	// ES: Asegura al menos una partición e inicializa los mapas primario y réplica de cada shard.
	// EN: Ensure at least one partition and initialize primary and replica maps for every shard.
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

	// ES: Abre el WAL en disco y aplica secuencialmente cada registro put o delete recuperado.
	// EN: Open the on-disk WAL and sequentially replay each recovered put or delete record.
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

// ES: partitionFor calcula determinísticamente la partición de una clave usando FNV-1a de 64 bits.
// EN: partitionFor deterministically maps a key to a partition index using 64-bit FNV-1a hashing.
func (storage *store) partitionFor(key string) int {
	hash := fnv.New64a()
	_, _ = hash.Write([]byte(key))
	return int(hash.Sum64() % uint64(len(storage.partitions)))
}

// ES: put sincroniza primero la operación en el WAL (si existe) y luego actualiza primario y réplica.
// EN: put syncs the mutation to the WAL first (when enabled) before updating primary and replica maps.
func (storage *store) put(key, value string) error {
	// ES: Bloquea únicamente la partición afectada y persiste la entrada write-ahead antes de mutar RAM.
	// EN: Lock only the target partition and persist the write-ahead entry before mutating RAM.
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

// ES: get consulta primero la copia primaria y recurre a la réplica local si aquella falta.
// EN: get reads from the primary copy first and falls back to the local replica if missing.
func (storage *store) get(key string) (string, error) {
	// ES: Ejecuta lectura concurrente con RLock sobre la partición propietaria de la clave.
	// EN: Perform a concurrent RLock read on the partition owning the key.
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

// ES: delete registra el borrado en el WAL (si aplica) y elimina la clave de primario y réplica.
// EN: delete appends a tombstone to the WAL (when active) and removes the key from primary and replica.
func (storage *store) delete(key string) error {
	// ES: Verifica existencia previa en alguna copia antes de escribir en el WAL y borrar en memoria.
	// EN: Check key presence in either copy before appending to the WAL and deleting in memory.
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

// ES: close cierra el descriptor de archivo del WAL si la persistencia está habilitada.
// EN: close closes the underlying WAL file descriptor when persistence is enabled.
func (storage *store) close() error {
	if storage.wal == nil {
		return nil
	}
	return storage.wal.close()
}
