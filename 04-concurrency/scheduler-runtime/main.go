// ES: Paralelismo acotado por CPU y particionado en bloques sin contención sobre el planificador de Go.
// EN: CPU-bounded parallelism and contention-free chunk partitioning on top of the Go scheduler.
package main

import (
	"fmt"
	"runtime"
	"sync"
)

// ES: effectiveCPUWorkers ajusta el número de particiones según el tamaño de entrada y GOMAXPROCS.
// EN: effectiveCPUWorkers clamps the partition count based on input length and GOMAXPROCS.
func effectiveCPUWorkers(itemCount, requestedWorkers int) int {
	if itemCount <= 0 {
		return 0
	}
	// ES: Usa GOMAXPROCS cuando no se especifica un número explícito y evita crear workers vacíos.
	// EN: Fall back to GOMAXPROCS when requestedWorkers <= 0 and avoid creating empty worker partitions.
	workers := requestedWorkers
	if workers <= 0 {
		workers = runtime.GOMAXPROCS(0)
	}
	if workers > itemCount {
		workers = itemCount
	}
	return workers
}

// ES: ParallelChunkSum divide una suma intensiva en CPU en sub-rangos disjuntos acumulados localmente en pila.
// EN: ParallelChunkSum splits a CPU-bound sum into disjoint sub-slices accumulated locally on each stack.
func ParallelChunkSum(values []int, requestedWorkers int) int {
	workers := effectiveCPUWorkers(len(values), requestedWorkers)
	if workers == 0 {
		return 0
	}
	// ES: Atajo secuencial directo cuando solo se requiere un único worker efectivo.
	// EN: Fast sequential path when only a single effective worker is needed.
	if workers == 1 {
		total := 0
		for _, v := range values {
			total += v
		}
		return total
	}

	partials := make([]int, workers)
	chunkSize := (len(values) + workers - 1) / workers

	// ES: Reparte bloques contiguos y escribe en partials[slot] una sola vez al terminar cada goroutine.
	// EN: Partition contiguous chunks and write to partials[slot] only once when each goroutine finishes.
	var wg sync.WaitGroup
	for w := range workers {
		start := w * chunkSize
		if start >= len(values) {
			break
		}
		end := min(start+chunkSize, len(values))

		wg.Add(1)
		go func(slot int, slice []int) {
			defer wg.Done()
			// ES: Acumulador local en registro o pila que evita invalidar líneas de caché entre núcleos.
			// EN: Stack/register-local accumulator avoiding cross-core cache-line invalidation.
			localSum := 0
			for _, v := range slice {
				localSum += v
			}
			partials[slot] = localSum
		}(w, values[start:end])
	}
	wg.Wait()

	// ES: Reduce los subtotales independientes tras la barrera de sincronización.
	// EN: Reduce the independent subtotals after the synchronization barrier.
	total := 0
	for _, partial := range partials {
		total += partial
	}
	return total
}

// ES: main suma los enteros del 1 al 100 usando tantos workers como núcleos lógicos expone GOMAXPROCS.
// EN: main sums integers 1 through 100 using as many workers as logical cores reported by GOMAXPROCS.
func main() {
	data := make([]int, 100)
	for i := range data {
		data[i] = i + 1
	}
	fmt.Printf("gomaxprocs=%d sum=%d\n", runtime.GOMAXPROCS(0), ParallelChunkSum(data, 0))
}
