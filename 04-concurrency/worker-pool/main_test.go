package main

import (
	"context"
	"testing"
)

// TestWorkerPoolProcessesEveryJob comprueba que cada entrada produce un resultado.
func TestWorkerPoolProcessesEveryJob(t *testing.T) {
	jobs := make(chan int, 4)
	for _, job := range []int{1, 2, 3, 4} {
		jobs <- job
	}
	close(jobs)

	results, err := workerPool(context.Background(), 2, jobs)
	if err != nil {
		t.Fatalf("workerPool returned error: %v", err)
	}
	count := 0
	total := 0
	for result := range results {
		count++
		total += result
	}
	if count != 4 || total != 20 {
		t.Fatalf("processed %d jobs with sum %d, want 4 jobs with sum 20", count, total)
	}
}

// TestWorkerPoolRejectsZeroWorkers comprueba la validacion de configuracion.
func TestWorkerPoolRejectsZeroWorkers(t *testing.T) {
	if _, err := workerPool(context.Background(), 0, make(chan int)); err != errInvalidWorkerCount {
		t.Fatalf("workerPool error = %v, want %v", err, errInvalidWorkerCount)
	}
}

// TestWorkerPoolCancellation comprueba que el contexto puede detener workers bloqueados.
func TestWorkerPoolCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	jobs := make(chan int)
	results, err := workerPool(ctx, 2, jobs)
	if err != nil {
		t.Fatalf("workerPool returned error: %v", err)
	}
	cancel()
	for range results {
		t.Fatal("canceled worker pool returned a result")
	}
}
