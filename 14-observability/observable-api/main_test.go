package main

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestHealthVersionFeatureAndMetrics verifica endpoints y respuesta observable.
func TestHealthVersionFeatureAndMetrics(t *testing.T) {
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

// TestDisabledFeatureAndGeneratedTrace verifica flag apagada e trace nuevo.
func TestDisabledFeatureAndGeneratedTrace(t *testing.T) {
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
