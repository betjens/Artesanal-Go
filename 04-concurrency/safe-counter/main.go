package main

import (
	"fmt"
	"sync"
)

// Counter protege el estado compartido con un mutex.
type Counter struct {
	mu    sync.Mutex
	value int
}

// Add incrementa el contador mientras mantiene el bloqueo.
func (counter *Counter) Add() {
	counter.mu.Lock()
	defer counter.mu.Unlock()
	counter.value++
}

// Value obtiene el contador con el mismo bloqueo usado al modificarlo.
func (counter *Counter) Value() int {
	counter.mu.Lock()
	defer counter.mu.Unlock()
	return counter.value
}

// main espera a todas las goroutines antes de leer el resultado compartido.
func main() {
	var counter Counter
	var workers sync.WaitGroup
	for worker := 0; worker < 4; worker++ {
		workers.Add(1)
		go func() {
			defer workers.Done()
			for count := 0; count < 100; count++ {
				counter.Add()
			}
		}()
	}
	workers.Wait()
	fmt.Println("counter:", counter.Value())
}
