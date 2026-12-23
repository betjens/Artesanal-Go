// ES: Contador concurrente seguro protegido mediante exclusión mutua con sync.Mutex.
// EN: Concurrency-safe counter protected by mutual exclusion via sync.Mutex.
package main

import (
	"fmt"
	"sync"
)

// ES: Counter protege el estado entero compartido usando un sync.Mutex interno.
// EN: Counter protects shared integer state using an internal sync.Mutex.
type Counter struct {
	mu    sync.Mutex
	value int
}

// ES: Add incrementa el contador de forma segura manteniendo el cerrojo exclusivo.
// EN: Add safely increments the counter while holding the exclusive lock.
func (counter *Counter) Add() {
	counter.mu.Lock()
	defer counter.mu.Unlock()
	counter.value++
}

// ES: Value lee el valor actual del contador bajo el mismo mutex usado al modificarlo.
// EN: Value reads the current counter value under the same mutex used for writes.
func (counter *Counter) Value() int {
	counter.mu.Lock()
	defer counter.mu.Unlock()
	return counter.value
}

// ES: main lanza cuatro goroutines trabajadoras con WaitGroup.Go y lee el total final sincronizado.
// EN: main spawns four worker goroutines via WaitGroup.Go and reads the synchronized final total.
func main() {
	var counter Counter
	var workers sync.WaitGroup
	// ES: Ejecuta 100 incrementos por goroutine y espera a que todas terminen antes de leer.
	// EN: Run 100 increments per goroutine and wait for all workers to finish before reading.
	for range 4 {
		workers.Go(func() {
			for range 100 {
				counter.Add()
			}
		})
	}
	workers.Wait()
	fmt.Println("counter:", counter.Value())
}
