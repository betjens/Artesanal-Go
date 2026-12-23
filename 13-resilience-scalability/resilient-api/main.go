// ES: Demuestra patrones de resiliencia en Go: circuit breaker, retry exponencial con contexto, failover e idempotencia HTTP.
// EN: Demonstrates resilience patterns in Go: circuit breaker, context-aware exponential retry, failover, and HTTP idempotency.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"
)

// ES: errCircuitOpen indica que el disyuntor rechaza llamadas rapidamente mientras la dependencia se recupera.
// EN: errCircuitOpen indicates that the circuit breaker is failing fast while the dependency recovers.
var errCircuitOpen = errors.New("circuit breaker is open")

// ES: circuitBreaker contabiliza fallos consecutivos y abre temporalmente el circuito al alcanzar el umbral.
// EN: circuitBreaker tracks consecutive failures and temporarily trips open once the threshold is reached.
type circuitBreaker struct {
	mu           sync.Mutex
	failures     int
	threshold    int
	openDuration time.Duration
	openUntil    time.Time
}

// ES: paymentStore almacena respuestas previas indexadas por Idempotency-Key para evitar cobros duplicados.
// EN: paymentStore caches prior responses indexed by Idempotency-Key to prevent duplicate payment charges.
type paymentStore struct {
	mu     sync.Mutex
	byKey  map[string]string
	nextID int
}

// ES: call ejecuta una operacion protegida y abre el circuito tras fallos consecutivos.
// EN: call executes a protected operation and opens the circuit after consecutive failures.
func (breaker *circuitBreaker) call(now time.Time, operation func() error) error {
	// ES: Rechazar de inmediato si el circuito sigue abierto o restablecerlo si ya expiro la pausa.
	// EN: Fail fast if the circuit is still open or reset its state once the cooldown window elapsed.
	breaker.mu.Lock()
	if now.Before(breaker.openUntil) {
		breaker.mu.Unlock()
		return errCircuitOpen
	}
	if !breaker.openUntil.IsZero() {
		breaker.failures = 0
		breaker.openUntil = time.Time{}
	}
	breaker.mu.Unlock()

	// ES: Ejecutar la operacion fuera del mutex y actualizar el contador de fallos segun el resultado.
	// EN: Run the operation outside the mutex and update the failure counter based on the outcome.
	err := operation()
	breaker.mu.Lock()
	defer breaker.mu.Unlock()
	if err != nil {
		breaker.failures++
		if breaker.failures >= breaker.threshold {
			breaker.openUntil = now.Add(breaker.openDuration)
		}
		return err
	}
	breaker.failures = 0
	return nil
}

// ES: retry reintenta una operacion con backoff exponencial hasta tener exito, agotar intentos o cancelar el contexto.
// EN: retry retries an operation with exponential backoff until success, exhausted attempts, or context cancellation.
func retry(ctx context.Context, attempts int, delay time.Duration, operation func() error) error {
	// ES: Validar parametros de entrada antes de iniciar el bucle de reintentos.
	// EN: Validate retry parameters before starting the retry loop.
	if attempts < 1 || delay < 0 {
		return errors.New("attempts must be positive and delay cannot be negative")
	}

	// ES: Ejecutar cada intento respetando cancelacion del contexto y duplicando la espera entre fallos.
	// EN: Execute each attempt honoring context cancellation and doubling the wait duration between failures.
	var err error
	for attempt := range attempts {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err = operation(); err == nil {
			return nil
		}
		if attempt+1 == attempts {
			break
		}
		timer := time.NewTimer(delay << attempt)
		select {
		case <-ctx.Done():
			if !timer.Stop() {
				<-timer.C
			}
			return ctx.Err()
		case <-timer.C:
		}
	}
	return err
}

// ES: failover intenta secuencialmente los destinos configurados y devuelve al primer exito.
// EN: failover sequentially tries configured destinations and returns on the first successful call.
func failover(ctx context.Context, destinations ...func(context.Context) error) error {
	// ES: Recorrer cada destino verificando el contexto y conservando el ultimo error observado.
	// EN: Iterate through each destination checking context state and recording the last observed error.
	var lastError error
	for _, destination := range destinations {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := destination(ctx); err == nil {
			return nil
		} else {
			lastError = err
		}
	}
	if lastError == nil {
		return errors.New("no destinations configured")
	}
	return lastError
}

// ES: newHandler registra el endpoint de salud y un endpoint POST /payments idempotente.
// EN: newHandler registers the health check endpoint and an idempotent POST /payments endpoint.
func newHandler() (http.Handler, *paymentStore) {
	store := &paymentStore{byKey: make(map[string]string), nextID: 1}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	// ES: Exigir cabecera Idempotency-Key y reproducir exactamente el mismo pago si la clave ya fue procesada.
	// EN: Require Idempotency-Key header and replay the exact same payment payload if the key was already processed.
	mux.HandleFunc("POST /payments", func(w http.ResponseWriter, r *http.Request) {
		key := r.Header.Get("Idempotency-Key")
		if key == "" {
			http.Error(w, "Idempotency-Key is required", http.StatusBadRequest)
			return
		}
		store.mu.Lock()
		defer store.mu.Unlock()
		result, found := store.byKey[key]
		if !found {
			result = fmt.Sprintf(`{"id":%d,"status":"accepted"}`, store.nextID)
			store.nextID++
			store.byKey[key] = result
		}
		w.Header().Set("Content-Type", "application/json")
		if found {
			w.Header().Set("Idempotency-Replayed", "true")
			w.WriteHeader(http.StatusOK)
		} else {
			w.WriteHeader(http.StatusCreated)
		}
		_, _ = w.Write([]byte(result))
	})
	return mux, store
}

// ES: writeJSON serializa una respuesta JSON estableciendo Content-Type y codigo de estado.
// EN: writeJSON serializes a JSON response setting Content-Type and HTTP status code.
func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

// ES: main arranca la API resiliente con timeouts explicitos en el puerto 8083.
// EN: main starts the resilient API server with explicit timeouts on port 8083.
func main() {
	handler, _ := newHandler()
	server := &http.Server{
		Addr:              ":8083",
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	log.Fatal(server.ListenAndServe())
}
