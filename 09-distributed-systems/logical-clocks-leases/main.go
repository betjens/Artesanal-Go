// ES: Paquete main que implementa relojes logicos de Lamport y leases distribuidos protegidos con fencing tokens monotonicos.
// EN: Package main implementing Lamport logical clocks and distributed leases protected by monotonic fencing tokens.
package main

import (
	"errors"
	"fmt"
	"time"
)

// ES: ErrLeaseHeld indica que otro propietario mantiene actualmente un lease aun vigente.
// EN: ErrLeaseHeld indicates that another owner currently holds an unexpired active lease.
var ErrLeaseHeld = errors.New("lease currently held by another owner")

// ES: ErrStaleFencingToken indica que el almacenamiento rechazo una escritura con un fencing token obsoleto.
// EN: ErrStaleFencingToken indicates that storage rejected a write carrying an outdated fencing token.
var ErrStaleFencingToken = errors.New("stale fencing token rejected")

// ES: LamportClock ordena eventos causalmente entre nodos sin depender de relojes fisicos sincronizados.
// EN: LamportClock causally orders events across nodes without relying on synchronized physical clocks.
type LamportClock struct {
	counter uint64
}

// ES: Tick incrementa el reloj logico ante un evento local o antes de emitir un mensaje por red.
// EN: Tick increments the logical clock on a local event or right before sending a message over the network.
func (clock *LamportClock) Tick() uint64 {
	clock.counter++
	return clock.counter
}

// ES: Witness fusiona una marca remota aplicando max(local, remote) + 1 al recibir un mensaje.
// EN: Witness merges a remote timestamp by applying max(local, remote) + 1 upon message reception.
func (clock *LamportClock) Witness(remote uint64) uint64 {
	// ES: Avanzamos el contador local por encima del maximo observado entre ambos nodos.
	// EN: Advance the local counter past the maximum timestamp observed between both nodes.
	if remote > clock.counter {
		clock.counter = remote
	}
	clock.counter++
	return clock.counter
}

// ES: LeaseCoordinator administra concesiones temporales emitiendo un fencing token estrictamente creciente en cada adquisicion.
// EN: LeaseCoordinator manages time-bounded leases issuing a strictly increasing fencing token on every grant.
type LeaseCoordinator struct {
	owner      string
	expiresAt  time.Time
	fencingSeq uint64
}

// ES: Acquire otorga el lease si esta libre, pertenece al mismo cliente o ya expiro respecto al instante now.
// EN: Acquire grants the lease if it is free, owned by the same client, or already expired relative to now.
func (coord *LeaseCoordinator) Acquire(clientID string, now time.Time, ttl time.Duration) (uint64, error) {
	// ES: Rechazamos la solicitud si otro propietario conserva el lease antes de su vencimiento.
	// EN: Reject the acquisition attempt if a different owner holds an unexpired lease.
	if coord.owner != "" && coord.owner != clientID && now.Before(coord.expiresAt) {
		return 0, ErrLeaseHeld
	}
	// ES: Emitimos el siguiente fencing token monotonico y registramos la nueva ventana de validez.
	// EN: Issue the next monotonic fencing token and record the new validity window.
	coord.fencingSeq++
	coord.owner = clientID
	coord.expiresAt = now.Add(ttl)
	return coord.fencingSeq, nil
}

// ES: FencedStorage protege el recurso compartido rechazando operaciones cuyo fencing token sea menor que maxToken.
// EN: FencedStorage guards the shared resource by rejecting any operation whose fencing token is lower than maxToken.
type FencedStorage struct {
	maxToken uint64
	data     map[string]string
}

// ES: NewFencedStorage inicializa un almacenamiento clave-valor protegido por fencing tokens.
// EN: NewFencedStorage initializes a key-value store guarded by fencing tokens.
func NewFencedStorage() *FencedStorage {
	return &FencedStorage{data: make(map[string]string)}
}

// ES: Write valida que fencingToken >= maxToken antes de actualizar la marca maxima y persistir el valor.
// EN: Write validates that fencingToken >= maxToken before updating the high-water token and persisting the value.
func (storage *FencedStorage) Write(fencingToken uint64, key, value string) error {
	// ES: Bloqueamos clientes zombis que despiertan de una pausa larga despues de perder su lease.
	// EN: Fence off zombie clients waking up from a long pause after losing their lease.
	if fencingToken < storage.maxToken {
		return ErrStaleFencingToken
	}
	storage.maxToken = fencingToken
	storage.data[key] = value
	return nil
}

// ES: Read devuelve el valor actualmente almacenado para la clave indicada.
// EN: Read returns the value currently stored under the given key.
func (storage *FencedStorage) Read(key string) string {
	return storage.data[key]
}

// ES: main demuestra causalidad con relojes de Lamport y bloqueo de escrituras zombis tras una pausa de GC.
// EN: main demonstrates causal ordering with Lamport clocks and zombie-write fencing after a GC pause.
func main() {
	// ES: Propagamos un mensaje de nodeA hacia nodeB observando el avance causal del reloj logico.
	// EN: Propagate a message from nodeA to nodeB observing causal advancement of the logical clock.
	var nodeA, nodeB LamportClock
	msgTs := nodeA.Tick()
	recvTs := nodeB.Witness(msgTs)

	t0 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	var leases LeaseCoordinator
	storage := NewFencedStorage()

	// ES: worker-1 obtiene tok1, sufre una pausa que expira su lease y worker-2 escribe con tok2.
	// EN: worker-1 acquires tok1, suffers a pause expiring its lease, and worker-2 writes using tok2.
	tok1, _ := leases.Acquire("worker-1", t0, 10*time.Second)
	tok2, _ := leases.Acquire("worker-2", t0.Add(15*time.Second), 10*time.Second)
	_ = storage.Write(tok2, "leader-record", "from-worker-2")

	// ES: Cuando worker-1 reanuda e intenta escribir con tok1 obsoleto, el almacenamiento lo rechaza.
	// EN: When worker-1 resumes and attempts to write with stale tok1, storage fences it off.
	staleErr := storage.Write(tok1, "leader-record", "corrupted-by-paused-worker-1")
	fmt.Printf("lamport=(%d->%d) value=%s stale-rejected=%t\n",
		msgTs, recvTs, storage.Read("leader-record"), errors.Is(staleErr, ErrStaleFencingToken))
}
