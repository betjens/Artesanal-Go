package main

import (
	"sync"
	"sync/atomic"
	"testing"
)

// TestFeatureTableConcurrentReadsAndWrites verifica acceso concurrente con RWMutex.
func TestFeatureTableConcurrentReadsAndWrites(t *testing.T) {
	table := NewFeatureTable()
	table.Set("v2", true)

	var wg sync.WaitGroup
	for i := 0; i < 32; i++ {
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

// TestLazyCatalogExecutesOnceUnderContention verifica que sync.Once ejecute la inicializacion una sola vez.
func TestLazyCatalogExecutesOnceUnderContention(t *testing.T) {
	var catalog LazyCatalog
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			items := catalog.Items()
			if len(items) != 3 {
				t.Errorf("len(items) = %d, want 3", len(items))
			}
		}()
	}
	wg.Wait()

	if got := catalog.LoadCount(); got != 1 {
		t.Fatalf("LoadCount() = %d, want exactly 1", got)
	}
}

// TestReadyGateBroadcastWakesAllWaiters comprueba sync.Cond.Broadcast sin sleeps arbitrarios.
func TestReadyGateBroadcastWakesAllWaiters(t *testing.T) {
	gate := NewReadyGate()
	const waiterCount = 8

	var entered sync.WaitGroup
	entered.Add(waiterCount)

	var finished sync.WaitGroup
	finished.Add(waiterCount)

	var awakened atomic.Int32
	for i := 0; i < waiterCount; i++ {
		go func() {
			defer finished.Done()
			// Señalamos entrada justo antes de adquirir el gate; Open() tambien toma gate.mu
			// o despierta via Broadcast si aun no entraron en cond.Wait porque gate.ready ya sera true!
			entered.Done()
			gate.Wait()
			awakened.Add(1)
		}()
	}

	entered.Wait()
	gate.Open()
	finished.Wait()

	if got := awakened.Load(); got != waiterCount {
		t.Fatalf("awakened = %d, want %d", got, waiterCount)
	}
}
