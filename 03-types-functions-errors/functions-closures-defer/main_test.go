package main

import (
	"testing"
	"time"
)

// TestFunctionalOptionsDefaultsAndValidation verifica opciones variadicas y errores de configuracion.
func TestFunctionalOptionsDefaultsAndValidation(t *testing.T) {
	defaults, err := NewClientConfig()
	if err != nil || defaults.Timeout != 5*time.Second || defaults.MaxRetries != 2 {
		t.Fatalf("defaults = (%+v, %v)", defaults, err)
	}

	custom, err := NewClientConfig(WithTimeout(500*time.Millisecond), WithMaxRetries(0))
	if err != nil || custom.Timeout != 500*time.Millisecond || custom.MaxRetries != 0 {
		t.Fatalf("custom = (%+v, %v)", custom, err)
	}

	if _, err := NewClientConfig(WithTimeout(0)); err == nil {
		t.Fatal("expected error for zero timeout")
	}
	if _, err := NewClientConfig(WithMaxRetries(-1)); err == nil {
		t.Fatal("expected error for negative retries")
	}
}

// TestDeferArgumentEvaluationVsClosure demuestra la diferencia entre argumento evaluado al registrar y closure.
func TestDeferArgumentEvaluationVsClosure(t *testing.T) {
	var badLog []string
	traceStatusBad(&badLog)
	if len(badLog) != 1 || badLog[0] != "started" {
		t.Fatalf("traceStatusBad recorded %v, expected immediate evaluation [\"started\"]", badLog)
	}

	var goodLog []string
	traceStatus(&goodLog)
	if len(goodLog) != 1 || goodLog[0] != "completed" {
		t.Fatalf("traceStatus recorded %v, want final value [\"completed\"]", goodLog)
	}
}

// TestScopedDeferReleasesPerIterationAndRecoverConfinesPanic comprueba liberacion por paso y recover.
func TestScopedDeferReleasesPerIterationAndRecoverConfinesPanic(t *testing.T) {
	var released []string
	count := processBatchWithScopedDefer([]string{"a", "b", "c"}, func(item string) {
		released = append(released, item)
	})
	if count != 3 || len(released) != 3 || released[0] != "a" || released[2] != "c" {
		t.Fatalf("released = %v (count=%d), want [a b c] in FIFO order per iteration", released, count)
	}

	err := runSafely(func() error {
		panic("plugin crash")
	})
	if err == nil || err.Error() != "recovered panic: plugin crash" {
		t.Fatalf("runSafely error = %v, want recovered panic error", err)
	}
}
