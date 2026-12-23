package main

import (
	"errors"
	"testing"
	"time"
)

// TestLamportClockPreservesHappensBeforeAcrossSkewedNodes comprueba causalidad sin relojes fisicos.
func TestLamportClockPreservesHappensBeforeAcrossSkewedNodes(t *testing.T) {
	var sender, receiver LamportClock
	for i := 0; i < 5; i++ {
		sender.Tick()
	}
	sentAt := sender.Tick() // 6
	gotAt := receiver.Witness(sentAt)
	if gotAt <= sentAt || gotAt != 7 {
		t.Fatalf("receiver Lamport timestamp = %d, want 7 (> sentAt %d)", gotAt, sentAt)
	}
}

// TestFencingTokensPreventCorruptWriteAfterGCPause reproduce el escenario clasico de DDIA Cap. 08/09.
func TestFencingTokensPreventCorruptWriteAfterGCPause(t *testing.T) {
	t0 := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	var leases LeaseCoordinator
	storage := NewFencedStorage()

	token1, err := leases.Acquire("client-1", t0, 5*time.Second)
	if err != nil || token1 != 1 {
		t.Fatalf("client-1 acquire = (%d, %v)", token1, err)
	}
	// Mientras el lease sigue vigente, client-2 no puede robarlo.
	if _, err := leases.Acquire("client-2", t0.Add(2*time.Second), 5*time.Second); !errors.Is(err, ErrLeaseHeld) {
		t.Fatalf("acquire before expiry error = %v, want ErrLeaseHeld", err)
	}

	// client-1 se pausa 6 segundos (GC STW o red); en t0+6s el lease expiro y client-2 obtiene token 2.
	token2, err := leases.Acquire("client-2", t0.Add(6*time.Second), 5*time.Second)
	if err != nil || token2 != 2 {
		t.Fatalf("client-2 acquire after expiry = (%d, %v), want token 2", token2, err)
	}
	if err := storage.Write(token2, "config", "valid-v2"); err != nil {
		t.Fatalf("client-2 write error: %v", err)
	}

	// client-1 reanuda ejecucion creyendo que aun tiene el lock e intenta escribir con token 1.
	if err := storage.Write(token1, "config", "zombie-v1"); !errors.Is(err, ErrStaleFencingToken) {
		t.Fatalf("stale write error = %v, want ErrStaleFencingToken", err)
	}
	if got := storage.Read("config"); got != "valid-v2" {
		t.Fatalf("storage value = %q, want %q", got, "valid-v2")
	}
}
