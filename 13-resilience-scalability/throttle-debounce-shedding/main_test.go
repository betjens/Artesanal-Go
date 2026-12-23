// ES: Pruebas deterministas de Throttle, DebounceFirst, LoadSheddingMiddleware y separacion entre /livez y /readyz.
// EN: Deterministic tests for Throttle, DebounceFirst, LoadSheddingMiddleware, and /livez versus /readyz separation.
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

// ES: TestThrottleAndDebounceFirstDeterministic verifica ambos patrones de control de frecuencia con reloj inyectado.
// EN: TestThrottleAndDebounceFirstDeterministic verifies both rate-control patterns using an injected clock.
func TestThrottleAndDebounceFirstDeterministic(t *testing.T) {
	// ES: Consumir el presupuesto de 2 llamadas por segundo, comprobar ErrThrottled y verificar la recarga al avanzar 1s.
	// EN: Exhaust the 2-calls-per-second budget, assert ErrThrottled, and verify token refill after advancing 1s.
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

	// ES: Enviar una rafaga continua que empuja el umbral de silencio y luego una llamada tras >= 500ms de pausa.
	// EN: Send a continuous burst that extends the quiet threshold followed by a call after a >= 500ms pause.
	deb := NewDebounceFirst(500 * time.Millisecond)
	executions := 0
	fn := func() (string, error) {
		executions++
		return "cached", nil
	}
	_, _ = deb.Call(t0, fn)
	_, _ = deb.Call(t0.Add(200*time.Millisecond), fn)
	_, _ = deb.Call(t0.Add(600*time.Millisecond), fn)
	_, _ = deb.Call(t0.Add(1200*time.Millisecond), fn)
	if executions != 2 {
		t.Fatalf("DebounceFirst executions = %d, want 2", executions)
	}
}

// ES: TestLoadSheddingAndLivenessVsReadinessProbes verifica el rechazo 503 bajo saturacion y la independencia de /livez y /readyz.
// EN: TestLoadSheddingAndLivenessVsReadinessProbes verifies 503 load shedding under saturation and /livez versus /readyz independence.
func TestLoadSheddingAndLivenessVsReadinessProbes(t *testing.T) {
	// ES: Inicializar el manejador con la dependencia marcada como caida y concurrencia maxima de 1 peticion.
	// EN: Initialize the handler with the backing dependency marked unhealthy and max concurrency set to 1.
	var depHealthy atomic.Bool
	depHealthy.Store(false)

	entered := make(chan struct{})
	release := make(chan struct{})
	core := HealthProbesHandler(&depHealthy, func(w http.ResponseWriter, _ *http.Request) {
		close(entered)
		<-release
		w.WriteHeader(http.StatusOK)
	})
	handler := LoadSheddingMiddleware(1, core)

	// ES: Con la dependencia caida, /readyz debe fallar con 503 mientras /livez sigue respondiendo 200 OK.
	// EN: With the dependency down, /readyz must fail with 503 while /livez continues returning 200 OK.
	readyRec := httptest.NewRecorder()
	core.ServeHTTP(readyRec, httptest.NewRequest(http.MethodGet, "/readyz", nil))
	liveRec := httptest.NewRecorder()
	core.ServeHTTP(liveRec, httptest.NewRequest(http.MethodGet, "/livez", nil))
	if readyRec.Code != http.StatusServiceUnavailable || liveRec.Code != http.StatusOK {
		t.Fatalf("readyz=%d livez=%d, want 503 and 200", readyRec.Code, liveRec.Code)
	}

	// ES: Ocupar el unico turno en vuelo y comprobar que una segunda peticion simultanea recibe 503 inmediato.
	// EN: Occupy the single in-flight slot and verify that a concurrent second request immediately receives 503.
	var wg sync.WaitGroup
	wg.Go(func() {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/work", nil))
		if rec.Code != http.StatusOK {
			t.Errorf("first request code = %d, want 200", rec.Code)
		}
	})

	<-entered
	shedRec := httptest.NewRecorder()
	handler.ServeHTTP(shedRec, httptest.NewRequest(http.MethodGet, "/work", nil))
	if shedRec.Code != http.StatusServiceUnavailable {
		t.Fatalf("overloaded request status = %d, want 503 ServiceUnavailable", shedRec.Code)
	}

	close(release)
	wg.Wait()
}
