package main

import (
	"context"
	"errors"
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
