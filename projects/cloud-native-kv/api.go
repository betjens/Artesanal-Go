// ES: API HTTP autenticada con clave Bearer, métricas y registros estructurados para el almacén KV.
// EN: Bearer-key authenticated HTTP API, metrics, and structured request logging for the KV store.
package main

import (
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"sync/atomic"
	"time"
)

// ES: statusWriter envuelve http.ResponseWriter para capturar el código de estado emitido.
// EN: statusWriter wraps http.ResponseWriter to capture the emitted HTTP status code.
type statusWriter struct {
	http.ResponseWriter
	status int
}

// ES: WriteHeader memoriza el código de estado HTTP para auditoría en logs y contadores.
// EN: WriteHeader records the HTTP status code for log auditing and metric counters.
func (writer *statusWriter) WriteHeader(status int) {
	writer.status = status
	writer.ResponseWriter.WriteHeader(status)
}

// ES: Write fija el estado implícito 200 OK cuando el manejador escribe cuerpo sin cabecera previa.
// EN: Write sets the implicit 200 OK status when a handler writes body bytes without a prior header.
func (writer *statusWriter) Write(body []byte) (int, error) {
	if writer.status == 0 {
		writer.WriteHeader(http.StatusOK)
	}
	return writer.ResponseWriter.Write(body)
}

// ES: newHandler registra endpoints públicos de salud/métricas y rutas CRUD /kv/{key} protegidas.
// EN: newHandler registers public health/metrics endpoints and protected /kv/{key} CRUD routes.
func newHandler(apiKey string, storage *store, logger *slog.Logger) http.Handler {
	// ES: Inicializa contadores atómicos y rutas públicas sin autenticación para sondas y Prometheus.
	// EN: Initialize atomic counters and unauthenticated public routes for probes and Prometheus.
	var requests atomic.Uint64
	var failures atomic.Uint64
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /metrics", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
		_, _ = fmt.Fprintf(w, "# TYPE kv_http_requests_total counter\nkv_http_requests_total %d\n# TYPE kv_http_errors_total counter\nkv_http_errors_total %d\n", requests.Load(), failures.Load())
	})

	// ES: Define las operaciones GET, PUT y DELETE validadas sobre el multiplexor protegido.
	// EN: Define validated GET, PUT, and DELETE operations on the protected multiplexer.
	protected := http.NewServeMux()
	protected.HandleFunc("GET /kv/{key}", func(w http.ResponseWriter, r *http.Request) {
		key := r.PathValue("key")
		if !validKey(key) {
			http.Error(w, "invalid key", http.StatusBadRequest)
			return
		}
		value, err := storage.get(key)
		if err != nil {
			if errors.Is(err, errKeyNotFound) {
				http.NotFound(w, r)
			} else {
				http.Error(w, "internal server error", http.StatusInternalServerError)
			}
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"key": key, "value": value})
	})
	protected.HandleFunc("PUT /kv/{key}", func(w http.ResponseWriter, r *http.Request) {
		key := r.PathValue("key")
		if !validKey(key) {
			http.Error(w, "invalid key", http.StatusBadRequest)
			return
		}
		var input struct {
			Value string `json:"value"`
		}
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&input); err != nil {
			http.Error(w, "invalid JSON body", http.StatusBadRequest)
			return
		}
		if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
			http.Error(w, "request must contain one JSON object", http.StatusBadRequest)
			return
		}
		if err := storage.put(key, input.Value); err != nil {
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"key": key, "value": input.Value})
	})
	protected.HandleFunc("DELETE /kv/{key}", func(w http.ResponseWriter, r *http.Request) {
		key := r.PathValue("key")
		if !validKey(key) {
			http.Error(w, "invalid key", http.StatusBadRequest)
			return
		}
		if err := storage.delete(key); err != nil {
			if errors.Is(err, errKeyNotFound) {
				http.NotFound(w, r)
			} else {
				http.Error(w, "internal server error", http.StatusInternalServerError)
			}
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})

	// ES: Aplica autenticación por API key a /kv/ e instrumenta latencia y errores en cada petición.
	// EN: Wrap /kv/ with API key authentication and instrument request latency and error counts.
	mux.Handle("/kv/", requireAPIKey(apiKey, protected))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		response := &statusWriter{ResponseWriter: w}
		mux.ServeHTTP(response, r)
		status := response.status
		if status == 0 {
			status = http.StatusOK
		}
		requests.Add(1)
		if status >= 400 {
			failures.Add(1)
		}
		logger.Info("kv request", "method", r.Method, "path", r.URL.Path, "status", status, "duration_ms", time.Since(started).Milliseconds())
	})
}

// ES: requireAPIKey protege las rutas de datos comparando el token Bearer en tiempo constante.
// EN: requireAPIKey guards data routes by comparing the Bearer token in constant time.
func requireAPIKey(expected string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		provided := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		if len(provided) != len(expected) || subtle.ConstantTimeCompare([]byte(provided), []byte(expected)) != 1 {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// ES: validKey restringe las claves a 1..128 caracteres alfanuméricos, guiones, puntos o guiones bajos.
// EN: validKey restricts keys to 1..128 alphanumeric, hyphen, dot, or underscore characters.
func validKey(key string) bool {
	if len(key) == 0 || len(key) > 128 {
		return false
	}
	for _, char := range key {
		if !((char >= 'a' && char <= 'z') || (char >= 'A' && char <= 'Z') || (char >= '0' && char <= '9') || char == '-' || char == '_' || char == '.') {
			return false
		}
	}
	return true
}

// ES: writeJSON serializa un valor como respuesta HTTP con Content-Type application/json.
// EN: writeJSON serializes a value as an HTTP response with Content-Type application/json.
func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
