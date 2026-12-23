package main

import (
	"errors"
	"fmt"
	"net/http"
	"sync"
	"sync/atomic"
	"time"
)

// ErrThrottled indica que se alcanzo el presupuesto de llamadas en la ventana actual.
var ErrThrottled = errors.New("call throttled: rate budget exhausted")

// Throttle limita la frecuencia maxima de invocaciones usando un reloj explicito para pruebas sin sleeps.
type Throttle struct {
	mu          sync.Mutex
	maxTokens   int
	tokens      int
	refillEvery time.Duration
	lastTick    time.Time
}

// NewThrottle inicializa un limitador con capacidad `maxPerWindow` que se repone cada `window`.
func NewThrottle(maxPerWindow int, window time.Duration, start time.Time) *Throttle {
	return &Throttle{
		maxTokens:   maxPerWindow,
		tokens:      maxPerWindow,
		refillEvery: window,
		lastTick:    start,
	}
}

// Call ejecuta fn si queda presupuesto; recarga ventanas completas transcurridas hasta `now`.
func (t *Throttle) Call(now time.Time, fn func() (string, error)) (string, error) {
	t.mu.Lock()
	if elapsed := now.Sub(t.lastTick); elapsed >= t.refillEvery && t.refillEvery > 0 {
		windows := int(elapsed / t.refillEvery)
		t.tokens += windows * t.maxTokens
		if t.tokens > t.maxTokens {
			t.tokens = t.maxTokens
		}
		t.lastTick = t.lastTick.Add(time.Duration(windows) * t.refillEvery)
	}
	if t.tokens <= 0 {
		t.mu.Unlock()
		return "", ErrThrottled
	}
	t.tokens--
	t.mu.Unlock()
	return fn()
}

// DebounceFirst (leading-edge debounce de Cloud Native Go Cap. 4):
// ejecuta la primera llamada de una rafaga y devuelve el resultado cacheado hasta que pase un silencio >= quietGap.
type DebounceFirst struct {
	mu         sync.Mutex
	quietGap   time.Duration
	threshold  time.Time
	lastResult string
	lastErr    error
}

// NewDebounceFirst crea un debouncer que absorbe rafagas continuas con brecha menor a quietGap.
func NewDebounceFirst(quietGap time.Duration) *DebounceFirst {
	return &DebounceFirst{quietGap: quietGap}
}

// Call invoca fn solo si `now` supero el umbral de silencio; cada llamada extiende el umbral `now + quietGap`.
func (d *DebounceFirst) Call(now time.Time, fn func() (string, error)) (string, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	defer func() {
		d.threshold = now.Add(d.quietGap)
	}()

	if d.threshold.IsZero() || !now.Before(d.threshold) {
		d.lastResult, d.lastErr = fn()
	}
	return d.lastResult, d.lastErr
}

// LoadSheddingMiddleware rechaza inmediatamente con 503 cuando ya hay `maxInFlight` peticiones activas,
// protegiendo al proceso de agotamiento de memoria bajo sobrecarga (Cloud Native Go Cap. 9).
func LoadSheddingMiddleware(maxInFlight int, next http.Handler) http.Handler {
	sem := make(chan struct{}, maxInFlight)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case sem <- struct{}{}:
			defer func() { <-sem }()
			next.ServeHTTP(w, r)
		default:
			w.Header().Set("Retry-After", "1")
			http.Error(w, "server overloaded: load shedding active", http.StatusServiceUnavailable)
		}
	})
}

// HealthProbesHandler separa estrictamente Liveness (`/livez`) de Readiness (`/readyz`).
// Si la BD cae temporalmente, `/readyz` devuelve 503 (saca al pod del balanceador),
// pero `/livez` DEBE seguir devolviendo 200 OK para que Kubernetes no reinicie todos los pods en cascada!
func HealthProbesHandler(dependencyHealthy *atomic.Bool, work http.HandlerFunc) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /livez", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("alive"))
	})
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, _ *http.Request) {
		if !dependencyHealthy.Load() {
			http.Error(w, "backing dependency unavailable", http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ready"))
	})
	mux.HandleFunc("GET /work", work)
	return mux
}

func main() {
	t0 := time.Now()
	deb := NewDebounceFirst(time.Second)
	calls := 0
	_, _ = deb.Call(t0, func() (string, error) { calls++; return "ok", nil })
	_, _ = deb.Call(t0.Add(200*time.Millisecond), func() (string, error) { calls++; return "ok2", nil })
	fmt.Printf("debounced-executions=%d\n", calls)
}
