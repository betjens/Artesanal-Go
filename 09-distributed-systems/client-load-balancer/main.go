package main

import (
	"errors"
	"fmt"
	"sync"
)

// OperationKind distingue si el cliente desea ejecutar una mutacion o una consulta de lectura.
type OperationKind int

const (
	OpRead OperationKind = iota
	OpWrite
)

// ErrNoHealthyTarget indica que el picker no encontro ninguna instancia saludable compatible con la operacion.
var ErrNoHealthyTarget = errors.New("no healthy target available for operation")

// ServerEndpoint describe el rol, salud y carga en vuelo conocidos por el balanceador del lado cliente.
type ServerEndpoint struct {
	Address  string
	IsLeader bool
	Healthy  bool
	InFlight int
}

// ClientBalancer combina resolucion local de topologia con un picker consciente de rol (Leader/Follower),
// salud y menor carga en vuelo (Least-In-Flight con desempate round-robin).
type ClientBalancer struct {
	mu        sync.Mutex
	endpoints []ServerEndpoint
	rrCursor  int
}

// NewClientBalancer crea un balanceador del lado cliente con la topologia descubierta inicial.
func NewClientBalancer(initial ...ServerEndpoint) *ClientBalancer {
	cp := append([]ServerEndpoint(nil), initial...)
	return &ClientBalancer{endpoints: cp}
}

// UpdateHealth cambia el estado de salud observado de un destino (por ejemplo tras un health check o fallo RPC).
func (balancer *ClientBalancer) UpdateHealth(address string, healthy bool) {
	balancer.mu.Lock()
	defer balancer.mu.Unlock()
	for i := range balancer.endpoints {
		if balancer.endpoints[i].Address == address {
			balancer.endpoints[i].Healthy = healthy
		}
	}
}

// Pick selecciona el destino optimo e incrementa su contador `InFlight`; devuelve una funcion `done` para liberarlo.
func (balancer *ClientBalancer) Pick(op OperationKind) (string, func(), error) {
	balancer.mu.Lock()
	defer balancer.mu.Unlock()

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

	// OpRead: prioriza seguidores saludables con menor InFlight (desempatando de forma circular).
	bestIdx := balancer.selectLeastLoaded(false)
	if bestIdx == -1 {
		// Fallback: si no hay ningun seguidor sano, el lider sano puede atender la lectura.
		bestIdx = balancer.selectLeastLoaded(true)
	}
	if bestIdx == -1 {
		return "", nil, ErrNoHealthyTarget
	}

	balancer.endpoints[bestIdx].InFlight++
	balancer.rrCursor = (bestIdx + 1) % len(balancer.endpoints)
	addr := balancer.endpoints[bestIdx].Address
	return addr, balancer.releaseFn(addr), nil
}

func (balancer *ClientBalancer) selectLeastLoaded(allowLeader bool) int {
	n := len(balancer.endpoints)
	bestIdx := -1
	for offset := 0; offset < n; offset++ {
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

func main() {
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
