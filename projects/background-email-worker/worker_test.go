package main

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

type recordingSender struct {
	jobs    chan emailJob
	started chan struct{}
	release chan struct{}
}

// Send registra el trabajo y puede pausarlo para llenar la cola en una prueba.
func (sender recordingSender) Send(_ context.Context, job emailJob) error {
	if sender.started != nil {
		sender.started <- struct{}{}
		<-sender.release
	}
	sender.jobs <- job
	return nil
}

// TestWorkerDeliversAcceptedJob comprueba que un worker procesa un trabajo.
func TestWorkerDeliversAcceptedJob(t *testing.T) {
	sender := recordingSender{jobs: make(chan emailJob, 1)}
	pool := newWorkerPool(1, 1, sender)
	defer pool.shutdown()
	id, err := pool.submit("ana@example.com", "Hola", "Mensaje")
	if err != nil {
		t.Fatal(err)
	}
	select {
	case job := <-sender.jobs:
		if job.ID != id || job.To != "ana@example.com" || job.Subject != "Hola" {
			t.Fatalf("delivered job = %+v", job)
		}
	case <-time.After(time.Second):
		t.Fatal("worker did not deliver the queued job")
	}
}

// TestQueueFullAndShutdown comprueba backpressure y cierre del pool.
func TestQueueFullAndShutdown(t *testing.T) {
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
	if _, err := pool.submit("b@example.com", "dos", "body"); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.submit("c@example.com", "tres", "body"); !errors.Is(err, errQueueFull) {
		t.Fatalf("submit on full queue error = %v", err)
	}
	close(sender.release)
	pool.shutdown()
	if _, err := pool.submit("d@example.com", "cuatro", "body"); !errors.Is(err, errPoolStopped) {
		t.Fatalf("submit after shutdown error = %v", err)
	}
	if len(sender.jobs) != 2 {
		t.Fatalf("delivered jobs = %d, want 2", len(sender.jobs))
	}
}

type flakySender struct {
	mu           sync.Mutex
	failAttempts map[string]int
	calls        map[string]int
	permanentErr error
	delivered    chan emailJob
}

func (sender *flakySender) Send(_ context.Context, job emailJob) error {
	sender.mu.Lock()
	sender.calls[job.ID]++
	attempt := sender.calls[job.ID]
	failures := sender.failAttempts[job.ID]
	permanent := sender.permanentErr
	sender.mu.Unlock()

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

// TestWorkerTransientFailureRecoversOnRetry verifica recuperacion en el segundo intento sin llegar a la DLQ.
func TestWorkerTransientFailureRecoversOnRetry(t *testing.T) {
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
	select {
	case job := <-sender.delivered:
		if job.ID != id {
			t.Fatalf("delivered id = %q, want %q", job.ID, id)
		}
	case <-time.After(time.Second):
		t.Fatal("job did not recover on retry")
	}
	pool.shutdown()

	if pool.delivered.Load() != 1 || pool.retried.Load() != 1 || pool.failed.Load() != 0 {
		t.Fatalf("counters delivered=%d retried=%d failed=%d", pool.delivered.Load(), pool.retried.Load(), pool.failed.Load())
	}
	if items := pool.deadLetterSnapshot(); len(items) != 0 {
		t.Fatalf("unexpected dead letters = %+v", items)
	}
}

// TestWorkerPermanentFailurePopulatesBoundedDLQ comprueba agotamiento de intentos y cota de memoria en la DLQ.
func TestWorkerPermanentFailurePopulatesBoundedDLQ(t *testing.T) {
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
