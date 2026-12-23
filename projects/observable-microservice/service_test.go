// ES: Paquete main verifica métricas, trazas W3C, sondas de salud y load shedding del microservicio observable.
// EN: Package main verifies metrics, W3C tracing, health probes, and load shedding for the observable microservice.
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

// ES: testHarness agrupa las dependencias instrumentadas en memoria para pruebas deterministas.
// EN: testHarness groups instrumented in-memory dependencies for deterministic tests.
type testHarness struct {
	repo      *MemoryInventoryRepository
	collector *TraceCollector
	telemetry *ServiceTelemetry
	logBuf    *bytes.Buffer
	handler   http.Handler
}

// ES: newTestHarness construye una instancia aislada del microservicio con reloj fijo y límite en vuelo configurable.
// EN: newTestHarness builds an isolated microservice instance with a fixed clock and configurable in-flight limit.
func newTestHarness(maxInFlight int) *testHarness {
	// ES: Inicializa repositorio con stock semilla, recolector de spans, telemetría y búfer de logs JSON.
	// EN: Initialize repository with seed stock, span collector, telemetry, and JSON log buffer.
	repo := NewMemoryInventoryRepository(map[string]int{
		"SKU-GO-BOOK": 10,
	})
	collector := NewTraceCollector(64)
	telemetry := NewServiceTelemetry()
	var logBuf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logBuf, nil))

	// ES: Compone el decorador de trazas, el servicio con reloj fijo y el adaptador HTTP.
	// EN: Compose the tracing decorator, fixed-clock domain service, and HTTP adapter.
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

// ES: TestObservableMicroserviceReservationCRUDAndMetrics valida reservas, errores de negocio, métricas y logs JSON.
// EN: TestObservableMicroserviceReservationCRUDAndMetrics validates reservations, domain errors, metrics, and JSON logs.
func TestObservableMicroserviceReservationCRUDAndMetrics(t *testing.T) {
	h := newTestHarness(8)

	// ES: 1. Crear reserva exitosa (201 Created).
	// EN: 1. Create a successful reservation (201 Created).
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

	// ES: 2. Consultar reserva creada (200 OK).
	// EN: 2. Query the created reservation (200 OK).
	getReq := httptest.NewRequest(http.MethodGet, "/reservations/"+created.ID, nil)
	getRec := httptest.NewRecorder()
	h.handler.ServeHTTP(getRec, getReq)
	if getRec.Code != http.StatusOK {
		t.Fatalf("GET /reservations/%s status = %d, want 200", created.ID, getRec.Code)
	}

	// ES: 3. Reserva inexistente devuelve 404 Not Found y stock insuficiente devuelve 409 Conflict.
	// EN: 3. Missing reservation returns 404 Not Found and insufficient stock returns 409 Conflict.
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

	// ES: 4. Verificar endpoints /metrics en formato Prometheus y /debug/vars-custom en JSON expvar.
	// EN: 4. Verify /metrics in Prometheus format and /debug/vars-custom in expvar JSON.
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

	// ES: 5. Verificar logs estructurados JSON correlacionados con trace_id.
	// EN: 5. Verify structured JSON logs correlated with trace_id.
	if !strings.Contains(h.logBuf.String(), `"msg":"http_request"`) || !strings.Contains(h.logBuf.String(), `"trace_id"`) {
		t.Fatalf("expected structured JSON logs with trace_id, got: %s", h.logBuf.String())
	}
}

// ES: TestObservableMicroserviceParentChildSpansWithTraceparent comprueba la jerarquía padre-hijo de spans W3C.
// EN: TestObservableMicroserviceParentChildSpansWithTraceparent verifies W3C parent-child span hierarchy.
func TestObservableMicroserviceParentChildSpansWithTraceparent(t *testing.T) {
	// ES: Envía una solicitud POST con cabecera traceparent entrante válida.
	// EN: Send a POST request carrying a valid incoming traceparent header.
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

	// ES: Consulta /traces para inspeccionar los spans recolectados durante la petición.
	// EN: Query /traces to inspect the spans collected during the request.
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

	// ES: Verifica que ambos spans compartan trace_id y encadenen correctamente sus parent_span_id.
	// EN: Verify both spans share trace_id and properly chain their parent_span_id fields.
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

// ES: TestObservableMicroserviceLivez200VsReadyz503WhenRepoDegraded verifica la separación entre liveness y readiness.
// EN: TestObservableMicroserviceLivez200VsReadyz503WhenRepoDegraded verifies the separation between liveness and readiness.
func TestObservableMicroserviceLivez200VsReadyz503WhenRepoDegraded(t *testing.T) {
	h := newTestHarness(8)

	// ES: Degrada el repositorio en memoria con setHealthy(false) y comprueba /livez 200 frente a /readyz 503.
	// EN: Degrade the in-memory repository with setHealthy(false) and check /livez 200 versus /readyz 503.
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

	// ES: Restaura la salud del repositorio y verifica que /readyz vuelva a 200 OK.
	// EN: Restore repository health and verify /readyz returns to 200 OK.
	h.repo.setHealthy(true)
	readyRecovered := httptest.NewRecorder()
	h.handler.ServeHTTP(readyRecovered, httptest.NewRequest(http.MethodGet, "/readyz", nil))
	if readyRecovered.Code != http.StatusOK {
		t.Fatalf("GET /readyz after recovery = %d, want 200", readyRecovered.Code)
	}
}

// ES: TestObservableMicroserviceLoadSheddingReturns503Deterministically verifica rechazo 503 determinista bajo saturación.
// EN: TestObservableMicroserviceLoadSheddingReturns503Deterministically verifies deterministic 503 rejection under saturation.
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

	// ES: Espera por canal a que la primera solicitud ocupe el único slot maxInFlight=1.
	// EN: Wait on channel until the first request occupies the sole maxInFlight=1 slot.
	<-entered

	// ES: La segunda solicitud concurrente debe ser rechazada de inmediato por Load Shedding con 503 y Retry-After.
	// EN: The second concurrent request must be immediately rejected by load shedding with 503 and Retry-After.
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

	// ES: Libera la primera solicitud y comprueba que finalice con 201 Created y contador LoadShedTotal=1.
	// EN: Release the first request and verify it completes with 201 Created and LoadShedTotal=1.
	close(release)
	if firstCode := <-firstResult; firstCode != http.StatusCreated {
		t.Fatalf("first request status = %d, want 201", firstCode)
	}
	if h.telemetry.LoadShedTotal.Load() != 1 {
		t.Fatalf("LoadShedTotal = %d, want 1", h.telemetry.LoadShedTotal.Load())
	}
}
