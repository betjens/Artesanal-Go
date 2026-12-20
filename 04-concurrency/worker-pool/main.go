package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

var errInvalidWorkerCount = errors.New("worker count must be positive")

// workerPool procesa trabajos con un numero fijo de goroutines y propaga cancelacion.
func workerPool(ctx context.Context, workerCount int, jobs <-chan int) (<-chan int, error) {
	if workerCount < 1 {
		return nil, errInvalidWorkerCount
	}

	results := make(chan int)
	var workers sync.WaitGroup
	for worker := 0; worker < workerCount; worker++ {
		workers.Add(1)
		go func() {
			defer workers.Done()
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
		}()
	}

	go func() {
		workers.Wait()
		close(results)
	}()
	return results, nil
}

// main cierra la entrada y consume todos los resultados antes de salir.
func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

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
	total := 0
	count := 0
	for result := range results {
		total += result
		count++
	}
	fmt.Printf("jobs: %d result-sum: %d\n", count, total)
}
