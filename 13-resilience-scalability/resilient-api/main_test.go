package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// TestPaymentIdempotency comprueba que una clave repetida no crea otro pago.
func TestPaymentIdempotency(t *testing.T) {
	handler, store := newHandler()
	first := httptest.NewRequest(http.MethodPost, "/payments", nil)
	first.Header.Set("Idempotency-Key", "order-1")
	firstResponse := httptest.NewRecorder()
	handler.ServeHTTP(firstResponse, first)
	second := httptest.NewRequest(http.MethodPost, "/payments", nil)
	second.Header.Set("Idempotency-Key", "order-1")
	secondResponse := httptest.NewRecorder()
	handler.ServeHTTP(secondResponse, second)
	if firstResponse.Code != http.StatusCreated || secondResponse.Code != http.StatusOK {
		t.Fatalf("statuses = %d, %d", firstResponse.Code, secondResponse.Code)
	}
	if firstResponse.Body.String() != secondResponse.Body.String() || store.nextID != 2 {
		t.Fatalf("responses differ or duplicate was created: %q, %q, nextID=%d", firstResponse.Body, secondResponse.Body, store.nextID)
	}
}

// TestRetryStopsAfterSuccess comprueba que el reintento termina al recuperarse.
func TestRetryStopsAfterSuccess(t *testing.T) {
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

// TestCircuitBreakerRejectsCallsDuringOpenPeriod comprueba la apertura temporal.
func TestCircuitBreakerRejectsCallsDuringOpenPeriod(t *testing.T) {
	now := time.Now()
	breaker := &circuitBreaker{threshold: 2, openDuration: time.Minute}
	failure := func() error { return errors.New("dependency down") }
	_ = breaker.call(now, failure)
	_ = breaker.call(now, failure)
	if err := breaker.call(now.Add(time.Second), func() error { return nil }); !errors.Is(err, errCircuitOpen) {
		t.Fatalf("call while open error = %v", err)
	}
	if err := breaker.call(now.Add(2*time.Minute), func() error { return nil }); err != nil {
		t.Fatalf("call after reset error = %v", err)
	}
}

// TestFailoverUsesNextAvailableDestination comprueba el siguiente destino.
func TestFailoverUsesNextAvailableDestination(t *testing.T) {
	called := 0
	err := failover(context.Background(),
		func(context.Context) error { called++; return errors.New("first unavailable") },
		func(context.Context) error { called++; return nil },
	)
	if err != nil || called != 2 {
		t.Fatalf("error/calls = %v/%d", err, called)
	}
}
