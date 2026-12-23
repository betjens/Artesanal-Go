// ES: Grupo acotado de workers concurrentes con propagación de cancelación mediante context.Context.
// EN: Bounded concurrent worker pool with cancellation propagation via context.Context.
package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

// ES: errInvalidWorkerCount indica que se solicitó crear un pool con menos de un worker.
// EN: errInvalidWorkerCount indicates that a pool was requested with fewer than one worker.
var errInvalidWorkerCount = errors.New("worker count must be positive")

// ES: workerPool procesa trabajos con un número fijo de goroutines y cierra el canal de salida al terminar todas.
// EN: workerPool processes jobs with a fixed number of goroutines and closes the results channel once all exit.
func workerPool(ctx context.Context, workerCount int, jobs <-chan int) (<-chan int, error) {
	if workerCount < 1 {
		return nil, errInvalidWorkerCount
	}

	results := make(chan int)
	var workers sync.WaitGroup
	// ES: Inicia workerCount goroutines que leen de jobs y abortan si el contexto se cancela.
	// EN: Spawn workerCount goroutines reading from jobs and aborting promptly upon context cancellation.
	for range workerCount {
		workers.Go(func() {
			for {
				select {
				case <-ctx.Done():
					return
				case job, open := <-jobs:
					if !open {
						return
					}
					select {
					case results <- job * 2:
					case <-ctx.Done():
						return
					}
				}
			}
		})
	}

	// ES: Espera en segundo plano a todos los workers antes de cerrar el canal de resultados.
	// EN: Wait for all workers in a background closer goroutine before closing the results channel.
	go func() {
		workers.Wait()
		close(results)
	}()
	return results, nil
}

// ES: main alimenta cuatro trabajos a un pool de dos workers y acumula la suma procesada.
// EN: main feeds four jobs into a two-worker pool and accumulates the processed sum.
func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// ES: Carga los trabajos de entrada y cierra el canal para señalar fin de flujo a los workers.
	// EN: Enqueue input jobs and close the channel to signal end-of-stream to the workers.
	jobs := make(chan int, 4)
	for _, job := range []int{1, 2, 3, 4} {
		jobs <- job
	}
	close(jobs)

	results, err := workerPool(ctx, 2, jobs)
	if err != nil {
		fmt.Println("start workers:", err)
		return
	}

	// ES: Drena todos los resultados emitidos hasta que el pool cierre el canal de salida.
	// EN: Drain all emitted results until the worker pool closes the output channel.
	total := 0
	count := 0
	for result := range results {
		total += result
		count++
	}
	fmt.Printf("jobs: %d result-sum: %d\n", count, total)
}
