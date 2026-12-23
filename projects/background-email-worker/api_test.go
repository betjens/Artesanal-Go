// ES: Pruebas HTTP de encolado asíncrono, validación, métricas y Dead-Letter Queue.
// EN: HTTP tests for asynchronous queueing, validation, metrics, and the Dead-Letter Queue.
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

// ES: TestEmailAPIQueuesAndValidates comprueba la respuesta 202, el rechazo 400 y las métricas expuestas.
// EN: TestEmailAPIQueuesAndValidates verifies the 202 response, 400 rejection, and exposed metrics.
func TestEmailAPIQueuesAndValidates(t *testing.T) {
	// ES: Encola un correo válido y verifica que el worker lo entregue asíncronamente.
	// EN: Enqueue a valid email and verify that the worker delivers it asynchronously.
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

	// ES: Envía una carga inválida y comprueba el rechazo con código 400 Bad Request.
	// EN: Submit an invalid payload and check rejection with HTTP 400 Bad Request.
	invalid := httptest.NewRequest(http.MethodPost, "/emails", strings.NewReader(`{"to":"bad","subject":"","body":""}`))
	invalidResponse := httptest.NewRecorder()
	handler.ServeHTTP(invalidResponse, invalid)
	if invalidResponse.Code != http.StatusBadRequest {
		t.Fatalf("invalid request status = %d, want %d", invalidResponse.Code, http.StatusBadRequest)
	}

	// ES: Verifica que el endpoint /metrics incluya la serie email_jobs_accepted_total.
	// EN: Verify that the /metrics endpoint includes the email_jobs_accepted_total series.
	metrics := httptest.NewRecorder()
	handler.ServeHTTP(metrics, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	if !strings.Contains(metrics.Body.String(), "email_jobs_accepted_total") {
		t.Fatalf("metrics = %q", metrics.Body.String())
	}
}

// ES: TestHealthIsIndependentOfMailSender comprueba que /healthz responda 200 OK sin depender del transporte SMTP.
// EN: TestHealthIsIndependentOfMailSender verifies that /healthz returns 200 OK independently of the mail sender.
func TestHealthIsIndependentOfMailSender(t *testing.T) {
	// ES: Inicializa el pool y realiza una petición GET /healthz directa.
	// EN: Initialize the pool and perform a direct GET /healthz request.
	pool := newWorkerPool(1, 1, recordingSender{jobs: make(chan emailJob, 1)})
	defer pool.shutdown()
	handler := newHandler(pool)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if response.Code != http.StatusOK {
		t.Fatalf("health status = %d, want %d", response.Code, http.StatusOK)
	}
}

// ES: TestDeadLettersEndpointExposesExhaustedJobs verifica GET /dead-letters tras agotarse los reintentos.
// EN: TestDeadLettersEndpointExposesExhaustedJobs verifies GET /dead-letters after retry attempts are exhausted.
func TestDeadLettersEndpointExposesExhaustedJobs(t *testing.T) {
	// ES: Configura un emisor con fallo permanente y envía un trabajo por HTTP.
	// EN: Configure a sender with a permanent error and submit a job via HTTP.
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

	// ES: Drena la cola de manera determinista con shutdown antes de inspeccionar /dead-letters.
	// EN: Drain the queue deterministically via shutdown before inspecting /dead-letters.
	pool.shutdown()

	// ES: Consulta el endpoint de DLQ y valida destinatario, número de intentos y causa de error.
	// EN: Query the DLQ endpoint and validate recipient, attempt count, and error reason.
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
