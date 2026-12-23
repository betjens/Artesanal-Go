package main

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type testHarness struct {
	repo      *MemoryInventoryRepository
	collector *TraceCollector
	telemetry *ServiceTelemetry
	logBuf    *bytes.Buffer
	handler   http.Handler
}

func newTestHarness(maxInFlight int) *testHarness {
	repo := NewMemoryInventoryRepository(map[string]int{
		"SKU-GO-BOOK": 10,
	})
	collector := NewTraceCollector(64)
	telemetry := NewServiceTelemetry()
	var logBuf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logBuf, nil))

	tracedRepo := NewTracedInventoryRepository(repo, collector)
	fixedTime := func() time.Time { return time.Date(2026, 7, 15, 12, 0, 0, 0, time.UTC) }
	svc := NewReservationService(tracedRepo, fixedTime)

	handler := NewHTTPHandler(ServerConfig{
		Service:     svc,
		Collector:   collector,
		Telemetry:   telemetry,
		Logger:      logger,
		MaxInFlight: maxInFlight,
	})

	return &testHarness{
		repo:      repo,
		collector: collector,
		telemetry: telemetry,
		logBuf:    &logBuf,
		handler:   handler,
	}
}

func TestObservableMicroserviceReservationCRUDAndMetrics(t *testing.T) {
	h := newTestHarness(8)

	// 1. Crear reserva exitosa (201 Created).
	postReq := httptest.NewRequest(http.MethodPost, "/reservations",
		bytes.NewBufferString(`{"sku":"SKU-GO-BOOK","customer_id":"cust-42","quantity":3}`))
	postRec := httptest.NewRecorder()
	h.handler.ServeHTTP(postRec, postReq)

	if postRec.Code != http.StatusCreated {
		t.Fatalf("POST /reservations status = %d, want 201; body=%s", postRec.Code, postRec.Body.String())
	}

	var created reservationResponse
	if err := json.Unmarshal(postRec.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	if created.ID != "res-1" || created.SKU != "SKU-GO-BOOK" || created.Quantity != 3 {
		t.Fatalf("unexpected created reservation: %+v", created)
	}

	// 2. Consultar reserva creada (200 OK).
	getReq := httptest.NewRequest(http.MethodGet, "/reservations/"+created.ID, nil)
	getRec := httptest.NewRecorder()
	h.handler.ServeHTTP(getRec, getReq)
	if getRec.Code != http.StatusOK {
		t.Fatalf("GET /reservations/%s status = %d, want 200", created.ID, getRec.Code)
	}

	// 3. Reserva inexistente -> 404 Not Found y stock insuficiente -> 409 Conflict.
	missRec := httptest.NewRecorder()
	h.handler.ServeHTTP(missRec, httptest.NewRequest(http.MethodGet, "/reservations/res-999", nil))
	if missRec.Code != http.StatusNotFound {
		t.Fatalf("missing reservation status = %d, want 404", missRec.Code)
	}

	conflictRec := httptest.NewRecorder()
	h.handler.ServeHTTP(conflictRec, httptest.NewRequest(http.MethodPost, "/reservations",
		bytes.NewBufferString(`{"sku":"SKU-GO-BOOK","customer_id":"cust-42","quantity":99}`)))
	if conflictRec.Code != http.StatusConflict {
		t.Fatalf("insufficient stock status = %d, want 409", conflictRec.Code)
	}

	// 4. Verificar /metrics Prometheus y /debug/vars-custom expvar JSON.
	metricsRec := httptest.NewRecorder()
	h.handler.ServeHTTP(metricsRec, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	metricsBody := metricsRec.Body.String()
	if !strings.Contains(metricsBody, "microservice_reservations_created_total 1") {
		t.Fatalf("expected reservations counter in /metrics, got:\n%s", metricsBody)
	}

	varsRec := httptest.NewRecorder()
	h.handler.ServeHTTP(varsRec, httptest.NewRequest(http.MethodGet, "/debug/vars-custom", nil))
	if varsRec.Code != http.StatusOK {
		t.Fatalf("GET /debug/vars-custom status = %d", varsRec.Code)
	}
	var expPayload map[string]any
	if err := json.Unmarshal(varsRec.Body.Bytes(), &expPayload); err != nil {
		t.Fatalf("invalid JSON from /debug/vars-custom: %v", err)
	}
	if expPayload["reservations_created"] != float64(1) {
		t.Fatalf("expvar reservations_created = %v, want 1", expPayload["reservations_created"])
	}

	// 5. Verificar logs estructurados JSON con trace_id.
	if !strings.Contains(h.logBuf.String(), `"msg":"http_request"`) || !strings.Contains(h.logBuf.String(), `"trace_id"`) {
		t.Fatalf("expected structured JSON logs with trace_id, got: %s", h.logBuf.String())
	}
}

func TestObservableMicroserviceParentChildSpansWithTraceparent(t *testing.T) {
	h := newTestHarness(8)

	const incomingTraceID = "0af7651916cd43dd8448eb211c80319c"
	const remoteParentSpanID = "b7ad6b7169203331"

	req := httptest.NewRequest(http.MethodPost, "/reservations",
		bytes.NewBufferString(`{"sku":"SKU-GO-BOOK","customer_id":"cust-trace","quantity":1}`))
	req.Header.Set("traceparent", FormatTraceparent(incomingTraceID, remoteParentSpanID))
	rec := httptest.NewRecorder()
	h.handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("POST /reservations status = %d, want 201", rec.Code)
	}

	tracesRec := httptest.NewRecorder()
	h.handler.ServeHTTP(tracesRec, httptest.NewRequest(http.MethodGet, "/traces", nil))
	if tracesRec.Code != http.StatusOK {
		t.Fatalf("GET /traces status = %d, want 200", tracesRec.Code)
	}

	var payload struct {
		Spans []Span `json:"spans"`
	}
	if err := json.Unmarshal(tracesRec.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}

	var httpSpan, repoSpan *Span
	for i := range payload.Spans {
		s := &payload.Spans[i]
		if s.Operation == "HTTP POST /reservations" {
			httpSpan = s
		}
		if s.Operation == "repo.reserve" {
			repoSpan = s
		}
	}
	if httpSpan == nil || repoSpan == nil {
		t.Fatalf("expected both HTTP and repo.reserve spans, got %+v", payload.Spans)
	}
	if httpSpan.TraceID != incomingTraceID || repoSpan.TraceID != incomingTraceID {
		t.Fatalf("trace_id mismatch: http=%s repo=%s want=%s", httpSpan.TraceID, repoSpan.TraceID, incomingTraceID)
	}
	if httpSpan.ParentSpanID != remoteParentSpanID {
		t.Fatalf("httpSpan.ParentSpanID = %s, want remote parent %s", httpSpan.ParentSpanID, remoteParentSpanID)
	}
	if repoSpan.ParentSpanID != httpSpan.SpanID {
		t.Fatalf("repoSpan.ParentSpanID = %s, want httpSpan.SpanID %s", repoSpan.ParentSpanID, httpSpan.SpanID)
	}
}

func TestObservableMicroserviceLivez200VsReadyz503WhenRepoDegraded(t *testing.T) {
	h := newTestHarness(8)

	// Degradamos el repositorio en memoria con setHealthy(false).
	h.repo.setHealthy(false)

	liveRec := httptest.NewRecorder()
	h.handler.ServeHTTP(liveRec, httptest.NewRequest(http.MethodGet, "/livez", nil))
	if liveRec.Code != http.StatusOK {
		t.Fatalf("GET /livez must stay 200 OK even when DB is down; got %d", liveRec.Code)
	}

	readyRec := httptest.NewRecorder()
	h.handler.ServeHTTP(readyRec, httptest.NewRequest(http.MethodGet, "/readyz", nil))
	if readyRec.Code != http.StatusServiceUnavailable {
		t.Fatalf("GET /readyz status = %d, want 503 when repository is unhealthy", readyRec.Code)
	}

	postRec := httptest.NewRecorder()
	h.handler.ServeHTTP(postRec, httptest.NewRequest(http.MethodPost, "/reservations",
		bytes.NewBufferString(`{"sku":"SKU-GO-BOOK","customer_id":"c1","quantity":1}`)))
	if postRec.Code != http.StatusServiceUnavailable {
		t.Fatalf("POST /reservations status = %d, want 503 when repository is down", postRec.Code)
	}

	// Recuperamos la salud del repositorio.
	h.repo.setHealthy(true)
	readyRecovered := httptest.NewRecorder()
	h.handler.ServeHTTP(readyRecovered, httptest.NewRequest(http.MethodGet, "/readyz", nil))
	if readyRecovered.Code != http.StatusOK {
		t.Fatalf("GET /readyz after recovery = %d, want 200", readyRecovered.Code)
	}
}

func TestObservableMicroserviceLoadSheddingReturns503Deterministically(t *testing.T) {
	h := newTestHarness(1)

	entered := make(chan struct{})
	release := make(chan struct{})
	h.repo.reserveHook = func() {
		close(entered)
		<-release
	}

	srv := httptest.NewServer(h.handler)
	defer srv.Close()

	firstResult := make(chan int, 1)
	go func() {
		resp, err := srv.Client().Post(
			srv.URL+"/reservations",
			"application/json",
			bytes.NewBufferString(`{"sku":"SKU-GO-BOOK","customer_id":"c-1","quantity":1}`),
		)
		if err != nil {
			firstResult <- 0
			return
		}
		_, _ = io.Copy(io.Discard, resp.Body)
		_ = resp.Body.Close()
		firstResult <- resp.StatusCode
	}()

	// Esperamos por canal a que la primera solicitud ocupe el unico slot maxInFlight=1.
	<-entered

	// La segunda solicitud concurrente debe ser rechazada inmediatamente por Load Shedding (503).
	resp2, err := srv.Client().Post(
		srv.URL+"/reservations",
		"application/json",
		bytes.NewBufferString(`{"sku":"SKU-GO-BOOK","customer_id":"c-2","quantity":1}`),
	)
	if err != nil {
		close(release)
		t.Fatal(err)
	}
	_, _ = io.Copy(io.Discard, resp2.Body)
	_ = resp2.Body.Close()

	if resp2.StatusCode != http.StatusServiceUnavailable {
		close(release)
		t.Fatalf("second concurrent request status = %d, want 503 Load Shedding", resp2.StatusCode)
	}
	if resp2.Header.Get("Retry-After") != "1" {
		close(release)
		t.Fatalf("expected Retry-After: 1 header on load shed response")
	}

	// Liberamos la primera solicitud y verificamos que completa con 201 Created.
	close(release)
	if firstCode := <-firstResult; firstCode != http.StatusCreated {
		t.Fatalf("first request status = %d, want 201", firstCode)
	}
	if h.telemetry.LoadShedTotal.Load() != 1 {
		t.Fatalf("LoadShedTotal = %d, want 1", h.telemetry.LoadShedTotal.Load())
	}
}
