package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// TestEmailAPIQueuesAndValidates comprueba respuesta 202 y entrada inválida.
func TestEmailAPIQueuesAndValidates(t *testing.T) {
	sender := recordingSender{jobs: make(chan emailJob, 1)}
	pool := newWorkerPool(1, 2, sender)
	defer pool.shutdown()
	handler := newHandler(pool)
	request := httptest.NewRequest(http.MethodPost, "/emails", strings.NewReader(`{"to":"ana@example.com","subject":"Hola","body":"Mensaje"}`))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusAccepted || !strings.Contains(response.Body.String(), `"status":"queued"`) {
		t.Fatalf("accepted status/body = %d/%q", response.Code, response.Body.String())
	}
	select {
	case job := <-sender.jobs:
		if job.Subject != "Hola" {
			t.Fatalf("job subject = %q", job.Subject)
		}
	case <-time.After(time.Second):
		t.Fatal("queued email was not sent")
	}

	invalid := httptest.NewRequest(http.MethodPost, "/emails", strings.NewReader(`{"to":"bad","subject":"","body":""}`))
	invalidResponse := httptest.NewRecorder()
	handler.ServeHTTP(invalidResponse, invalid)
	if invalidResponse.Code != http.StatusBadRequest {
		t.Fatalf("invalid request status = %d, want %d", invalidResponse.Code, http.StatusBadRequest)
	}

	metrics := httptest.NewRecorder()
	handler.ServeHTTP(metrics, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	if !strings.Contains(metrics.Body.String(), "email_jobs_accepted_total") {
		t.Fatalf("metrics = %q", metrics.Body.String())
	}
}

// TestHealthIsIndependentOfMailSender comprueba el endpoint de salud.
func TestHealthIsIndependentOfMailSender(t *testing.T) {
	pool := newWorkerPool(1, 1, recordingSender{jobs: make(chan emailJob, 1)})
	defer pool.shutdown()
	handler := newHandler(pool)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if response.Code != http.StatusOK {
		t.Fatalf("health status = %d, want %d", response.Code, http.StatusOK)
	}
}
