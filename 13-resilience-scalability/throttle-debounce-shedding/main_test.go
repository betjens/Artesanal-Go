package main

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// TestThrottleAndDebounceFirstDeterministic verifica ambos patrones de estabilidad sin sleeps.
func TestThrottleAndDebounceFirstDeterministic(t *testing.T) {
	t0 := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
	th := NewThrottle(2, time.Second, t0)

	if _, err := th.Call(t0, func() (string, error) { return "1", nil }); err != nil {
		t.Fatal(err)
	}
	if _, err := th.Call(t0, func() (string, error) { return "2", nil }); err != nil {
		t.Fatal(err)
	}
	if _, err := th.Call(t0.Add(500*time.Millisecond), func() (string, error) { return "3", nil }); !errors.Is(err, ErrThrottled) {
		t.Fatalf("3rd call in window error = %v, want ErrThrottled", err)
	}
	if got, err := th.Call(t0.Add(time.Second), func() (string, error) { return "refilled", nil }); err != nil || got != "refilled" {
		t.Fatalf("after 1s window = (%q, %v)", got, err)
	}

	deb := NewDebounceFirst(500 * time.Millisecond)
	executions := 0
	fn := func() (string, error) {
		executions++
		return "cached", nil
	}
	_, _ = deb.Call(t0, fn)                            // Ejecuta (1)
	_, _ = deb.Call(t0.Add(200*time.Millisecond), fn)  // En rafaga: reutiliza y empuja umbral a +700ms
	_, _ = deb.Call(t0.Add(600*time.Millisecond), fn)  // Aun dentro del nuevo umbral (+700ms): reutiliza!
	_, _ = deb.Call(t0.Add(1200*time.Millisecond), fn) // Silencio >= 500ms: vuelve a ejecutar (2)
	if executions != 2 {
		t.Fatalf("DebounceFirst executions = %d, want 2", executions)
	}
}

// TestLoadSheddingAndLivenessVsReadinessProbes verifica rechazo 503 bajo saturacion y separacion livez/readyz.
func TestLoadSheddingAndLivenessVsReadinessProbes(t *testing.T) {
	var depHealthy atomic.Bool
	depHealthy.Store(false) // Dependencia caida al inicio.

	entered := make(chan struct{})
	release := make(chan struct{})
	core := HealthProbesHandler(&depHealthy, func(w http.ResponseWriter, _ *http.Request) {
		close(entered)
		<-release
		w.WriteHeader(http.StatusOK)
	})
	handler := LoadSheddingMiddleware(1, core)

	// 1. Con la dependencia caida, /readyz falla (503) pero /livez DEBE responder 200 OK!
	readyRec := httptest.NewRecorder()
	core.ServeHTTP(readyRec, httptest.NewRequest(http.MethodGet, "/readyz", nil))
	liveRec := httptest.NewRecorder()
	core.ServeHTTP(liveRec, httptest.NewRequest(http.MethodGet, "/livez", nil))
	if readyRec.Code != http.StatusServiceUnavailable || liveRec.Code != http.StatusOK {
		t.Fatalf("readyz=%d livez=%d, want 503 and 200", readyRec.Code, liveRec.Code)
	}

	// 2. Load shedding: con maxInFlight=1, ocupamos el unico slot y verificamos que la 2da peticion recibe 503 inmediato.
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/work", nil))
		if rec.Code != http.StatusOK {
			t.Errorf("first request code = %d, want 200", rec.Code)
		}
	}()

	<-entered
	shedRec := httptest.NewRecorder()
	handler.ServeHTTP(shedRec, httptest.NewRequest(http.MethodGet, "/work", nil))
	if shedRec.Code != http.StatusServiceUnavailable {
		t.Fatalf("overloaded request status = %d, want 503 ServiceUnavailable", shedRec.Code)
	}

	close(release)
	wg.Wait()
}
