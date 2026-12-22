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

var errCircuitOpen = errors.New("circuit breaker is open")

type circuitBreaker struct {
	mu           sync.Mutex
	failures     int
	threshold    int
	openDuration time.Duration
	openUntil    time.Time
}

type paymentStore struct {
	mu     sync.Mutex
	byKey  map[string]string
	nextID int
}

// call ejecuta una operacion y abre el circuito tras fallos consecutivos.
func (breaker *circuitBreaker) call(now time.Time, operation func() error) error {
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

// retry reintenta con espera creciente hasta el limite o la cancelacion.
func retry(ctx context.Context, attempts int, delay time.Duration, operation func() error) error {
	if attempts < 1 || delay < 0 {
		return errors.New("attempts must be positive and delay cannot be negative")
	}
	var err error
	for attempt := 0; attempt < attempts; attempt++ {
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

// failover devuelve el resultado del primer destino disponible.
func failover(ctx context.Context, destinations ...func(context.Context) error) error {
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

// newHandler registra health check y un endpoint de pago idempotente.
func newHandler() (http.Handler, *paymentStore) {
	store := &paymentStore{byKey: make(map[string]string), nextID: 1}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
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

// writeJSON serializa una respuesta JSON.
func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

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
