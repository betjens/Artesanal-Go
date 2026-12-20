package main

import (
	"context"
	"errors"
	"strconv"
	"sync"
	"sync/atomic"
)

var errQueueFull = errors.New("email queue is full")
var errPoolStopped = errors.New("worker pool is stopped")

var deliveredCount atomic.Uint64
var failedCount atomic.Uint64

type emailJob struct {
	ID      string `json:"id"`
	To      string `json:"to"`
	Subject string `json:"subject"`
	Body    string `json:"body"`
}

type emailSender interface {
	Send(context.Context, emailJob) error
}

type workerPool struct {
	mu       sync.RWMutex
	queue    chan emailJob
	sender   emailSender
	workers  sync.WaitGroup
	closeOne sync.Once
	nextID   atomic.Uint64
	stopped  bool
}

// newWorkerPool inicia workers y una cola con capacidad fija.
func newWorkerPool(workerCount, queueSize int, sender emailSender) *workerPool {
	if workerCount < 1 {
		workerCount = 1
	}
	if queueSize < 1 {
		queueSize = 1
	}
	pool := &workerPool{queue: make(chan emailJob, queueSize), sender: sender}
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

// work procesa cada trabajo hasta que se cierra la cola.
func (pool *workerPool) work() {
	defer pool.workers.Done()
	for job := range pool.queue {
		if err := pool.sender.Send(context.Background(), job); err != nil {
			failedCount.Add(1)
			continue
		}
		deliveredCount.Add(1)
	}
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
