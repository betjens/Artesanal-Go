// ES: Pruebas unitarias de entrega, backpressure, reintentos y Dead-Letter Queue del worker pool.
// EN: Unit tests for worker pool delivery, backpressure, retries, and Dead-Letter Queue behavior.
package main

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

// ES: recordingSender captura trabajos entregados y permite sincronizar pausas deterministas en pruebas.
// EN: recordingSender captures delivered jobs and allows deterministic pause synchronization in tests.
type recordingSender struct {
	jobs    chan emailJob
	started chan struct{}
	release chan struct{}
}

// ES: Send registra el trabajo enviado y opcionalmente bloquea hasta recibir señal de liberación.
// EN: Send records the dispatched job and optionally blocks until receiving a release signal.
func (sender recordingSender) Send(_ context.Context, job emailJob) error {
	if sender.started != nil {
		sender.started <- struct{}{}
		<-sender.release
	}
	sender.jobs <- job
	return nil
}

// ES: TestWorkerDeliversAcceptedJob comprueba que un worker procesa y entrega un trabajo aceptado.
// EN: TestWorkerDeliversAcceptedJob verifies that a worker processes and delivers an accepted job.
func TestWorkerDeliversAcceptedJob(t *testing.T) {
	// ES: Inicia un pool con un worker y envía un mensaje de prueba.
	// EN: Start a single-worker pool and submit a test email job.
	sender := recordingSender{jobs: make(chan emailJob, 1)}
	pool := newWorkerPool(1, 1, sender)
	defer pool.shutdown()
	id, err := pool.submit("ana@example.com", "Hola", "Mensaje")
	if err != nil {
		t.Fatal(err)
	}

	// ES: Espera la entrega por canal verificando que coincidan ID, destinatario y asunto.
	// EN: Wait for channel delivery and verify matching ID, recipient, and subject.
	select {
	case job := <-sender.jobs:
		if job.ID != id || job.To != "ana@example.com" || job.Subject != "Hola" {
			t.Fatalf("delivered job = %+v", job)
		}
	case <-time.After(time.Second):
		t.Fatal("worker did not deliver the queued job")
	}
}

// ES: TestQueueFullAndShutdown comprueba el rechazo por cola llena y el drenaje completo al cerrar.
// EN: TestQueueFullAndShutdown verifies full-queue backpressure rejection and full drain on shutdown.
func TestQueueFullAndShutdown(t *testing.T) {
	// ES: Retiene al único worker en ejecución para saturar determinísticamente el canal de tamaño 1.
	// EN: Hold the single running worker so the capacity-1 queue saturates deterministically.
	sender := recordingSender{jobs: make(chan emailJob, 2), started: make(chan struct{}, 1), release: make(chan struct{})}
	pool := newWorkerPool(1, 1, sender)
	if _, err := pool.submit("a@example.com", "uno", "body"); err != nil {
		t.Fatal(err)
	}
	select {
	case <-sender.started:
	case <-time.After(time.Second):
		t.Fatal("worker did not start")
	}

	// ES: Llena el único hueco en cola y verifica que el tercer envío falle con errQueueFull.
	// EN: Fill the sole queue slot and verify that the third submission fails with errQueueFull.
	if _, err := pool.submit("b@example.com", "dos", "body"); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.submit("c@example.com", "tres", "body"); !errors.Is(err, errQueueFull) {
		t.Fatalf("submit on full queue error = %v", err)
	}

	// ES: Libera al worker, cierra el pool y comprueba errPoolStopped y total de entregas.
	// EN: Release the worker, shut down the pool, and assert errPoolStopped and total deliveries.
	close(sender.release)
	pool.shutdown()
	if _, err := pool.submit("d@example.com", "cuatro", "body"); !errors.Is(err, errPoolStopped) {
		t.Fatalf("submit after shutdown error = %v", err)
	}
	if len(sender.jobs) != 2 {
		t.Fatalf("delivered jobs = %d, want 2", len(sender.jobs))
	}
}

// ES: flakySender simula fallos transitorios por ID o errores SMTP permanentes de forma segura.
// EN: flakySender thread-safely simulates per-ID transient failures or permanent SMTP errors.
type flakySender struct {
	mu           sync.Mutex
	failAttempts map[string]int
	calls        map[string]int
	permanentErr error
	delivered    chan emailJob
}

// ES: Send contabiliza cada intento y falla según la política transitoria o permanente configurada.
// EN: Send counts each attempt and fails according to the configured transient or permanent policy.
func (sender *flakySender) Send(_ context.Context, job emailJob) error {
	// ES: Incrementa el número de llamadas bajo mutex y lee umbrales de fallo para el trabajo.
	// EN: Increment the call count under mutex and read failure thresholds for the job.
	sender.mu.Lock()
	sender.calls[job.ID]++
	attempt := sender.calls[job.ID]
	failures := sender.failAttempts[job.ID]
	permanent := sender.permanentErr
	sender.mu.Unlock()

	// ES: Devuelve error permanente o transitorio cuando corresponde, o notifica entrega exitosa.
	// EN: Return permanent or transient errors when applicable, or notify successful delivery.
	if permanent != nil {
		return permanent
	}
	if attempt <= failures {
		return errors.New("temporary smtp failure")
	}
	if sender.delivered != nil {
		sender.delivered <- job
	}
	return nil
}

// ES: TestWorkerTransientFailureRecoversOnRetry verifica recuperación en el segundo intento sin tocar la DLQ.
// EN: TestWorkerTransientFailureRecoversOnRetry verifies recovery on the second attempt without hitting the DLQ.
func TestWorkerTransientFailureRecoversOnRetry(t *testing.T) {
	// ES: Configura un fallo transitorio en el primer intento de email-1.
	// EN: Configure a single transient failure on the first attempt of email-1.
	sender := &flakySender{
		failAttempts: map[string]int{"email-1": 1},
		calls:        make(map[string]int),
		delivered:    make(chan emailJob, 1),
	}
	pool := newWorkerPool(1, 2, sender)
	id, err := pool.submit("ana@example.com", "Reintento", "Cuerpo")
	if err != nil {
		t.Fatal(err)
	}

	// ES: Espera la entrega tras el reintento y cierra el pool para consolidar contadores.
	// EN: Await delivery after retry and shut down the pool to settle counters.
	select {
	case job := <-sender.delivered:
		if job.ID != id {
			t.Fatalf("delivered id = %q, want %q", job.ID, id)
		}
	case <-time.After(time.Second):
		t.Fatal("job did not recover on retry")
	}
	pool.shutdown()

	// ES: Verifica contadores exactos (1 entregado, 1 reintento, 0 fallidos) y DLQ vacía.
	// EN: Verify exact counters (1 delivered, 1 retried, 0 failed) and an empty DLQ.
	if pool.delivered.Load() != 1 || pool.retried.Load() != 1 || pool.failed.Load() != 0 {
		t.Fatalf("counters delivered=%d retried=%d failed=%d", pool.delivered.Load(), pool.retried.Load(), pool.failed.Load())
	}
	if items := pool.deadLetterSnapshot(); len(items) != 0 {
		t.Fatalf("unexpected dead letters = %+v", items)
	}
}

// ES: TestWorkerPermanentFailurePopulatesBoundedDLQ comprueba agotamiento de intentos y rotación circular de la DLQ.
// EN: TestWorkerPermanentFailurePopulatesBoundedDLQ verifies retry exhaustion and circular eviction in the bounded DLQ.
func TestWorkerPermanentFailurePopulatesBoundedDLQ(t *testing.T) {
	// ES: Crea un pool con cota de DLQ igual a 2 y envía 3 trabajos destinados a fallar.
	// EN: Create a pool with a DLQ cap of 2 and submit 3 jobs destined to fail permanently.
	sender := &flakySender{
		calls:        make(map[string]int),
		permanentErr: errors.New("mailbox rejected permanently"),
	}
	pool := newWorkerPoolWithConfig(1, 4, 3, 2, sender)
	for _, recipient := range []string{"first@example.com", "second@example.com", "third@example.com"} {
		if _, err := pool.submit(recipient, "Aviso", "Contenido"); err != nil {
			t.Fatal(err)
		}
	}
	pool.shutdown()

	// ES: Comprueba que los 3 trabajos fallaron y que la DLQ retuvo únicamente los 2 más recientes.
	// EN: Verify all 3 jobs failed and that the bounded DLQ retained only the 2 newest entries.
	if pool.failed.Load() != 3 || pool.delivered.Load() != 0 {
		t.Fatalf("counters failed=%d delivered=%d", pool.failed.Load(), pool.delivered.Load())
	}
	items := pool.deadLetterSnapshot()
	if len(items) != 2 {
		t.Fatalf("dead letters len = %d, want 2 (bounded)", len(items))
	}
	if items[0].Job.To != "second@example.com" || items[1].Job.To != "third@example.com" {
		t.Fatalf("unexpected bounded DLQ items = %+v", items)
	}
	if items[1].Attempts != 3 || items[1].Error != "mailbox rejected permanently" {
		t.Fatalf("dead letter metadata = %+v", items[1])
	}
}
