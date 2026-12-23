package main

import (
	"errors"
	"testing"
)

// TestClientBalancerRoutesWritesToLeaderAndReadsToLeastLoadedFollowers verifica el picker de Libro 03 Cap. 09.
func TestClientBalancerRoutesWritesToLeaderAndReadsToLeastLoadedFollowers(t *testing.T) {
	lb := NewClientBalancer(
		ServerEndpoint{Address: "leader-1", IsLeader: true, Healthy: true},
		ServerEndpoint{Address: "follower-a", IsLeader: false, Healthy: true},
		ServerEndpoint{Address: "follower-b", IsLeader: false, Healthy: true},
	)

	// 1. Las escrituras siempre van al lider.
	writeTarget, doneWrite, err := lb.Pick(OpWrite)
	if err != nil || writeTarget != "leader-1" {
		t.Fatalf("Pick(OpWrite) = (%q, %v), want leader-1", writeTarget, err)
	}
	defer doneWrite()

	// 2. Mantenemos una lectura en vuelo en follower-a; la siguiente lectura debe elegir follower-b (menor InFlight!).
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

	// 3. Si ambos seguidores caen, las lecturas hacen fallback al lider saludable; si el lider tambien cae, falla limpio.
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
