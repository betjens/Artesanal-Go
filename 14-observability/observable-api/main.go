package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"sync/atomic"
	"time"

	"artesanal-go/internal/envfile"
)

var version = "dev"

type config struct {
	address         string
	version         string
	greetingEnabled bool
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

// WriteHeader conserva el estado HTTP para el log y las metricas.
func (writer *statusWriter) WriteHeader(status int) {
	writer.status = status
	writer.ResponseWriter.WriteHeader(status)
}

// Write registra el estado implicito antes de escribir el cuerpo.
func (writer *statusWriter) Write(body []byte) (int, error) {
	if writer.status == 0 {
		writer.WriteHeader(http.StatusOK)
	}
	return writer.ResponseWriter.Write(body)
}

// loadConfig carga las opciones del archivo .env y el entorno del proceso.
func loadConfig() (config, error) {
	if err := envfile.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return config{}, err
	}
	configuredVersion := os.Getenv("APP_VERSION")
	if configuredVersion == "" {
		configuredVersion = version
	}
	return config{
		address:         envOr("OBSERVABILITY_ADDR", ":8084"),
		version:         configuredVersion,
		greetingEnabled: strings.EqualFold(os.Getenv("FEATURE_GREETING"), "true"),
	}, nil
}

// newHandler registra endpoints de estado, metricas, version y feature flag.
func newHandler(settings config, logger *slog.Logger) http.Handler {
	var requestCount atomic.Uint64
	var errorCount atomic.Uint64
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /version", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"version": settings.version})
	})
	mux.HandleFunc("GET /feature", func(w http.ResponseWriter, _ *http.Request) {
		if !settings.greetingEnabled {
			http.Error(w, "feature disabled", http.StatusNotFound)
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"message": "feature enabled"})
	})
	mux.HandleFunc("GET /metrics", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
		_, _ = fmt.Fprintf(w, "# TYPE http_requests_total counter\nhttp_requests_total %d\n# TYPE http_errors_total counter\nhttp_errors_total %d\n", requestCount.Load(), errorCount.Load())
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		traceID := validTraceID(r.Header.Get("X-Trace-ID"))
		if traceID == "" {
			traceID = newTraceID()
		}
		w.Header().Set("X-Trace-ID", traceID)
		started := time.Now()
		response := &statusWriter{ResponseWriter: w}
		mux.ServeHTTP(response, r)
		status := response.status
		if status == 0 {
			status = http.StatusOK
		}
		requestCount.Add(1)
		if status >= 400 {
			errorCount.Add(1)
		}
		logger.Info("http request", "method", r.Method, "path", r.URL.Path, "status", status, "duration_ms", time.Since(started).Milliseconds(), "trace_id", traceID)
	})
}

// validTraceID acepta entre 16 y 64 caracteres hexadecimales.
func validTraceID(value string) string {
	if len(value) < 16 || len(value) > 64 {
		return ""
	}
	if _, err := hex.DecodeString(value); err != nil {
		return ""
	}
	return value
}

// newTraceID genera un identificador aleatorio de 128 bits.
func newTraceID() string {
	var value [16]byte
	if _, err := rand.Read(value[:]); err != nil {
		return fmt.Sprintf("%032x", time.Now().UnixNano())
	}
	return hex.EncodeToString(value[:])
}

// writeJSON serializa respuestas de la API con Content-Type JSON.
func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

// envOr devuelve una variable configurada o el valor local predeterminado.
func envOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func main() {
	settings, err := loadConfig()
	if err != nil {
		log.Fatal(err)
	}
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	server := &http.Server{Addr: settings.address, Handler: newHandler(settings, logger), ReadHeaderTimeout: 5 * time.Second}
	log.Fatal(server.ListenAndServe())
}
