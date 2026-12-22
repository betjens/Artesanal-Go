package main

import (
	"sync"
	"testing"
)

// TestTransferOrderedPreventsDeadlockUnderOpposingTransfers ejecuta transferencias cruzadas concurrentes.
func TestTransferOrderedPreventsDeadlockUnderOpposingTransfers(t *testing.T) {
	a := &SafeAccount{ID: 1, balance: 1000}
	b := &SafeAccount{ID: 2, balance: 1000}

	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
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

	// La suma total es una invariante conservada sin carreras ni interbloqueos.
	if total := a.Balance() + b.Balance(); total != 2000 {
		t.Fatalf("total balance = %d, want 2000", total)
	}
	if err := TransferOrdered(a, a, 10); err == nil {
		t.Fatal("expected error when transferring to same account")
	}
}

// TestLivelockVsAsymmetricResolution comprueba que la simetria cicla y la asimetria progresa.
func TestLivelockVsAsymmetricResolution(t *testing.T) {
	if crossed, _ := SimulateHallwayLivelock(10); crossed {
		t.Fatal("expected symmetric actors to remain in livelock")
	}
	crossed, steps := SimulateHallwayAsymmetric(10)
	if !crossed || steps != 2 {
		t.Fatalf("asymmetric resolution = (crossed=%t, step=%d), want (true, 2)", crossed, steps)
	}
}

// TestFairTicketSchedulerServesEveryActor comprueba reparto sin inanicion.
func TestFairTicketSchedulerServesEveryActor(t *testing.T) {
	served := FairTicketScheduler([]string{"greedy", "polite", "greedy", "polite"})
	if served["greedy"] != 2 || served["polite"] != 2 {
		t.Fatalf("served counts = %v, want 2 each", served)
	}
}
