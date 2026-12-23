// ES: Pool concurrente de workers con cola acotada, reintentos y Dead-Letter Queue circular.
// EN: Concurrent worker pool with bounded queue, retry attempts, and circular Dead-Letter Queue.
package main

import (
	"context"
	"errors"
	"strconv"
	"sync"
	"sync/atomic"
)

// ES: Parámetros por defecto de reintentos máximos por trabajo y capacidad máxima de la DLQ.
// EN: Default parameters for maximum attempts per job and maximum DLQ capacity.
const (
	defaultMaxAttempts    = 3
	defaultMaxDeadLetters = 64
)

// ES: errQueueFull indica que el canal acotado alcanzó su capacidad máxima (backpressure).
// EN: errQueueFull indicates that the bounded channel reached maximum capacity (backpressure).
var errQueueFull = errors.New("email queue is full")

// ES: errPoolStopped indica que el pool ya inició su apagado y no acepta nuevos trabajos.
// EN: errPoolStopped indicates that the pool has started shutting down and rejects new jobs.
var errPoolStopped = errors.New("worker pool is stopped")

// ES: emailJob modela una tarea individual de envío de correo encolada en memoria.
// EN: emailJob models an individual email delivery task queued in memory.
type emailJob struct {
	ID      string `json:"id"`
	To      string `json:"to"`
	Subject string `json:"subject"`
	Body    string `json:"body"`
}

// ES: deadLetter conserva un trabajo fallido junto con el total de intentos y el último error.
// EN: deadLetter retains a failed job alongside its total attempt count and final error message.
type deadLetter struct {
	Job      emailJob `json:"job"`
	Attempts int      `json:"attempts"`
	Error    string   `json:"error"`
}

// ES: emailSender abstrae el transporte encargado de entregar cada mensaje de correo.
// EN: emailSender abstracts the transport responsible for delivering each email message.
type emailSender interface {
	Send(context.Context, emailJob) error
}

// ES: workerPool coordina workers concurrentes, métricas atómicas, cierre seguro y DLQ acotada.
// EN: workerPool coordinates concurrent workers, atomic metrics, safe shutdown, and a bounded DLQ.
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

// ES: newWorkerPool inicia un pool con cola acotada, 3 intentos máximos y DLQ de 64 entradas.
// EN: newWorkerPool starts a pool with a bounded queue, 3 max attempts, and a 64-entry DLQ.
func newWorkerPool(workerCount, queueSize int, sender emailSender) *workerPool {
	return newWorkerPoolWithConfig(workerCount, queueSize, defaultMaxAttempts, defaultMaxDeadLetters, sender)
}

// ES: newWorkerPoolWithConfig permite configurar concurrencia, tamaño de cola, reintentos y cota de DLQ.
// EN: newWorkerPoolWithConfig configures worker concurrency, queue size, retry limit, and DLQ cap.
func newWorkerPoolWithConfig(workerCount, queueSize, maxAttempts, dlqCap int, sender emailSender) *workerPool {
	// ES: Normaliza cotas mínimas para evitar configuraciones degeneradas o bloqueos.
	// EN: Clamp minimum bounds to prevent degenerate configurations or deadlocks.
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

	// ES: Construye la estructura del pool y lanza las goroutines consumidoras.
	// EN: Build the pool state and spawn the consumer worker goroutines.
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

// ES: submit encola un trabajo de forma no bloqueante o devuelve error si la cola está llena o cerrada.
// EN: submit enqueues a job non-blockingly or returns an error when the queue is full or closed.
func (pool *workerPool) submit(to, subject, body string) (string, error) {
	// ES: Protege con RLock contra el cierre concurrente del canal en shutdown.
	// EN: Hold RLock to guard against concurrent channel closure during shutdown.
	pool.mu.RLock()
	defer pool.mu.RUnlock()
	if pool.stopped {
		return "", errPoolStopped
	}

	// ES: Asigna identificador secuencial e intenta enviar sin bloquear al productor HTTP.
	// EN: Assign a sequential job ID and attempt a non-blocking send for the HTTP producer.
	job := emailJob{ID: "email-" + strconv.FormatUint(pool.nextID.Add(1), 10), To: to, Subject: subject, Body: body}
	select {
	case pool.queue <- job:
		return job.ID, nil
	default:
		return "", errQueueFull
	}
}

// ES: work consume trabajos de la cola aplicando reintentos acotados y registro en DLQ ante fallo definitivo.
// EN: work consumes queued jobs, applying bounded retries and recording terminal failures in the DLQ.
func (pool *workerPool) work() {
	defer pool.workers.Done()
	for job := range pool.queue {
		// ES: Ejecuta hasta maxAttempts intentos contabilizando entregas exitosas y reintentos.
		// EN: Execute up to maxAttempts deliveries while tracking successful sends and retries.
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

		// ES: Si todos los intentos fallaron, incrementa failed y archiva el trabajo en la DLQ.
		// EN: If every attempt failed, increment failed and archive the job in the DLQ.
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

// ES: recordDeadLetter inserta un correo fallido descartando el más antiguo si se alcanzó dlqCap.
// EN: recordDeadLetter inserts a failed email, evicting the oldest entry once dlqCap is reached.
func (pool *workerPool) recordDeadLetter(entry deadLetter) {
	// ES: Desplaza la ventana circular cuando la DLQ en memoria está llena.
	// EN: Shift the circular window when the in-memory DLQ is at capacity.
	pool.dlqMu.Lock()
	defer pool.dlqMu.Unlock()
	if len(pool.deadLetters) >= pool.dlqCap {
		copy(pool.deadLetters, pool.deadLetters[1:])
		pool.deadLetters[len(pool.deadLetters)-1] = entry
		return
	}
	pool.deadLetters = append(pool.deadLetters, entry)
}

// ES: deadLetterSnapshot devuelve una copia inmutable del contenido actual de la Dead-Letter Queue.
// EN: deadLetterSnapshot returns an immutable copy of the current Dead-Letter Queue contents.
func (pool *workerPool) deadLetterSnapshot() []deadLetter {
	// ES: Copia bajo RLock para aislar a los lectores HTTP de escrituras concurrentes.
	// EN: Copy under RLock to isolate HTTP readers from concurrent worker writes.
	pool.dlqMu.RLock()
	defer pool.dlqMu.RUnlock()
	snapshot := make([]deadLetter, len(pool.deadLetters))
	copy(snapshot, pool.deadLetters)
	return snapshot
}

// ES: shutdown impide nuevas admisiones, cierra la cola una sola vez y espera a que los workers terminen.
// EN: shutdown blocks new submissions, closes the queue once, and waits for all workers to finish.
func (pool *workerPool) shutdown() {
	pool.closeOne.Do(func() {
		pool.mu.Lock()
		pool.stopped = true
		close(pool.queue)
		pool.mu.Unlock()
		pool.workers.Wait()
	})
}
