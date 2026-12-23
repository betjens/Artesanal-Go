package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestW3CTraceparentPropagationParentChildSpansAndExpvarMetrics verifica spans jerarquicos y metricas expvar.
func TestW3CTraceparentPropagationParentChildSpansAndExpvarMetrics(t *testing.T) {
	collector := &FakeTraceCollector{}
	stats := NewExpvarStats()
	handler := NewInstrumentedHandler(collector, stats)

	incomingTraceID := "4bf92f3577b34da6a3ce929d0e0e4736"
	incomingParentSpan := "00f067aa0ba902b7"

	req := httptest.NewRequest(http.MethodGet, "/checkout", nil)
	req.Header.Set("traceparent", FormatTraceparent(incomingTraceID, incomingParentSpan))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /checkout status = %d", rec.Code)
	}

	// 1. Deben haberse registrado 2 spans (el hijo `db.load_cart` y el padre `GET /checkout`) bajo el MISMO TraceID!
	spans := collector.Spans()
	if len(spans) != 2 {
		t.Fatalf("len(spans) = %d, want 2 (%+v)", len(spans), spans)
	}
	dbSpan, httpSpan := spans[0], spans[1]
	if httpSpan.TraceID != incomingTraceID || httpSpan.ParentSpanID != incomingParentSpan {
		t.Fatalf("httpSpan = %+v, want TraceID=%s ParentSpanID=%s", httpSpan, incomingTraceID, incomingParentSpan)
	}
	if dbSpan.TraceID != incomingTraceID || dbSpan.ParentSpanID != httpSpan.SpanID {
		t.Fatalf("dbSpan parent mismatch: db.Parent=%s, want http.SpanID=%s", dbSpan.ParentSpanID, httpSpan.SpanID)
	}

	// 2. Peticion 404 para comprobar distribucion de codigos HTTP en expvar.Map.
	notFoundRec := httptest.NewRecorder()
	handler.ServeHTTP(notFoundRec, httptest.NewRequest(http.MethodGet, "/unknown", nil))
	if notFoundRec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", notFoundRec.Code)
	}

	varsRec := httptest.NewRecorder()
	handler.ServeHTTP(varsRec, httptest.NewRequest(http.MethodGet, "/debug/vars-custom", nil))
	var metrics struct {
		TotalRequests     int            `json:"total_requests"`
		ResponsesByStatus map[string]int `json:"responses_by_status"`
		Goroutines        int            `json:"goroutines"`
	}
	if err := json.Unmarshal(varsRec.Body.Bytes(), &metrics); err != nil {
		t.Fatalf("decode expvar JSON: %v (%s)", err, varsRec.Body.String())
	}
	if metrics.TotalRequests != 2 || metrics.ResponsesByStatus["200"] != 1 || metrics.ResponsesByStatus["404"] != 1 || metrics.Goroutines < 1 {
		t.Fatalf("unexpected expvar metrics: %+v", metrics)
	}
}

// TestParseTraceparentRejectsMalformedAndAllZeroIDs comprueba validacion W3C estricta.
func TestParseTraceparentRejectsMalformedAndAllZeroIDs(t *testing.T) {
	for _, invalid := range []string{
		"",
		"01-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01",
		"00-00000000000000000000000000000000-00f067aa0ba902b7-01",
		"00-4bf92f3577b34da6a3ce929d0e0e4736-0000000000000000-01",
		"00-zzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzz-00f067aa0ba902b7-01",
	} {
		if _, _, ok := ParseTraceparent(invalid); ok {
			t.Fatalf("ParseTraceparent accepted invalid header %q", invalid)
		}
	}
}
