// ES: Pruebas de ausencia de carreras de datos sobre Counter bajo alta contención concurrente.
// EN: Data-race-free concurrency tests for Counter under heavy parallel contention.
package main

import (
	"sync"
	"testing"
)

// ES: TestCounterAddConcurrent comprueba que ningún incremento concurrente se pierda entre múltiples goroutines.
// EN: TestCounterAddConcurrent verifies that no concurrent increments are lost across multiple goroutines.
func TestCounterAddConcurrent(t *testing.T) {
	const workers = 8
	const increments = 1000
	var counter Counter
	var group sync.WaitGroup

	// ES: Lanza workers concurrentes con group.Go y sincroniza su finalización con Wait.
	// EN: Launch concurrent workers via group.Go and synchronize completion with Wait.
	for range workers {
		group.Go(func() {
			for range increments {
				counter.Add()
			}
		})
	}
	group.Wait()

	// ES: Comprueba que el valor final coincida exactamente con workers * increments.
	// EN: Assert that the final counter value matches workers * increments exactly.
	if got, want := counter.Value(), workers*increments; got != want {
		t.Fatalf("counter value = %d, want %d", got, want)
	}
}
