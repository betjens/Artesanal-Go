// ES: Expone una API HTTP observable con logging estructurado JSON, propagacion de X-Trace-ID, metricas de texto y feature flags.
// EN: Exposes an observable HTTP API with structured JSON logging, X-Trace-ID propagation, text metrics, and feature flags.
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

// ES: version define la version por defecto del binario cuando no se inyecta APP_VERSION ni ldflags.
// EN: version defines the default binary version when neither APP_VERSION nor ldflags override it.
var version = "dev"

// ES: config agrupa la direccion de escucha, version reportada y bandera de funcionalidad activa.
// EN: config holds the listen address, reported build version, and active feature flag state.
type config struct {
	address         string
	version         string
	greetingEnabled bool
}

// ES: statusWriter envuelve http.ResponseWriter para capturar el codigo de estado enviado al cliente.
// EN: statusWriter wraps http.ResponseWriter to capture the HTTP status code sent to the client.
type statusWriter struct {
	http.ResponseWriter
	status int
}

// ES: WriteHeader conserva el codigo de estado HTTP para registrarlo en logs y contadores de metricas.
// EN: WriteHeader records the HTTP status code for structured logs and metric counters.
func (writer *statusWriter) WriteHeader(status int) {
	writer.status = status
	writer.ResponseWriter.WriteHeader(status)
}

// ES: Write fija el estado implicito 200 OK si aun no se escribio cabecera antes de enviar el cuerpo.
// EN: Write records an implicit 200 OK status if no header was written yet before sending the body.
func (writer *statusWriter) Write(body []byte) (int, error) {
	if writer.status == 0 {
		writer.WriteHeader(http.StatusOK)
	}
	return writer.ResponseWriter.Write(body)
}

// ES: loadConfig carga las opciones desde un archivo .env opcional y las variables de entorno del proceso.
// EN: loadConfig loads settings from an optional .env file and the process environment variables.
func loadConfig() (config, error) {
	// ES: Cargar el archivo .env si existe e hidratar los valores con respaldos seguros.
	// EN: Load the .env file when present and populate configuration fields with safe fallbacks.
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

// ES: newHandler registra los endpoints de salud, version, feature flag y metricas junto al middleware de observabilidad.
// EN: newHandler registers the health, version, feature flag, and metrics endpoints wrapped in observability middleware.
func newHandler(settings config, logger *slog.Logger) http.Handler {
	// ES: Declarar contadores atomicos y registrar las rutas HTTP de diagnostico y negocio.
	// EN: Declare atomic counters and register diagnostic and feature HTTP routes.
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

	// ES: Propagar o generar X-Trace-ID, contabilizar codigos de estado y emitir un registro estructurado por solicitud.
	// EN: Propagate or generate X-Trace-ID, update status counters, and emit a structured log entry per request.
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

// ES: validTraceID acepta unicamente cadenas hexadecimales validas de entre 16 y 64 caracteres.
// EN: validTraceID accepts only valid hexadecimal strings between 16 and 64 characters long.
func validTraceID(value string) string {
	if len(value) < 16 || len(value) > 64 {
		return ""
	}
	if _, err := hex.DecodeString(value); err != nil {
		return ""
	}
	return value
}

// ES: newTraceID genera un identificador de traza aleatorio de 128 bits codificado en hexadecimal.
// EN: newTraceID generates a random 128-bit hex-encoded trace identifier.
func newTraceID() string {
	var value [16]byte
	if _, err := rand.Read(value[:]); err != nil {
		return fmt.Sprintf("%032x", time.Now().UnixNano())
	}
	return hex.EncodeToString(value[:])
}

// ES: writeJSON serializa respuestas de la API estableciendo Content-Type application/json y el estado HTTP.
// EN: writeJSON serializes API responses setting Content-Type application/json and the HTTP status code.
func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

// ES: envOr devuelve el valor de una variable de entorno configurada o el valor predeterminado indicado.
// EN: envOr returns the value of a configured environment variable or the provided fallback string.
func envOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

// ES: main carga la configuracion, inicializa el logger JSON y arranca el servidor HTTP observable.
// EN: main loads configuration, initializes the JSON logger, and starts the observable HTTP server.
func main() {
	// ES: Inicializar configuracion y logger estructurado antes de escuchar conexiones entrantes.
	// EN: Initialize configuration and structured logger before listening for incoming connections.
	settings, err := loadConfig()
	if err != nil {
		log.Fatal(err)
	}
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	server := &http.Server{Addr: settings.address, Handler: newHandler(settings, logger), ReadHeaderTimeout: 5 * time.Second}
	log.Fatal(server.ListenAndServe())
}
