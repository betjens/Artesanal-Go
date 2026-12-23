// ES: Pruebas unitarias de seleccion por rol, menor carga en vuelo y fallback ante caidas en ClientBalancer.
// EN: Unit tests for role-aware routing, least-in-flight selection, and failover fallback in ClientBalancer.
package main

import (
	"errors"
	"testing"
)

// ES: TestClientBalancerRoutesWritesToLeaderAndReadsToLeastLoadedFollowers verifica enrutamiento por rol, carga y salud.
// EN: TestClientBalancerRoutesWritesToLeaderAndReadsToLeastLoadedFollowers verifies role, load, and health routing.
func TestClientBalancerRoutesWritesToLeaderAndReadsToLeastLoadedFollowers(t *testing.T) {
	lb := NewClientBalancer(
		ServerEndpoint{Address: "leader-1", IsLeader: true, Healthy: true},
		ServerEndpoint{Address: "follower-a", IsLeader: false, Healthy: true},
		ServerEndpoint{Address: "follower-b", IsLeader: false, Healthy: true},
	)

	// ES: 1. Las escrituras deben dirigirse siempre al lider activo.
	// EN: 1. Writes must always route to the active leader.
	writeTarget, doneWrite, err := lb.Pick(OpWrite)
	if err != nil || writeTarget != "leader-1" {
		t.Fatalf("Pick(OpWrite) = (%q, %v), want leader-1", writeTarget, err)
	}
	defer doneWrite()

	// ES: 2. Manteniendo ocupada una lectura en follower-a, la siguiente lectura elige follower-b por menor InFlight.
	// EN: 2. While holding an active read on follower-a, the next read selects follower-b due to lower InFlight load.
	r1, doneR1, err := lb.Pick(OpRead)
	if err != nil || r1 != "follower-a" {
		t.Fatalf("first read = (%q, %v), want follower-a", r1, err)
	}
	r2, doneR2, err := lb.Pick(OpRead)
	if err != nil || r2 != "follower-b" {
		t.Fatalf("second read while follower-a busy = (%q, %v), want follower-b", r2, err)
	}
	doneR1()
	doneR2()

	// ES: 3. Si ambos seguidores caen, las lecturas hacen fallback al lider; si el lider tambien cae, retorna error limpio.
	// EN: 3. If both followers go down, reads fall back to the leader; if the leader also goes down, it fails cleanly.
	lb.UpdateHealth("follower-a", false)
	lb.UpdateHealth("follower-b", false)
	fallbackTarget, doneFallback, err := lb.Pick(OpRead)
	if err != nil || fallbackTarget != "leader-1" {
		t.Fatalf("fallback read = (%q, %v), want leader-1", fallbackTarget, err)
	}
	doneFallback()

	lb.UpdateHealth("leader-1", false)
	if _, _, err := lb.Pick(OpWrite); !errors.Is(err, ErrNoHealthyTarget) {
		t.Fatalf("Pick(OpWrite) with dead leader error = %v, want ErrNoHealthyTarget", err)
	}
}
