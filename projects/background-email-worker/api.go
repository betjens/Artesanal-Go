// ES: Endpoints HTTP para encolar correos, consultar métricas Prometheus e inspeccionar la DLQ.
// EN: HTTP endpoints for queueing emails, scraping Prometheus metrics, and inspecting the DLQ.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
)

// ES: newHandler registra la API de envío de correo, salud, métricas y cola de mensajes fallidos.
// EN: newHandler registers the email submission, health, metrics, and dead-letter queue endpoints.
func newHandler(pool *workerPool) http.Handler {
	// ES: Mantiene contador atómico de trabajos aceptados y expone el endpoint de salud.
	// EN: Maintain an atomic counter of accepted jobs and expose the health endpoint.
	var acceptedCount atomic.Uint64
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	// ES: Expone contadores operativos en formato de texto compatible con Prometheus.
	// EN: Expose operational counters in Prometheus-compatible plain-text exposition format.
	mux.HandleFunc("GET /metrics", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
		_, _ = fmt.Fprintf(
			w,
			"# TYPE email_jobs_accepted_total counter\nemail_jobs_accepted_total %d\n# TYPE email_jobs_delivered_total counter\nemail_jobs_delivered_total %d\n# TYPE email_jobs_retried_total counter\nemail_jobs_retried_total %d\n# TYPE email_jobs_failed_total counter\nemail_jobs_failed_total %d\n",
			acceptedCount.Load(),
			pool.delivered.Load(),
			pool.retried.Load(),
			pool.failed.Load(),
		)
	})

	// ES: Devuelve una instantánea JSON de los trabajos agotados en la Dead-Letter Queue.
	// EN: Return a JSON snapshot of exhausted jobs stored in the Dead-Letter Queue.
	mux.HandleFunc("GET /dead-letters", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, pool.deadLetterSnapshot())
	})

	// ES: Valida la carga útil del correo y aplica backpressure 503 cuando la cola está llena o detenida.
	// EN: Validate the email payload and enforce 503 backpressure when the queue is full or stopped.
	mux.HandleFunc("POST /emails", func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			To      string `json:"to"`
			Subject string `json:"subject"`
			Body    string `json:"body"`
		}
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&input); err != nil {
			writeError(w, http.StatusBadRequest, "invalid JSON body")
			return
		}
		if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
			writeError(w, http.StatusBadRequest, "request must contain one JSON object")
			return
		}
		input.To = strings.TrimSpace(input.To)
		input.Subject = strings.TrimSpace(input.Subject)
		if !strings.Contains(input.To, "@") || input.Subject == "" || len(input.Subject) > 200 || input.Body == "" {
			writeError(w, http.StatusBadRequest, "to, subject and body are required")
			return
		}
		id, err := pool.submit(input.To, input.Subject, input.Body)
		if errors.Is(err, errQueueFull) || errors.Is(err, errPoolStopped) {
			writeError(w, http.StatusServiceUnavailable, "email queue is unavailable")
			return
		}
		acceptedCount.Add(1)
		writeJSON(w, http.StatusAccepted, map[string]string{"id": id, "status": "queued"})
	})
	return mux
}

// ES: writeJSON serializa una respuesta JSON con código de estado explícito.
// EN: writeJSON serializes a JSON response with an explicit HTTP status code.
func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

// ES: writeError serializa un error público de la API como objeto JSON.
// EN: writeError serializes a public API error as a JSON object.
func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
