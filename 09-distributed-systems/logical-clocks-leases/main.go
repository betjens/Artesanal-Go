package main

import (
	"errors"
	"fmt"
	"time"
)

// ErrLeaseHeld indica que otro cliente posee un lease activo aun no expirado.
var ErrLeaseHeld = errors.New("lease currently held by another owner")

// ErrStaleFencingToken indica que un almacenamiento rechazo una escritura cuyo fencing token es obsoleto.
var ErrStaleFencingToken = errors.New("stale fencing token rejected")

// LamportClock ordena eventos causalmente entre nodos sin depender de relojes fisicos NTP sincronizados.
type LamportClock struct {
	counter uint64
}

// Tick avanza el reloj ante un evento local o antes de enviar un mensaje a otro nodo.
func (clock *LamportClock) Tick() uint64 {
	clock.counter++
	return clock.counter
}

// Witness actualiza el reloj al recibir un mensaje con marca `remote`: `max(local, remote) + 1`.
func (clock *LamportClock) Witness(remote uint64) uint64 {
	if remote > clock.counter {
		clock.counter = remote
	}
	clock.counter++
	return clock.counter
}

// LeaseCoordinator otorga leases temporales emitiendo un fencing token estrictamente monotonico en cada concesion.
type LeaseCoordinator struct {
	owner      string
	expiresAt  time.Time
	fencingSeq uint64
}

// Acquire concede el lease si esta libre o si el lease anterior ya vencio respecto a `now`.
func (coord *LeaseCoordinator) Acquire(clientID string, now time.Time, ttl time.Duration) (uint64, error) {
	if coord.owner != "" && coord.owner != clientID && now.Before(coord.expiresAt) {
		return 0, ErrLeaseHeld
	}
	coord.fencingSeq++
	coord.owner = clientID
	coord.expiresAt = now.Add(ttl)
	return coord.fencingSeq, nil
}

// FencedStorage protege el recurso final rechazando cualquier operacion con `token < maxToken`.
// Asi neutraliza a un cliente antiguo que sufrio una pausa larga de GC o red tras expirar su lease!
type FencedStorage struct {
	maxToken uint64
	data     map[string]string
}

// NewFencedStorage inicializa un almacen protegido por fencing tokens.
func NewFencedStorage() *FencedStorage {
	return &FencedStorage{data: make(map[string]string)}
}

// Write acepta la escritura solo si `fencingToken >= maxToken`.
func (storage *FencedStorage) Write(fencingToken uint64, key, value string) error {
	if fencingToken < storage.maxToken {
		return ErrStaleFencingToken
	}
	storage.maxToken = fencingToken
	storage.data[key] = value
	return nil
}

// Read consulta el valor actual almacenado para key.
func (storage *FencedStorage) Read(key string) string {
	return storage.data[key]
}

func main() {
	var nodeA, nodeB LamportClock
	msgTs := nodeA.Tick()
	recvTs := nodeB.Witness(msgTs)

	t0 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	var leases LeaseCoordinator
	storage := NewFencedStorage()

	tok1, _ := leases.Acquire("worker-1", t0, 10*time.Second)
	// worker-1 sufre una pausa de GC de 15 segundos -> su lease expira y worker-2 obtiene tok2!
	tok2, _ := leases.Acquire("worker-2", t0.Add(15*time.Second), 10*time.Second)
	_ = storage.Write(tok2, "leader-record", "from-worker-2")

	// worker-1 despierta de la pausa e intenta escribir con su viejo tok1: rechazado!
	staleErr := storage.Write(tok1, "leader-record", "corrupted-by-paused-worker-1")
	fmt.Printf("lamport=(%d->%d) value=%s stale-rejected=%t\n",
		msgTs, recvTs, storage.Read("leader-record"), errors.Is(staleErr, ErrStaleFencingToken))
}
