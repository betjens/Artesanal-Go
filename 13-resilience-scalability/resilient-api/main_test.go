// ES: Pruebas unitarias de idempotencia HTTP, reintentos con backoff, circuit breaker y failover.
// EN: Unit tests for HTTP idempotency, backoff retries, circuit breaker, and failover.
package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// ES: TestPaymentIdempotency comprueba que una clave repetida reproduce la respuesta previa sin crear otro pago.
// EN: TestPaymentIdempotency verifies that a repeated key replays the prior response without creating another payment.
func TestPaymentIdempotency(t *testing.T) {
	// ES: Enviar dos solicitudes POST /payments consecutivas con la misma cabecera Idempotency-Key.
	// EN: Send two consecutive POST /payments requests carrying the same Idempotency-Key header.
	handler, store := newHandler()
	first := httptest.NewRequest(http.MethodPost, "/payments", nil)
	first.Header.Set("Idempotency-Key", "order-1")
	firstResponse := httptest.NewRecorder()
	handler.ServeHTTP(firstResponse, first)
	second := httptest.NewRequest(http.MethodPost, "/payments", nil)
	second.Header.Set("Idempotency-Key", "order-1")
	secondResponse := httptest.NewRecorder()
	handler.ServeHTTP(secondResponse, second)

	// ES: Confirmar codigos 201 y 200 con cuerpos identicos y sin incrementar el contador de pagos.
	// EN: Confirm 201 and 200 status codes with identical bodies and no duplicate payment allocation.
	if firstResponse.Code != http.StatusCreated || secondResponse.Code != http.StatusOK {
		t.Fatalf("statuses = %d, %d", firstResponse.Code, secondResponse.Code)
	}
	if firstResponse.Body.String() != secondResponse.Body.String() || store.nextID != 2 {
		t.Fatalf("responses differ or duplicate was created: %q, %q, nextID=%d", firstResponse.Body, secondResponse.Body, store.nextID)
	}
}

// ES: TestRetryStopsAfterSuccess comprueba que el bucle de reintento termina en cuanto la operacion se recupera.
// EN: TestRetryStopsAfterSuccess verifies that the retry loop stops as soon as the operation recovers.
func TestRetryStopsAfterSuccess(t *testing.T) {
	// ES: Simular dos fallos transitorios seguidos de exito en el tercer intento.
	// EN: Simulate two transient failures followed by success on the third attempt.
	attempts := 0
	err := retry(context.Background(), 4, 0, func() error {
		attempts++
		if attempts < 3 {
			return errors.New("temporary failure")
		}
		return nil
	})
	if err != nil || attempts != 3 {
		t.Fatalf("error/attempts = %v/%d", err, attempts)
	}
}

// ES: TestCircuitBreakerRejectsCallsDuringOpenPeriod comprueba la apertura temporal y el cierre tras el enfriamiento.
// EN: TestCircuitBreakerRejectsCallsDuringOpenPeriod verifies temporary circuit opening and recovery after cooldown.
func TestCircuitBreakerRejectsCallsDuringOpenPeriod(t *testing.T) {
	// ES: Alcanzar el umbral de fallos consecutivos para abrir el disyuntor.
	// EN: Reach the consecutive failure threshold to trip the circuit breaker open.
	now := time.Now()
	breaker := &circuitBreaker{threshold: 2, openDuration: time.Minute}
	failure := func() error { return errors.New("dependency down") }
	_ = breaker.call(now, failure)
	_ = breaker.call(now, failure)

	// ES: Verificar rechazo inmediato mientras esta abierto y ejecucion exitosa una vez vencida la ventana.
	// EN: Verify fail-fast rejection while open and normal execution once the open window elapses.
	if err := breaker.call(now.Add(time.Second), func() error { return nil }); !errors.Is(err, errCircuitOpen) {
		t.Fatalf("call while open error = %v", err)
	}
	if err := breaker.call(now.Add(2*time.Minute), func() error { return nil }); err != nil {
		t.Fatalf("call after reset error = %v", err)
	}
}

// ES: TestFailoverUsesNextAvailableDestination comprueba que failover avanza al siguiente destino disponible tras un fallo.
// EN: TestFailoverUsesNextAvailableDestination verifies that failover falls back to the next available destination after a failure.
func TestFailoverUsesNextAvailableDestination(t *testing.T) {
	// ES: Configurar un destino primario caido y un secundario sano para validar la conmutacion.
	// EN: Configure a failing primary destination and a healthy secondary destination to validate fallback.
	called := 0
	err := failover(context.Background(),
		func(context.Context) error { called++; return errors.New("first unavailable") },
		func(context.Context) error { called++; return nil },
	)
	if err != nil || called != 2 {
		t.Fatalf("error/calls = %v/%d", err, called)
	}
}
