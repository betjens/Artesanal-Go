package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

// TaskGroup coordina subtareas concurrentes, propaga el primer error y cancela el contexto compartido
// (equivalente artesanal en biblioteca estandar al patron errgroup).
type TaskGroup struct {
	ctx     context.Context
	cancel  context.CancelFunc
	wg      sync.WaitGroup
	errOnce sync.Once
	err     error
}

// NewTaskGroup deriva un contexto cancelable para todas las tareas del grupo.
func NewTaskGroup(parent context.Context) (*TaskGroup, context.Context) {
	ctx, cancel := context.WithCancel(parent)
	return &TaskGroup{ctx: ctx, cancel: cancel}, ctx
}

// Go lanza fn y cancela el contexto del grupo en cuanto la primera tarea falla.
func (group *TaskGroup) Go(fn func(context.Context) error) {
	group.wg.Add(1)
	go func() {
		defer group.wg.Done()
		if err := fn(group.ctx); err != nil {
			group.errOnce.Do(func() {
				group.err = err
				group.cancel()
			})
		}
	}()
}

// Wait espera a que todas las goroutines del grupo terminen y devuelve el primer error registrado.
func (group *TaskGroup) Wait() error {
	group.wg.Wait()
	group.cancel()
	return group.err
}

// WorkWithHeartbeat emite un pulso no bloqueante antes de procesar cada elemento,
// permitiendo a un supervisor comprobar que el worker sigue vivo y avanzando.
func WorkWithHeartbeat(ctx context.Context, items []int) (<-chan struct{}, <-chan int) {
	heartbeats := make(chan struct{}, 1)
	results := make(chan int)
	go func() {
		defer close(heartbeats)
		defer close(results)
		for _, item := range items {
			// Envio no bloqueante de latido: no frena al worker si el monitor aun no leyo el pulso anterior.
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

// HedgedRequest lanza la misma consulta contra multiples replicas en paralelo,
// devuelve la primera respuesta exitosa y cancela inmediatamente a las replicas mas lentas.
func HedgedRequest[T any](parent context.Context, replicas ...func(context.Context) (T, error)) (T, error) {
	var zero T
	if len(replicas) == 0 {
		return zero, errors.New("no replicas provided")
	}

	ctx, cancel := context.WithCancel(parent)
	defer cancel()

	type outcome struct {
		val T
		err error
	}
	// Buffer de tamano len(replicas) garantiza que ninguna goroutine perdedora se filtre al escribir.
	outcomes := make(chan outcome, len(replicas))
	for _, replica := range replicas {
		fn := replica
		go func() {
			val, err := fn(ctx)
			outcomes <- outcome{val: val, err: err}
		}()
	}

	var lastErr error
	for i := 0; i < len(replicas); i++ {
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

// TokenBucket implementa rate limiting concurrente continuo con reloj explicito para tests deterministas.
type TokenBucket struct {
	mu         sync.Mutex
	capacity   float64
	tokens     float64
	refillRate float64 // tokens por segundo
	lastRefill time.Time
}

// NewTokenBucket crea un limitador lleno inicialmente a su capacidad maxima (burst).
func NewTokenBucket(capacity, refillPerSecond float64, start time.Time) *TokenBucket {
	return &TokenBucket{
		capacity:   capacity,
		tokens:     capacity,
		refillRate: refillPerSecond,
		lastRefill: start,
	}
}

// AllowAt recarga tokens proporcionalmente al tiempo transcurrido hasta `now` y consume 1 token si alcanza.
func (bucket *TokenBucket) AllowAt(now time.Time) bool {
	bucket.mu.Lock()
	defer bucket.mu.Unlock()

	if elapsed := now.Sub(bucket.lastRefill).Seconds(); elapsed > 0 {
		bucket.tokens += elapsed * bucket.refillRate
		if bucket.tokens > bucket.capacity {
			bucket.tokens = bucket.capacity
		}
		bucket.lastRefill = now
	}
	if bucket.tokens < 1.0 {
		return false
	}
	bucket.tokens -= 1.0
	return true
}

func main() {
	ctx := context.Background()
	winner, _ := HedgedRequest(ctx,
		func(context.Context) (string, error) { return "replica-fast", nil },
	)
	now := time.Now()
	limiter := NewTokenBucket(2, 1, now)
	fmt.Printf("winner=%s allow1=%t allow2=%t allow3=%t\n",
		winner, limiter.AllowAt(now), limiter.AllowAt(now), limiter.AllowAt(now))
}
