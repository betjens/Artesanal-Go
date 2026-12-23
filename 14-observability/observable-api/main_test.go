// ES: Pruebas unitarias de los endpoints de salud, version, feature flags, metricas y trazabilidad en observable-api.
// EN: Unit tests for health, version, feature flags, metrics, and trace ID propagation endpoints in observable-api.
package main

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// ES: TestHealthVersionFeatureAndMetrics verifica la propagacion de X-Trace-ID valido y la exposicion de version y metricas.
// EN: TestHealthVersionFeatureAndMetrics verifies valid X-Trace-ID propagation along with version and metrics endpoints.
func TestHealthVersionFeatureAndMetrics(t *testing.T) {
	// ES: Invocar /feature con bandera habilitada y comprobar que conserva el X-Trace-ID recibido.
	// EN: Call /feature with the flag enabled and verify that it preserves the incoming X-Trace-ID.
	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))
	handler := newHandler(config{version: "test", greetingEnabled: true}, logger)
	request := httptest.NewRequest(http.MethodGet, "/feature", nil)
	wantTrace := "0123456789abcdef0123456789abcdef"
	request.Header.Set("X-Trace-ID", wantTrace)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK || response.Header().Get("X-Trace-ID") != wantTrace {
		t.Fatalf("feature status/trace = %d/%q", response.Code, response.Header().Get("X-Trace-ID"))
	}

	// ES: Consultar /version y /metrics para validar el payload JSON y los contadores expuestos en texto plano.
	// EN: Query /version and /metrics to validate the JSON payload and plain-text Prometheus counters.
	versionResponse := httptest.NewRecorder()
	handler.ServeHTTP(versionResponse, httptest.NewRequest(http.MethodGet, "/version", nil))
	if versionResponse.Code != http.StatusOK || !strings.Contains(versionResponse.Body.String(), `"version":"test"`) {
		t.Fatalf("version response = %d %q", versionResponse.Code, versionResponse.Body.String())
	}
	metrics := httptest.NewRecorder()
	handler.ServeHTTP(metrics, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	if !strings.Contains(metrics.Body.String(), "http_requests_total") || !strings.Contains(metrics.Body.String(), "http_errors_total") {
		t.Fatalf("metrics response = %q", metrics.Body.String())
	}
}

// ES: TestDisabledFeatureAndGeneratedTrace verifica respuesta 404 con feature apagada y reemplazo de X-Trace-ID invalido.
// EN: TestDisabledFeatureAndGeneratedTrace verifies a 404 response when disabled and replacement of malformed X-Trace-ID values.
func TestDisabledFeatureAndGeneratedTrace(t *testing.T) {
	// ES: Enviar un X-Trace-ID malformado hacia una funcionalidad desactivada y comprobar que se genera un ID de 32 hex.
	// EN: Send a malformed X-Trace-ID to a disabled feature route and verify a fresh 32-hex trace ID is generated.
	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))
	handler := newHandler(config{version: "test"}, logger)
	request := httptest.NewRequest(http.MethodGet, "/feature", nil)
	request.Header.Set("X-Trace-ID", "bad-id")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	traceID := response.Header().Get("X-Trace-ID")
	if response.Code != http.StatusNotFound || len(traceID) != 32 || traceID == "bad-id" {
		t.Fatalf("disabled feature status/trace = %d/%q", response.Code, traceID)
	}
}
