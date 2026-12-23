package main

import (
	"context"
	"errors"
	"strconv"
	"sync"
	"sync/atomic"
)

const (
	defaultMaxAttempts    = 3
	defaultMaxDeadLetters = 64
)

var errQueueFull = errors.New("email queue is full")
var errPoolStopped = errors.New("worker pool is stopped")

type emailJob struct {
	ID      string `json:"id"`
	To      string `json:"to"`
	Subject string `json:"subject"`
	Body    string `json:"body"`
}

type deadLetter struct {
	Job      emailJob `json:"job"`
	Attempts int      `json:"attempts"`
	Error    string   `json:"error"`
}

type emailSender interface {
	Send(context.Context, emailJob) error
}

type workerPool struct {
	mu          sync.RWMutex
	queue       chan emailJob
	sender      emailSender
	maxAttempts int
	dlqCap      int
	dlqMu       sync.RWMutex
	deadLetters []deadLetter
	workers     sync.WaitGroup
	closeOne    sync.Once
	nextID      atomic.Uint64
	delivered   atomic.Uint64
	retried     atomic.Uint64
	failed      atomic.Uint64
	stopped     bool
}

// newWorkerPool inicia workers con cola acotada, 3 intentos maximos y DLQ en memoria.
func newWorkerPool(workerCount, queueSize int, sender emailSender) *workerPool {
	return newWorkerPoolWithConfig(workerCount, queueSize, defaultMaxAttempts, defaultMaxDeadLetters, sender)
}

// newWorkerPoolWithConfig permite ajustar concurrencia, cola, reintentos y capacidad de DLQ.
func newWorkerPoolWithConfig(workerCount, queueSize, maxAttempts, dlqCap int, sender emailSender) *workerPool {
	if workerCount < 1 {
		workerCount = 1
	}
	if queueSize < 1 {
		queueSize = 1
	}
	if maxAttempts < 1 {
		maxAttempts = 1
	}
	if dlqCap < 1 {
		dlqCap = 1
	}
	pool := &workerPool{
		queue:       make(chan emailJob, queueSize),
		sender:      sender,
		maxAttempts: maxAttempts,
		dlqCap:      dlqCap,
	}
	for range workerCount {
		pool.workers.Add(1)
		go pool.work()
	}
	return pool
}

// submit agrega un trabajo o informa que no hay espacio disponible.
func (pool *workerPool) submit(to, subject, body string) (string, error) {
	pool.mu.RLock()
	defer pool.mu.RUnlock()
	if pool.stopped {
		return "", errPoolStopped
	}
	job := emailJob{ID: "email-" + strconv.FormatUint(pool.nextID.Add(1), 10), To: to, Subject: subject, Body: body}
	select {
	case pool.queue <- job:
		return job.ID, nil
	default:
		return "", errQueueFull
	}
}

// work procesa cada trabajo con reintentos inmediatos acotados y deriva fallos definitivos a la DLQ.
func (pool *workerPool) work() {
	defer pool.workers.Done()
	for job := range pool.queue {
		var lastErr error
		delivered := false
		for attempt := 1; attempt <= pool.maxAttempts; attempt++ {
			lastErr = pool.sender.Send(context.Background(), job)
			if lastErr == nil {
				pool.delivered.Add(1)
				delivered = true
				break
			}
			if attempt < pool.maxAttempts {
				pool.retried.Add(1)
			}
		}
		if !delivered {
			pool.failed.Add(1)
			pool.recordDeadLetter(deadLetter{
				Job:      job,
				Attempts: pool.maxAttempts,
				Error:    lastErr.Error(),
			})
		}
	}
}

// recordDeadLetter guarda un correo fallido en una cola circular acotada en memoria.
func (pool *workerPool) recordDeadLetter(entry deadLetter) {
	pool.dlqMu.Lock()
	defer pool.dlqMu.Unlock()
	if len(pool.deadLetters) >= pool.dlqCap {
		copy(pool.deadLetters, pool.deadLetters[1:])
		pool.deadLetters[len(pool.deadLetters)-1] = entry
		return
	}
	pool.deadLetters = append(pool.deadLetters, entry)
}

// deadLetterSnapshot devuelve una copia segura de los correos en la Dead-Letter Queue.
func (pool *workerPool) deadLetterSnapshot() []deadLetter {
	pool.dlqMu.RLock()
	defer pool.dlqMu.RUnlock()
	snapshot := make([]deadLetter, len(pool.deadLetters))
	copy(snapshot, pool.deadLetters)
	return snapshot
}

// shutdown bloquea nuevos trabajos y espera a que se drene la cola.
func (pool *workerPool) shutdown() {
	pool.closeOne.Do(func() {
		pool.mu.Lock()
		pool.stopped = true
		close(pool.queue)
		pool.mu.Unlock()
		pool.workers.Wait()
	})
}
