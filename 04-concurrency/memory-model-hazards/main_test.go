// ES: Pruebas de ordenación de cerrojos sin interbloqueos, resolución de livelocks y planificación equitativa.
// EN: Tests for deadlock-free lock ordering, livelock resolution, and fair FIFO scheduling.
package main

import (
	"sync"
	"testing"
)

// ES: TestTransferOrderedPreventsDeadlockUnderOpposingTransfers ejecuta 200 transferencias opuestas concurrentes.
// EN: TestTransferOrderedPreventsDeadlockUnderOpposingTransfers runs 200 opposing transfers concurrently.
func TestTransferOrderedPreventsDeadlockUnderOpposingTransfers(t *testing.T) {
	a := &SafeAccount{ID: 1, balance: 1000}
	b := &SafeAccount{ID: 2, balance: 1000}

	// ES: Lanza pares de goroutines transfiriendo en direcciones contrarias para estresar el orden de bloqueo.
	// EN: Spawn pairs of goroutines transferring in opposite directions to stress lock acquisition order.
	var wg sync.WaitGroup
	for range 100 {
		wg.Add(2)
		go func() {
			defer wg.Done()
			_ = TransferOrdered(a, b, 5)
		}()
		go func() {
			defer wg.Done()
			_ = TransferOrdered(b, a, 5)
		}()
	}
	wg.Wait()

	// ES: Verifica conservación del saldo total y rechazo de transferencias hacia la misma cuenta.
	// EN: Verify total balance conservation invariant and rejection of self-transfers.
	if total := a.Balance() + b.Balance(); total != 2000 {
		t.Fatalf("total balance = %d, want 2000", total)
	}
	if err := TransferOrdered(a, a, 10); err == nil {
		t.Fatal("expected error when transferring to same account")
	}
}

// ES: TestLivelockVsAsymmetricResolution comprueba que la política simétrica cicla y la asimétrica converge en 2 pasos.
// EN: TestLivelockVsAsymmetricResolution verifies that symmetric policy cycles while asymmetric priority converges in 2 steps.
func TestLivelockVsAsymmetricResolution(t *testing.T) {
	if crossed, _ := SimulateHallwayLivelock(10); crossed {
		t.Fatal("expected symmetric actors to remain in livelock")
	}
	crossed, steps := SimulateHallwayAsymmetric(10)
	if !crossed || steps != 2 {
		t.Fatalf("asymmetric resolution = (crossed=%t, step=%d), want (true, 2)", crossed, steps)
	}
}

// ES: TestFairTicketSchedulerServesEveryActor comprueba que ningún actor sufra inanición en la cola FIFO.
// EN: TestFairTicketSchedulerServesEveryActor verifies that every actor is served fairly without starvation.
func TestFairTicketSchedulerServesEveryActor(t *testing.T) {
	served := FairTicketScheduler([]string{"greedy", "polite", "greedy", "polite"})
	if served["greedy"] != 2 || served["polite"] != 2 {
		t.Fatalf("served counts = %v, want 2 each", served)
	}
}
