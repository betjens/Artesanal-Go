// ES: Implementa patrones de estabilidad y control de carga: throttle por ventana, leading-edge debounce, load shedding y sondas HTTP.
// EN: Implements stability and load-control patterns: windowed throttle, leading-edge debounce, load shedding, and HTTP health probes.
package main

import (
	"errors"
	"fmt"
	"net/http"
	"sync"
	"sync/atomic"
	"time"
)

// ES: ErrThrottled indica que se agoto el presupuesto de llamadas permitidas en la ventana actual.
// EN: ErrThrottled indicates that the allowed call budget in the current window has been exhausted.
var ErrThrottled = errors.New("call throttled: rate budget exhausted")

// ES: Throttle limita la frecuencia maxima de invocaciones usando un reloj explicito para pruebas deterministas.
// EN: Throttle caps maximum invocation frequency using an explicit clock for deterministic testing.
type Throttle struct {
	mu          sync.Mutex
	maxTokens   int
	tokens      int
	refillEvery time.Duration
	lastTick    time.Time
}

// ES: NewThrottle inicializa un limitador con capacidad maxPerWindow que se recarga cada intervalo window.
// EN: NewThrottle initializes a rate limiter with maxPerWindow capacity that refills every window interval.
func NewThrottle(maxPerWindow int, window time.Duration, start time.Time) *Throttle {
	return &Throttle{
		maxTokens:   maxPerWindow,
		tokens:      maxPerWindow,
		refillEvery: window,
		lastTick:    start,
	}
}

// ES: Call ejecuta fn si queda presupuesto disponible tras recargar las ventanas completas transcurridas hasta now.
// EN: Call executes fn if budget remains after refilling any full windows elapsed up to now.
func (t *Throttle) Call(now time.Time, fn func() (string, error)) (string, error) {
	// ES: Recargar fichas proporcionalmente a las ventanas completas transcurridas desde la ultima marca.
	// EN: Refill tokens proportionally to the full windows elapsed since the last recorded tick.
	t.mu.Lock()
	if elapsed := now.Sub(t.lastTick); elapsed >= t.refillEvery && t.refillEvery > 0 {
		windows := int(elapsed / t.refillEvery)
		t.tokens += windows * t.maxTokens
		if t.tokens > t.maxTokens {
			t.tokens = t.maxTokens
		}
		t.lastTick = t.lastTick.Add(time.Duration(windows) * t.refillEvery)
	}

	// ES: Rechazar con ErrThrottled si no quedan fichas o descontar una antes de ejecutar fn fuera del candado.
	// EN: Reject with ErrThrottled when out of tokens or consume one before running fn outside the lock.
	if t.tokens <= 0 {
		t.mu.Unlock()
		return "", ErrThrottled
	}
	t.tokens--
	t.mu.Unlock()
	return fn()
}

// ES: DebounceFirst ejecuta la primera llamada de una rafaga y reutiliza su resultado hasta superar un silencio quietGap.
// EN: DebounceFirst executes the leading call of a burst and reuses its cached result until a quietGap elapses.
type DebounceFirst struct {
	mu         sync.Mutex
	quietGap   time.Duration
	threshold  time.Time
	lastResult string
	lastErr    error
}

// ES: NewDebounceFirst crea un debouncer de flanco inicial que absorbe rafagas con separacion menor a quietGap.
// EN: NewDebounceFirst creates a leading-edge debouncer that absorbs bursts separated by less than quietGap.
func NewDebounceFirst(quietGap time.Duration) *DebounceFirst {
	return &DebounceFirst{quietGap: quietGap}
}

// ES: Call invoca fn solo cuando now supera el umbral de silencio y extiende dicho umbral en cada llamada.
// EN: Call invokes fn only when now passes the quiet threshold and extends that threshold on every call.
func (d *DebounceFirst) Call(now time.Time, fn func() (string, error)) (string, error) {
	// ES: Proteger el estado compartido y posponer el umbral de silencio al finalizar cada invocacion.
	// EN: Guard shared state and push the quiet threshold forward when each invocation completes.
	d.mu.Lock()
	defer d.mu.Unlock()

	defer func() {
		d.threshold = now.Add(d.quietGap)
	}()

	// ES: Ejecutar la funcion subyacente solo en la primera llamada o tras cumplirse el intervalo de silencio.
	// EN: Execute the underlying function only on the initial call or after the quiet interval has elapsed.
	if d.threshold.IsZero() || !now.Before(d.threshold) {
		d.lastResult, d.lastErr = fn()
	}
	return d.lastResult, d.lastErr
}

// ES: LoadSheddingMiddleware rechaza con 503 Service Unavailable cuando ya existen maxInFlight peticiones activas.
// EN: LoadSheddingMiddleware rejects requests with 503 Service Unavailable once maxInFlight concurrent requests are active.
func LoadSheddingMiddleware(maxInFlight int, next http.Handler) http.Handler {
	sem := make(chan struct{}, maxInFlight)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// ES: Adquirir un turno no bloqueante en el semaforo o descartar carga inmediatamente con Retry-After.
		// EN: Acquire a non-blocking slot from the semaphore or shed load immediately with Retry-After.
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

// ES: HealthProbesHandler separa la sonda de vida (/livez) de la sonda de disponibilidad (/readyz).
// EN: HealthProbesHandler strictly separates the liveness probe (/livez) from the readiness probe (/readyz).
func HealthProbesHandler(dependencyHealthy *atomic.Bool, work http.HandlerFunc) http.Handler {
	// ES: Mantener /livez siempre en 200 OK mientras el proceso viva y condicionar /readyz a la salud de dependencias.
	// EN: Keep /livez returning 200 OK while the process is alive and gate /readyz on backing dependency health.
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

// ES: main ejecuta una demostracion rapida del debouncer absorbiendo una segunda llamada en rafaga.
// EN: main runs a quick demonstration of the debouncer absorbing a second burst call.
func main() {
	// ES: Invocar dos llamadas separadas por 200ms sobre una ventana de silencio de 1s e imprimir las ejecuciones reales.
	// EN: Trigger two calls 200ms apart against a 1s quiet window and print the actual execution count.
	t0 := time.Now()
	deb := NewDebounceFirst(time.Second)
	calls := 0
	_, _ = deb.Call(t0, func() (string, error) { calls++; return "ok", nil })
	_, _ = deb.Call(t0.Add(200*time.Millisecond), func() (string, error) { calls++; return "ok2", nil })
	fmt.Printf("debounced-executions=%d\n", calls)
}
