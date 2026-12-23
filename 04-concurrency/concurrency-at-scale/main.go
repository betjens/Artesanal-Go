// ES: Patrones de concurrencia a escala: grupos con propagación de error, latidos, peticiones cubiertas y limitador de tasa.
// EN: Concurrency-at-scale patterns: error-propagating task groups, heartbeats, hedged requests, and token-bucket rate limiting.
package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

// ES: TaskGroup coordina subtareas concurrentes, propaga el primer error y cancela el contexto compartido.
// EN: TaskGroup coordinates concurrent subtasks, propagates the first error, and cancels the shared context.
type TaskGroup struct {
	ctx     context.Context
	cancel  context.CancelFunc
	wg      sync.WaitGroup
	errOnce sync.Once
	err     error
}

// ES: NewTaskGroup deriva un contexto cancelable compartido por todas las tareas del grupo.
// EN: NewTaskGroup derives a cancelable context shared across all tasks in the group.
func NewTaskGroup(parent context.Context) (*TaskGroup, context.Context) {
	ctx, cancel := context.WithCancel(parent)
	return &TaskGroup{ctx: ctx, cancel: cancel}, ctx
}

// ES: Go lanza fn con wg.Go y cancela el contexto del grupo exactamente una vez cuando ocurre el primer fallo.
// EN: Go launches fn via wg.Go and cancels the group context exactly once upon the first failure.
func (group *TaskGroup) Go(fn func(context.Context) error) {
	group.wg.Go(func() {
		if err := fn(group.ctx); err != nil {
			group.errOnce.Do(func() {
				group.err = err
				group.cancel()
			})
		}
	})
}

// ES: Wait espera a que todas las goroutines del grupo terminen y devuelve el primer error registrado.
// EN: Wait blocks until all goroutines in the group finish and returns the first recorded error.
func (group *TaskGroup) Wait() error {
	group.wg.Wait()
	group.cancel()
	return group.err
}

// ES: WorkWithHeartbeat emite un pulso no bloqueante antes de procesar cada elemento para supervisión de progreso.
// EN: WorkWithHeartbeat emits a non-blocking pulse before processing each item for liveness monitoring.
func WorkWithHeartbeat(ctx context.Context, items []int) (<-chan struct{}, <-chan int) {
	heartbeats := make(chan struct{}, 1)
	results := make(chan int)
	// ES: Procesa elementos cerrando ambos canales al salir y respetando la cancelación del contexto.
	// EN: Process items while closing both channels on exit and honoring context cancellation.
	go func() {
		defer close(heartbeats)
		defer close(results)
		for _, item := range items {
			// ES: Envío no bloqueante de latido para no frenar al worker si el monitor aún no leyó el pulso previo.
			// EN: Non-blocking heartbeat send so the worker never stalls if the monitor has not read the prior pulse yet.
			select {
			case heartbeats <- struct{}{}:
			default:
			}

			select {
			case <-ctx.Done():
				return
			case results <- item * 10:
			}
		}
	}()
	return heartbeats, results
}

// ES: HedgedRequest consulta múltiples réplicas en paralelo, devuelve el primer éxito y cancela las más lentas.
// EN: HedgedRequest queries multiple replicas in parallel, returns the first success, and cancels slower ones.
func HedgedRequest[T any](parent context.Context, replicas ...func(context.Context) (T, error)) (T, error) {
	var zero T
	if len(replicas) == 0 {
		return zero, errors.New("no replicas provided")
	}

	// ES: Deriva un sub-contexto para cancelar inmediatamente las réplicas restantes en cuanto haya una ganadora.
	// EN: Derive a child context to immediately cancel remaining replicas once a winner arrives.
	ctx, cancel := context.WithCancel(parent)
	defer cancel()

	type outcome struct {
		val T
		err error
	}
	// ES: Un canal con capacidad len(replicas) evita que las goroutines perdedoras se filtren al escribir su resultado.
	// EN: A channel buffered to len(replicas) prevents losing goroutines from leaking when sending their outcome.
	outcomes := make(chan outcome, len(replicas))
	for _, replica := range replicas {
		fn := replica
		go func() {
			val, err := fn(ctx)
			outcomes <- outcome{val: val, err: err}
		}()
	}

	// ES: Recoge respuestas hasta hallar una sin error o agotar todas las réplicas disponibles.
	// EN: Collect responses until an error-free result arrives or all replicas are exhausted.
	var lastErr error
	for range replicas {
		select {
		case <-parent.Done():
			return zero, parent.Err()
		case res := <-outcomes:
			if res.err == nil {
				return res.val, nil
			}
			lastErr = res.err
		}
	}
	return zero, lastErr
}

// ES: TokenBucket implementa limitación de tasa continua segura para concurrencia con reloj inyectado.
// EN: TokenBucket implements concurrency-safe continuous rate limiting driven by an injected clock.
type TokenBucket struct {
	mu       sync.Mutex
	capacity float64
	tokens   float64
	// ES: Tasa de recarga expresada en tokens por segundo.
	// EN: Refill rate expressed in tokens per second.
	refillRate float64
	lastRefill time.Time
}

// ES: NewTokenBucket crea un limitador cargado inicialmente a su capacidad máxima de ráfaga.
// EN: NewTokenBucket creates a rate limiter initially filled to its maximum burst capacity.
func NewTokenBucket(capacity, refillPerSecond float64, start time.Time) *TokenBucket {
	return &TokenBucket{
		capacity:   capacity,
		tokens:     capacity,
		refillRate: refillPerSecond,
		lastRefill: start,
	}
}

// ES: AllowAt recarga tokens según el tiempo transcurrido hasta now y consume un token si hay saldo suficiente.
// EN: AllowAt refills tokens based on elapsed time up to now and consumes one token if available.
func (bucket *TokenBucket) AllowAt(now time.Time) bool {
	bucket.mu.Lock()
	defer bucket.mu.Unlock()

	// ES: Calcula la recarga proporcional acotada por la capacidad máxima del cubo.
	// EN: Compute proportional token refill capped at the bucket's maximum capacity.
	if elapsed := now.Sub(bucket.lastRefill).Seconds(); elapsed > 0 {
		bucket.tokens += elapsed * bucket.refillRate
		if bucket.tokens > bucket.capacity {
			bucket.tokens = bucket.capacity
		}
		bucket.lastRefill = now
	}

	// ES: Rechaza la solicitud si aún no se acumuló al menos un token completo.
	// EN: Reject the request when fewer than one full token has accumulated.
	if bucket.tokens < 1.0 {
		return false
	}
	bucket.tokens -= 1.0
	return true
}

// ES: main ejecuta una petición cubierta de ejemplo y verifica el consumo de ráfaga en TokenBucket.
// EN: main runs a sample hedged request and demonstrates burst consumption on a TokenBucket.
func main() {
	ctx := context.Background()
	// ES: Consulta una réplica rápida y evalúa tres intentos consecutivos en el mismo instante.
	// EN: Query a fast replica and evaluate three consecutive token requests at the same timestamp.
	winner, _ := HedgedRequest(ctx,
		func(context.Context) (string, error) { return "replica-fast", nil },
	)
	now := time.Now()
	limiter := NewTokenBucket(2, 1, now)
	fmt.Printf("winner=%s allow1=%t allow2=%t allow3=%t\n",
		winner, limiter.AllowAt(now), limiter.AllowAt(now), limiter.AllowAt(now))
}
