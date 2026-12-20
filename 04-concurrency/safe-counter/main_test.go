package main

import (
	"sync"
	"testing"
)

// TestCounterAddConcurrent comprueba que las actualizaciones concurrentes no se pierden.
func TestCounterAddConcurrent(t *testing.T) {
	const workers = 8
	const increments = 1000
	var counter Counter
	var group sync.WaitGroup

	for worker := 0; worker < workers; worker++ {
		group.Add(1)
		go func() {
			defer group.Done()
			for count := 0; count < increments; count++ {
				counter.Add()
			}
		}()
	}
	group.Wait()

	if got, want := counter.Value(), workers*increments; got != want {
		t.Fatalf("counter value = %d, want %d", got, want)
	}
}
