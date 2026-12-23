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

func TestResilientClientRecoversAfterTwo503Then200(t *testing.T) {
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

func TestResilientClientDoesNotRetryNonRetryable4xx(t *testing.T) {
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

	// Primera llamada: intento 1 -> 502, intento 2 -> 502 => alcanza FailureThreshold=2 y abre el circuito inmediatamente.
	req1, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, srv.URL+"/api", nil)
	_, err = client.Do(req1)
	if !errors.Is(err, ErrCircuitOpen) {
		t.Fatalf("expected ErrCircuitOpen once threshold reached, got %v", err)
	}
	if hits.Load() != 2 {
		t.Fatalf("hits = %d, want 2 before breaker opened", hits.Load())
	}

	// Mientras no avance el reloj inyectado, el circuito rechaza en memoria sin tocar el servidor.
	currentNow = currentNow.Add(10 * time.Second)
	req2, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, srv.URL+"/api", nil)
	_, err = client.Do(req2)
	if !errors.Is(err, ErrCircuitOpen) {
		t.Fatalf("expected fast-fail ErrCircuitOpen while open, got %v", err)
	}
	if hits.Load() != 2 {
		t.Fatalf("server should not be hit while circuit is open; hits = %d", hits.Load())
	}

	// Avanzamos el reloj mas alla de OpenDuration (30s) y restauramos salud del backend -> sonda half-open cierra el circuito.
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

func TestResilientClientRespectsContextCancellationDuringBackoff(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		hits.Add(1)
		// Cancelamos el contexto justo al responder 429; el cliente debe abortar el backoff de 1 hora al instante.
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

func TestResilientClientPropagatesW3CTraceparentAndCustomIdempotencyKey(t *testing.T) {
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

	ctx := WithTraceparent(context.Background(), incomingHeader)
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, srv.URL+"/pay", nil)
	req.Header.Set("Idempotency-Key", "order-2026-xyz")

	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()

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

func TestNewResilientClientRejectsInvalidConfig(t *testing.T) {
	if _, err := NewResilientClient(ClientConfig{MaxAttempts: 0, FailureThreshold: 2}); !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("expected ErrInvalidConfig, got %v", err)
	}
}

func TestRunDemoEndToEndAndNetworkFailureRetry(t *testing.T) {
	var out bytes.Buffer
	if err := runDemo(context.Background(), &out); err != nil {
		t.Fatalf("runDemo failed: %v", err)
	}
	if !bytes.Contains(out.Bytes(), []byte("status=201 attempts=2 retries=1")) {
		t.Fatalf("unexpected demo output: %s", out.String())
	}

	// Verifica fallo de transporte (servidor cerrado) + backoff corto > 0.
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
