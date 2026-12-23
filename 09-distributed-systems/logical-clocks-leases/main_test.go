// ES: Pruebas unitarias de orden causal Happens-Before con LamportClock y proteccion de almacenamiento con fencing tokens.
// EN: Unit tests for Happens-Before causal ordering with LamportClock and storage protection via fencing tokens.
package main

import (
	"errors"
	"testing"
	"time"
)

// ES: TestLamportClockPreservesHappensBeforeAcrossSkewedNodes comprueba que la recepcion siempre supera la marca de envio.
// EN: TestLamportClockPreservesHappensBeforeAcrossSkewedNodes verifies that receive timestamps strictly exceed send timestamps.
func TestLamportClockPreservesHappensBeforeAcrossSkewedNodes(t *testing.T) {
	// ES: El emisor avanza 6 ticks antes de comunicarse con un receptor cuyo contador estaba en 0.
	// EN: Advance the sender 6 ticks before messaging a receiver whose counter started at 0.
	var sender, receiver LamportClock
	for range 5 {
		sender.Tick()
	}
	sentAt := sender.Tick()
	gotAt := receiver.Witness(sentAt)
	if gotAt <= sentAt || gotAt != 7 {
		t.Fatalf("receiver Lamport timestamp = %d, want 7 (> sentAt %d)", gotAt, sentAt)
	}
}

// ES: TestFencingTokensPreventCorruptWriteAfterGCPause verifica que un token expirado no corrompa escrituras posteriores.
// EN: TestFencingTokensPreventCorruptWriteAfterGCPause verifies that an expired lease token cannot corrupt newer writes.
func TestFencingTokensPreventCorruptWriteAfterGCPause(t *testing.T) {
	t0 := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	var leases LeaseCoordinator
	storage := NewFencedStorage()

	// ES: client-1 adquiere el lease inicial; mientras sigue vigente, client-2 recibe ErrLeaseHeld.
	// EN: client-1 acquires the initial lease; while unexpired, client-2 receives ErrLeaseHeld.
	token1, err := leases.Acquire("client-1", t0, 5*time.Second)
	if err != nil || token1 != 1 {
		t.Fatalf("client-1 acquire = (%d, %v)", token1, err)
	}
	if _, err := leases.Acquire("client-2", t0.Add(2*time.Second), 5*time.Second); !errors.Is(err, ErrLeaseHeld) {
		t.Fatalf("acquire before expiry error = %v, want ErrLeaseHeld", err)
	}

	// ES: Tras 6 segundos el lease de client-1 expira; client-2 obtiene token 2 y actualiza el recurso.
	// EN: After 6 seconds client-1's lease expires; client-2 acquires token 2 and updates the resource.
	token2, err := leases.Acquire("client-2", t0.Add(6*time.Second), 5*time.Second)
	if err != nil || token2 != 2 {
		t.Fatalf("client-2 acquire after expiry = (%d, %v), want token 2", token2, err)
	}
	if err := storage.Write(token2, "config", "valid-v2"); err != nil {
		t.Fatalf("client-2 write error: %v", err)
	}

	// ES: client-1 despierta de su pausa e intenta escribir con token 1, siendo bloqueado por FencedStorage.
	// EN: client-1 wakes up from its pause and attempts to write with token 1, getting rejected by FencedStorage.
	if err := storage.Write(token1, "config", "zombie-v1"); !errors.Is(err, ErrStaleFencingToken) {
		t.Fatalf("stale write error = %v, want ErrStaleFencingToken", err)
	}
	if got := storage.Read("config"); got != "valid-v2" {
		t.Fatalf("storage value = %q, want %q", got, "valid-v2")
	}
}
