package main

import (
	"fmt"
	"runtime"
	"sync"
)

// effectiveCPUWorkers ajusta el grado de paralelismo para tareas intensivas en CPU:
// nunca crea mas particiones que len(values) ni excede GOMAXPROCS cuando workers <= 0.
func effectiveCPUWorkers(itemCount, requestedWorkers int) int {
	if itemCount <= 0 {
		return 0
	}
	workers := requestedWorkers
	if workers <= 0 {
		workers = runtime.GOMAXPROCS(0)
	}
	if workers > itemCount {
		workers = itemCount
	}
	return workers
}

// ParallelChunkSum divide un calculo CPU-bound en bloques contiguos independientes.
// Cada goroutine acumula en una variable local en su propia pila (cero contencion y cero false sharing)
// y solo escribe su subtotal una vez al terminar.
func ParallelChunkSum(values []int, requestedWorkers int) int {
	workers := effectiveCPUWorkers(len(values), requestedWorkers)
	if workers == 0 {
		return 0
	}
	if workers == 1 {
		total := 0
		for _, v := range values {
			total += v
		}
		return total
	}

	partials := make([]int, workers)
	chunkSize := (len(values) + workers - 1) / workers

	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		start := w * chunkSize
		if start >= len(values) {
			break
		}
		end := start + chunkSize
		if end > len(values) {
			end = len(values)
		}

		wg.Add(1)
		go func(slot int, slice []int) {
			defer wg.Done()
			localSum := 0 // Acumulador en registro/pila: evita invalidar lineas de cache entre nucleos.
			for _, v := range slice {
				localSum += v
			}
			partials[slot] = localSum
		}(w, values[start:end])
	}
	wg.Wait()

	total := 0
	for _, partial := range partials {
		total += partial
	}
	return total
}

func main() {
	data := make([]int, 100)
	for i := range data {
		data[i] = i + 1
	}
	fmt.Printf("gomaxprocs=%d sum=%d\n", runtime.GOMAXPROCS(0), ParallelChunkSum(data, 0))
}
