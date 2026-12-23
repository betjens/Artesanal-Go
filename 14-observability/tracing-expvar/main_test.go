// ES: Pruebas unitarias de propagacion W3C traceparent, jerarquia de spans padre-hijo y contadores expvar.
// EN: Unit tests for W3C traceparent propagation, parent-child span hierarchy, and expvar counters.
package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// ES: TestW3CTraceparentPropagationParentChildSpansAndExpvarMetrics verifica la jerarquia de spans y las metricas expvar por estado.
// EN: TestW3CTraceparentPropagationParentChildSpansAndExpvarMetrics verifies span hierarchy and per-status expvar metrics.
func TestW3CTraceparentPropagationParentChildSpansAndExpvarMetrics(t *testing.T) {
	// ES: Enviar GET /checkout con cabecera traceparent entrante para disparar un span HTTP padre y un span interno hijo.
	// EN: Send GET /checkout with an incoming traceparent header to trigger a parent HTTP span and a child internal span.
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

	// ES: Comprobar que ambos spans comparten TraceID, mantienen el enlace padre-hijo e inyectan traceparent aguas abajo.
	// EN: Verify that both spans share the TraceID, preserve parent-child linkage, and inject downstream traceparent.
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
	wantDownstream := FormatTraceparent(dbSpan.TraceID, dbSpan.SpanID)
	if got := rec.Header().Get("X-Downstream-Traceparent"); got != wantDownstream {
		t.Fatalf("InjectTraceparent header = %q, want %q", got, wantDownstream)
	}

	// ES: Provocar una respuesta 404 y verificar el desglose de codigos 200 y 404 junto a las goroutines en /debug/vars-custom.
	// EN: Trigger a 404 response and verify the 200 and 404 status breakdown plus goroutines on /debug/vars-custom.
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

// ES: TestParseTraceparentRejectsMalformedAndAllZeroIDs comprueba el rechazo estricto de cabeceras W3C malformadas o en cero.
// EN: TestParseTraceparentRejectsMalformedAndAllZeroIDs verifies strict rejection of malformed or all-zero W3C headers.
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
