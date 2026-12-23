// ES: Paquete main verifica reintentos, reproducción de cuerpos, circuit breaker, cancelación y cabeceras W3C.
// EN: Package main verifies retries, body replay, circuit breaker behavior, cancellation, and W3C headers.
package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// ES: TestResilientClientRecoversAfterTwo503Then200 comprueba recuperación tras dos fallos 503 preservando cuerpo e idempotencia.
// EN: TestResilientClientRecoversAfterTwo503Then200 verifies recovery after two 503 failures while preserving body and idempotency.
func TestResilientClientRecoversAfterTwo503Then200(t *testing.T) {
	// ES: Levanta un servidor de prueba que falla con 503 en los dos primeros intentos y responde 200 al tercero.
	// EN: Spin up a test server that fails with 503 on the first two attempts and responds 200 on the third.
	var hits atomic.Int32
	var mu sync.Mutex
	var seenIdemKeys []string
	var seenBodies []string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		mu.Lock()
		seenIdemKeys = append(seenIdemKeys, r.Header.Get("Idempotency-Key"))
		seenBodies = append(seenBodies, string(body))
		mu.Unlock()

		n := hits.Add(1)
		if n <= 2 {
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"error":"try again"}`))
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()

	// ES: Ejecuta una petición POST con cuerpo JSON a través del cliente resiliente.
	// EN: Execute a POST request with a JSON payload through the resilient client.
	client, err := NewResilientClient(ClientConfig{
		HTTPClient:       srv.Client(),
		MaxAttempts:      4,
		BaseDelay:        0,
		FailureThreshold: 5,
		OpenDuration:     10 * time.Second,
	})
	if err != nil {
		t.Fatalf("NewResilientClient: %v", err)
	}

	req, err := http.NewRequestWithContext(context.Background(), http.MethodPost, srv.URL+"/orders", bytes.NewBufferString(`{"sku":"GO-BOOK"}`))
	if err != nil {
		t.Fatal(err)
	}

	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("Do returned unexpected error: %v", err)
	}
	defer resp.Body.Close()
	gotBody, _ := io.ReadAll(resp.Body)

	// ES: Verifica código 200, métricas exactas, misma Idempotency-Key y reproducción íntegra del cuerpo.
	// EN: Verify 200 status, exact metrics, identical Idempotency-Key, and full payload replay.
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	if string(gotBody) != `{"ok":true}` {
		t.Fatalf("body = %q, want {\"ok\":true}", string(gotBody))
	}
	if hits.Load() != 3 {
		t.Fatalf("server hits = %d, want 3", hits.Load())
	}

	snap := client.Snapshot()
	if snap.AttemptsTotal != 3 || snap.RetriesTotal != 2 || snap.SuccessTotal != 1 {
		t.Fatalf("unexpected metrics snapshot: %+v", snap)
	}

	if len(seenIdemKeys) != 3 || seenIdemKeys[0] == "" {
		t.Fatalf("expected 3 non-empty Idempotency-Key headers, got %v", seenIdemKeys)
	}
	if seenIdemKeys[0] != seenIdemKeys[1] || seenIdemKeys[1] != seenIdemKeys[2] {
		t.Fatalf("Idempotency-Key changed across retries: %v", seenIdemKeys)
	}
	for i, b := range seenBodies {
		if b != `{"sku":"GO-BOOK"}` {
			t.Fatalf("attempt %d body = %q, want full replayed payload", i+1, b)
		}
	}
}

// ES: TestResilientClientDoesNotRetryNonRetryable4xx comprueba que errores 400, 401 y 404 no provoquen reintentos.
// EN: TestResilientClientDoesNotRetryNonRetryable4xx checks that 400, 401, and 404 errors do not trigger retries.
func TestResilientClientDoesNotRetryNonRetryable4xx(t *testing.T) {
	// ES: Prueba cada código 4xx no reintentable verificando que el servidor reciba una única llamada.
	// EN: Test each non-retryable 4xx code verifying that the server receives only a single request.
	codes := []int{http.StatusBadRequest, http.StatusUnauthorized, http.StatusNotFound}
	for _, code := range codes {
		var hits atomic.Int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			hits.Add(1)
			w.WriteHeader(code)
		}))

		client, err := NewResilientClient(ClientConfig{
			HTTPClient:       srv.Client(),
			MaxAttempts:      3,
			BaseDelay:        0,
			FailureThreshold: 2,
			OpenDuration:     time.Minute,
		})
		if err != nil {
			srv.Close()
			t.Fatal(err)
		}

		req, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, srv.URL+"/resource", nil)
		resp, err := client.Do(req)
		if err != nil {
			srv.Close()
			t.Fatalf("code %d: unexpected error %v", code, err)
		}
		_ = resp.Body.Close()
		srv.Close()

		if resp.StatusCode != code {
			t.Fatalf("status = %d, want %d", resp.StatusCode, code)
		}
		if hits.Load() != 1 {
			t.Fatalf("code %d: hits = %d, want 1 (no retry)", code, hits.Load())
		}
	}
}

// ES: TestResilientClientCircuitBreakerOpensAndRecoversWithInjectableClock verifica apertura, corte rápido y sonda half-open con reloj inyectado.
// EN: TestResilientClientCircuitBreakerOpensAndRecoversWithInjectableClock verifies opening, fast-fail, and half-open probe with an injected clock.
func TestResilientClientCircuitBreakerOpensAndRecoversWithInjectableClock(t *testing.T) {
	currentNow := time.Date(2026, 6, 1, 10, 0, 0, 0, time.UTC)
	nowFn := func() time.Time { return currentNow }

	var hits atomic.Int32
	var healthy atomic.Bool

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		hits.Add(1)
		if !healthy.Load() {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	client, err := NewResilientClient(ClientConfig{
		HTTPClient:       srv.Client(),
		MaxAttempts:      3,
		BaseDelay:        0,
		FailureThreshold: 2,
		OpenDuration:     30 * time.Second,
		Now:              nowFn,
	})
	if err != nil {
		t.Fatal(err)
	}

	// ES: Primera llamada: dos respuestas 502 consecutivas alcanzan FailureThreshold=2 y abren el circuito de inmediato.
	// EN: First call: two consecutive 502 responses reach FailureThreshold=2 and immediately open the circuit.
	req1, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, srv.URL+"/api", nil)
	_, err = client.Do(req1)
	if !errors.Is(err, ErrCircuitOpen) {
		t.Fatalf("expected ErrCircuitOpen once threshold reached, got %v", err)
	}
	if hits.Load() != 2 {
		t.Fatalf("hits = %d, want 2 before breaker opened", hits.Load())
	}

	// ES: Antes de vencer OpenDuration, el circuito rechaza en memoria sin golpear al servidor remoto.
	// EN: Before OpenDuration elapses, the circuit fast-fails in memory without hitting the remote server.
	currentNow = currentNow.Add(10 * time.Second)
	req2, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, srv.URL+"/api", nil)
	_, err = client.Do(req2)
	if !errors.Is(err, ErrCircuitOpen) {
		t.Fatalf("expected fast-fail ErrCircuitOpen while open, got %v", err)
	}
	if hits.Load() != 2 {
		t.Fatalf("server should not be hit while circuit is open; hits = %d", hits.Load())
	}

	// ES: Avanza el reloj más allá de 30s y restaura el backend para que la sonda half-open cierre el circuito.
	// EN: Advance the clock past 30s and restore the backend so the half-open probe closes the circuit.
	currentNow = currentNow.Add(25 * time.Second)
	healthy.Store(true)

	req3, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, srv.URL+"/api", nil)
	resp, err := client.Do(req3)
	if err != nil {
		t.Fatalf("expected half-open probe to succeed, got %v", err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK || hits.Load() != 3 {
		t.Fatalf("status=%d hits=%d, want 200 and 3 hits", resp.StatusCode, hits.Load())
	}
}

// ES: TestResilientClientRespectsContextCancellationDuringBackoff comprueba que la espera de backoff se aborte al cancelar el contexto.
// EN: TestResilientClientRespectsContextCancellationDuringBackoff verifies that backoff waiting aborts immediately on context cancellation.
func TestResilientClientRespectsContextCancellationDuringBackoff(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		hits.Add(1)
		// ES: Cancela el contexto al responder 429 para que el cliente aborte el backoff de 1 hora al instante.
		// EN: Cancel the context when returning 429 so the client aborts the 1-hour backoff immediately.
		cancel()
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer srv.Close()

	client, err := NewResilientClient(ClientConfig{
		HTTPClient:       srv.Client(),
		MaxAttempts:      3,
		BaseDelay:        time.Hour,
		FailureThreshold: 5,
		OpenDuration:     time.Minute,
	})
	if err != nil {
		t.Fatal(err)
	}

	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL+"/limited", nil)
	_, err = client.Do(req)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
	if hits.Load() != 1 {
		t.Fatalf("hits = %d, want 1", hits.Load())
	}
}

// ES: TestResilientClientPropagatesW3CTraceparentAndCustomIdempotencyKey verifica preservación de traceID e Idempotency-Key personalizada.
// EN: TestResilientClientPropagatesW3CTraceparentAndCustomIdempotencyKey verifies traceID preservation and custom Idempotency-Key forwarding.
func TestResilientClientPropagatesW3CTraceparentAndCustomIdempotencyKey(t *testing.T) {
	// ES: Configura un servidor que captura las cabeceras de correlación recibidas.
	// EN: Configure a server that captures the incoming correlation headers.
	const incomingTraceID = "4bf92f3577b34da6a3ce929d0e0e4736"
	const incomingSpanID = "00f067aa0ba902b7"
	incomingHeader := FormatTraceparent(incomingTraceID, incomingSpanID)

	var gotTraceparent, gotIdempotency string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotTraceparent = r.Header.Get("traceparent")
		gotIdempotency = r.Header.Get("Idempotency-Key")
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	client, err := NewResilientClient(ClientConfig{
		HTTPClient:       srv.Client(),
		MaxAttempts:      2,
		BaseDelay:        0,
		FailureThreshold: 3,
		OpenDuration:     time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}

	// ES: Inyecta traceparent en el contexto y fija una Idempotency-Key explícita en la petición.
	// EN: Inject traceparent into the context and set an explicit Idempotency-Key on the request.
	ctx := WithTraceparent(context.Background(), incomingHeader)
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, srv.URL+"/pay", nil)
	req.Header.Set("Idempotency-Key", "order-2026-xyz")

	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()

	// ES: Comprueba que Idempotency-Key y traceID se conserven generando un nuevo spanID hijo.
	// EN: Verify that Idempotency-Key and traceID are preserved while generating a new child spanID.
	if gotIdempotency != "order-2026-xyz" {
		t.Fatalf("Idempotency-Key = %q, want order-2026-xyz", gotIdempotency)
	}
	traceID, childSpanID, ok := ParseTraceparent(gotTraceparent)
	if !ok {
		t.Fatalf("invalid outbound traceparent %q", gotTraceparent)
	}
	if traceID != incomingTraceID {
		t.Fatalf("outbound traceID = %q, want preserved %q", traceID, incomingTraceID)
	}
	if childSpanID == incomingSpanID {
		t.Fatalf("expected new child spanID, got parent spanID %q", childSpanID)
	}
}

// ES: TestNewResilientClientRejectsInvalidConfig verifica que configuraciones fuera de rango devuelvan ErrInvalidConfig.
// EN: TestNewResilientClientRejectsInvalidConfig verifies that out-of-range configurations return ErrInvalidConfig.
func TestNewResilientClientRejectsInvalidConfig(t *testing.T) {
	if _, err := NewResilientClient(ClientConfig{MaxAttempts: 0, FailureThreshold: 2}); !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("expected ErrInvalidConfig, got %v", err)
	}
}

// ES: TestRunDemoEndToEndAndNetworkFailureRetry ejecuta la demostración completa y verifica reintentos ante error de red.
// EN: TestRunDemoEndToEndAndNetworkFailureRetry runs the end-to-end demo and verifies retries on transport network failure.
func TestRunDemoEndToEndAndNetworkFailureRetry(t *testing.T) {
	var out bytes.Buffer
	if err := runDemo(context.Background(), &out); err != nil {
		t.Fatalf("runDemo failed: %v", err)
	}
	if !bytes.Contains(out.Bytes(), []byte("status=201 attempts=2 retries=1")) {
		t.Fatalf("unexpected demo output: %s", out.String())
	}

	// ES: Verifica fallo de transporte contra un servidor cerrado con backoff positivo corto.
	// EN: Verify transport failure against a closed server using a short positive backoff.
	closedSrv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	closedURL := closedSrv.URL
	closedSrv.Close()

	client, err := NewResilientClient(ClientConfig{
		MaxAttempts:      2,
		BaseDelay:        time.Millisecond,
		FailureThreshold: 5,
		OpenDuration:     time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}
	req, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, closedURL, nil)
	if _, err := client.Do(req); err == nil {
		t.Fatalf("expected network error against closed server")
	}
	if client.Snapshot().TransientFailTotal != 2 {
		t.Fatalf("TransientFailTotal = %d, want 2", client.Snapshot().TransientFailTotal)
	}
}
