// ES: Pruebas unitarias de procesamiento completo, validación de parámetros y cancelación en workerPool.
// EN: Unit tests for full job processing, configuration validation, and cancellation in workerPool.
package main

import (
	"context"
	"testing"
)

// ES: TestWorkerPoolProcessesEveryJob comprueba que cada trabajo enviado produzca su resultado duplicado.
// EN: TestWorkerPoolProcessesEveryJob verifies that every submitted job produces its doubled output.
func TestWorkerPoolProcessesEveryJob(t *testing.T) {
	// ES: Prepara un canal cerrado con cuatro trabajos conocidos.
	// EN: Prepare a pre-populated closed channel with four known jobs.
	jobs := make(chan int, 4)
	for _, job := range []int{1, 2, 3, 4} {
		jobs <- job
	}
	close(jobs)

	results, err := workerPool(context.Background(), 2, jobs)
	if err != nil {
		t.Fatalf("workerPool returned error: %v", err)
	}

	// ES: Recorre los resultados y comprueba tanto la cantidad procesada como la suma total.
	// EN: Consume all results and assert both the processed item count and total sum.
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

// ES: TestWorkerPoolRejectsZeroWorkers comprueba que una cardinalidad inválida devuelva errInvalidWorkerCount.
// EN: TestWorkerPoolRejectsZeroWorkers verifies that a zero worker count returns errInvalidWorkerCount.
func TestWorkerPoolRejectsZeroWorkers(t *testing.T) {
	if _, err := workerPool(context.Background(), 0, make(chan int)); err != errInvalidWorkerCount {
		t.Fatalf("workerPool error = %v, want %v", err, errInvalidWorkerCount)
	}
}

// ES: TestWorkerPoolCancellation comprueba que cancelar el contexto detenga los workers bloqueados y cierre results.
// EN: TestWorkerPoolCancellation verifies that canceling the context stops blocked workers and closes results.
func TestWorkerPoolCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	jobs := make(chan int)
	results, err := workerPool(ctx, 2, jobs)
	if err != nil {
		t.Fatalf("workerPool returned error: %v", err)
	}

	// ES: Cancela sin enviar trabajos y verifica que el canal de resultados se cierre sin emitir valores.
	// EN: Cancel without sending jobs and verify the results channel closes without emitting any values.
	cancel()
	for range results {
		t.Fatal("canceled worker pool returned a result")
	}
}
