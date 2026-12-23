// ES: Pruebas concurrentes para sync.RWMutex, sync.Once y difusión con sync.Cond.
// EN: Concurrency tests for sync.RWMutex, sync.Once, and sync.Cond broadcast wakeups.
package main

import (
	"sync"
	"sync/atomic"
	"testing"
)

// ES: TestFeatureTableConcurrentReadsAndWrites verifica lecturas y escrituras simultáneas protegidas por RWMutex.
// EN: TestFeatureTableConcurrentReadsAndWrites verifies concurrent reads and writes guarded by RWMutex.
func TestFeatureTableConcurrentReadsAndWrites(t *testing.T) {
	table := NewFeatureTable()
	table.Set("v2", true)

	// ES: Mezcla lectores frecuentes con escritores periódicos para validar seguridad bajo detector de carreras.
	// EN: Mix frequent readers with periodic writers to validate race-free synchronization.
	var wg sync.WaitGroup
	for i := range 32 {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			if id%8 == 0 {
				table.Set("v2", true)
			}
			if !table.Enabled("v2") {
				t.Error("expected v2 flag to remain true")
			}
		}(i)
	}
	wg.Wait()
}

// ES: TestLazyCatalogExecutesOnceUnderContention comprueba que sync.Once ejecute la carga una única vez ante 50 lectores.
// EN: TestLazyCatalogExecutesOnceUnderContention verifies sync.Once runs initialization once across 50 concurrent callers.
func TestLazyCatalogExecutesOnceUnderContention(t *testing.T) {
	var catalog LazyCatalog
	var wg sync.WaitGroup
	// ES: Dispara 50 goroutines compitiendo por inicializar y leer el catálogo simultáneamente.
	// EN: Launch 50 goroutines racing to initialize and read the catalog simultaneously.
	for range 50 {
		wg.Go(func() {
			items := catalog.Items()
			if len(items) != 3 {
				t.Errorf("len(items) = %d, want 3", len(items))
			}
		})
	}
	wg.Wait()

	if got := catalog.LoadCount(); got != 1 {
		t.Fatalf("LoadCount() = %d, want exactly 1", got)
	}
}

// ES: TestReadyGateBroadcastWakesAllWaiters comprueba que Broadcast despierte a todas las goroutines sin usar sleeps.
// EN: TestReadyGateBroadcastWakesAllWaiters verifies that Broadcast wakes all waiting goroutines without arbitrary sleeps.
func TestReadyGateBroadcastWakesAllWaiters(t *testing.T) {
	gate := NewReadyGate()
	const waiterCount = 8

	var entered sync.WaitGroup
	entered.Add(waiterCount)

	var finished sync.WaitGroup
	finished.Add(waiterCount)

	// ES: Coordina la entrada de los consumidores con WaitGroups antes de abrir la compuerta.
	// EN: Coordinate consumer startup with WaitGroups before opening the gate via Broadcast.
	var awakened atomic.Int32
	for range waiterCount {
		go func() {
			defer finished.Done()
			entered.Done()
			gate.Wait()
			awakened.Add(1)
		}()
	}

	entered.Wait()
	gate.Open()
	finished.Wait()

	// ES: Verifica que las 8 goroutines hayan cruzado la barrera tras el Broadcast.
	// EN: Assert that all 8 goroutines passed the barrier following Broadcast.
	if got := awakened.Load(); got != waiterCount {
		t.Fatalf("awakened = %d, want %d", got, waiterCount)
	}
}
