// ES: Paquete main que implementa balanceo de carga del lado cliente consciente de roles (Leader/Follower), salud y menor carga en vuelo.
// EN: Package main implementing client-side load balancing aware of node roles (Leader/Follower), health, and least-in-flight load.
package main

import (
	"errors"
	"fmt"
	"sync"
)

// ES: OperationKind distingue si el cliente solicita una lectura o una escritura mutante.
// EN: OperationKind distinguishes whether the client requests a read or a mutating write.
type OperationKind int

const (
	// ES: OpRead identifica consultas que pueden servirse desde seguidores saludables.
	// EN: OpRead identifies queries that can be served by healthy followers.
	OpRead OperationKind = iota
	// ES: OpWrite identifica mutaciones que deben dirigirse exclusivamente al lider activo.
	// EN: OpWrite identifies mutations that must route exclusively to the active leader.
	OpWrite
)

// ES: ErrNoHealthyTarget indica que no existe ninguna instancia saludable compatible con la operacion solicitada.
// EN: ErrNoHealthyTarget indicates that no healthy instance compatible with the requested operation is available.
var ErrNoHealthyTarget = errors.New("no healthy target available for operation")

// ES: ServerEndpoint describe la direccion, rol, estado de salud y peticiones en vuelo de un nodo destino.
// EN: ServerEndpoint describes the address, role, health status, and in-flight requests of a target node.
type ServerEndpoint struct {
	Address  string
	IsLeader bool
	Healthy  bool
	InFlight int
}

// ES: ClientBalancer combina topologia local con seleccion Least-In-Flight y desempate circular round-robin.
// EN: ClientBalancer combines local topology tracking with Least-In-Flight selection and round-robin tie-breaking.
type ClientBalancer struct {
	mu        sync.Mutex
	endpoints []ServerEndpoint
	rrCursor  int
}

// ES: NewClientBalancer construye un balanceador del lado cliente con una copia de los endpoints iniciales.
// EN: NewClientBalancer builds a client-side load balancer seeded with a copy of the initial endpoints.
func NewClientBalancer(initial ...ServerEndpoint) *ClientBalancer {
	cp := append([]ServerEndpoint(nil), initial...)
	return &ClientBalancer{endpoints: cp}
}

// ES: UpdateHealth actualiza el estado de salud observado de un endpoint tras un chequeo o error RPC.
// EN: UpdateHealth updates the observed health status of an endpoint following a health check or RPC failure.
func (balancer *ClientBalancer) UpdateHealth(address string, healthy bool) {
	balancer.mu.Lock()
	defer balancer.mu.Unlock()
	for i := range balancer.endpoints {
		if balancer.endpoints[i].Address == address {
			balancer.endpoints[i].Healthy = healthy
		}
	}
}

// ES: Pick elige el destino optimo para op, incrementa su contador InFlight y devuelve una clausura para liberarlo.
// EN: Pick selects the optimal target for op, increments its InFlight counter, and returns a closure to release it.
func (balancer *ClientBalancer) Pick(op OperationKind) (string, func(), error) {
	balancer.mu.Lock()
	defer balancer.mu.Unlock()

	// ES: Las escrituras exigen un nodo marcado como lider y saludable.
	// EN: Writes strictly require a node marked as both leader and healthy.
	if op == OpWrite {
		for i := range balancer.endpoints {
			if balancer.endpoints[i].IsLeader && balancer.endpoints[i].Healthy {
				balancer.endpoints[i].InFlight++
				addr := balancer.endpoints[i].Address
				return addr, balancer.releaseFn(addr), nil
			}
		}
		return "", nil, ErrNoHealthyTarget
	}

	// ES: Las lecturas priorizan seguidores saludables con menor carga en vuelo, cayendo al lider si no quedan seguidores.
	// EN: Reads prioritize healthy followers with the lowest in-flight count, falling back to the leader if none remain.
	bestIdx := balancer.selectLeastLoaded(false)
	if bestIdx == -1 {
		bestIdx = balancer.selectLeastLoaded(true)
	}
	if bestIdx == -1 {
		return "", nil, ErrNoHealthyTarget
	}

	// ES: Contabilizamos la peticion en vuelo y avanzamos el cursor de desempate circular.
	// EN: Account for the in-flight request and advance the circular tie-breaking cursor.
	balancer.endpoints[bestIdx].InFlight++
	balancer.rrCursor = (bestIdx + 1) % len(balancer.endpoints)
	addr := balancer.endpoints[bestIdx].Address
	return addr, balancer.releaseFn(addr), nil
}

// ES: selectLeastLoaded recorre circularmente desde rrCursor buscando el nodo sano con menor InFlight.
// EN: selectLeastLoaded scans circularly starting at rrCursor for the healthy node with the lowest InFlight count.
func (balancer *ClientBalancer) selectLeastLoaded(allowLeader bool) int {
	n := len(balancer.endpoints)
	bestIdx := -1
	// ES: Evaluamos cada endpoint elegible respetando el filtro de liderazgo y salud.
	// EN: Evaluate each eligible endpoint respecting leadership and health filters.
	for offset := range n {
		idx := (balancer.rrCursor + offset) % n
		ep := balancer.endpoints[idx]
		if !ep.Healthy {
			continue
		}
		if !allowLeader && ep.IsLeader {
			continue
		}
		if bestIdx == -1 || ep.InFlight < balancer.endpoints[bestIdx].InFlight {
			bestIdx = idx
		}
	}
	return bestIdx
}

// ES: releaseFn construye un callback idempotente protegido por sync.Once para decrementar InFlight al terminar.
// EN: releaseFn builds an idempotent sync.Once-guarded callback to decrement InFlight upon request completion.
func (balancer *ClientBalancer) releaseFn(address string) func() {
	var once sync.Once
	return func() {
		once.Do(func() {
			balancer.mu.Lock()
			defer balancer.mu.Unlock()
			for i := range balancer.endpoints {
				if balancer.endpoints[i].Address == address && balancer.endpoints[i].InFlight > 0 {
					balancer.endpoints[i].InFlight--
					return
				}
			}
		})
	}
}

// ES: main demuestra el enrutamiento de una escritura al lider y el reparto de dos lecturas concurrentes entre seguidores.
// EN: main demonstrates routing a write to the leader and spreading two concurrent reads across followers.
func main() {
	// ES: Configuramos un lider y dos seguidores saludables y ejecutamos selecciones concurrentes.
	// EN: Configure one healthy leader and two healthy followers, then execute concurrent picks.
	lb := NewClientBalancer(
		ServerEndpoint{Address: "node-1:8400", IsLeader: true, Healthy: true},
		ServerEndpoint{Address: "node-2:8400", IsLeader: false, Healthy: true},
		ServerEndpoint{Address: "node-3:8400", IsLeader: false, Healthy: true},
	)
	wAddr, wDone, _ := lb.Pick(OpWrite)
	defer wDone()
	r1, r1Done, _ := lb.Pick(OpRead)
	defer r1Done()
	r2, r2Done, _ := lb.Pick(OpRead)
	defer r2Done()
	fmt.Printf("write->%s read1->%s read2->%s\n", wAddr, r1, r2)
}
