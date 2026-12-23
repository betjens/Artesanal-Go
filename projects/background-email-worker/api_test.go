package main

import (
	"encoding/json"
	"errors"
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

// TestDeadLettersEndpointExposesExhaustedJobs verifica GET /dead-letters tras fallos permanentes.
func TestDeadLettersEndpointExposesExhaustedJobs(t *testing.T) {
	sender := &flakySender{
		calls:        make(map[string]int),
		permanentErr: errors.New("550 recipient does not exist"),
	}
	pool := newWorkerPool(1, 2, sender)
	handler := newHandler(pool)

	postReq := httptest.NewRequest(http.MethodPost, "/emails", strings.NewReader(`{"to":"missing@example.com","subject":"Alerta","body":"Prueba DLQ"}`))
	postRes := httptest.NewRecorder()
	handler.ServeHTTP(postRes, postReq)
	if postRes.Code != http.StatusAccepted {
		t.Fatalf("post status = %d, want %d", postRes.Code, http.StatusAccepted)
	}

	// shutdown drena la cola de manera determinista sin usar sleeps.
	pool.shutdown()

	dlqRes := httptest.NewRecorder()
	handler.ServeHTTP(dlqRes, httptest.NewRequest(http.MethodGet, "/dead-letters", nil))
	if dlqRes.Code != http.StatusOK {
		t.Fatalf("dead-letters status = %d, want %d", dlqRes.Code, http.StatusOK)
	}
	var items []deadLetter
	if err := json.Unmarshal(dlqRes.Body.Bytes(), &items); err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 {
		t.Fatalf("dead-letters count = %d, want 1", len(items))
	}
	if items[0].Job.To != "missing@example.com" || items[0].Attempts != 3 || items[0].Error != "550 recipient does not exist" {
		t.Fatalf("dead-letter item = %+v", items[0])
	}
}
