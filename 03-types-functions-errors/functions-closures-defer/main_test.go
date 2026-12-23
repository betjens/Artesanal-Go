// ES: Pruebas unitarias de Functional Options, orden de evaluacion en defer, alcance por iteracion y recover.
// EN: Unit tests for Functional Options, defer evaluation timing, per-iteration scope, and recover.
package main

import (
	"testing"
	"time"
)

// ES: TestFunctionalOptionsDefaultsAndValidation verifica opciones variadicas y errores de configuracion.
// EN: TestFunctionalOptionsDefaultsAndValidation verifies variadic options and configuration errors.
func TestFunctionalOptionsDefaultsAndValidation(t *testing.T) {
	// ES: Sin opciones adicionales deben aplicarse los valores predeterminados seguros.
	// EN: With no extra options, safe default values must be applied.
	defaults, err := NewClientConfig()
	if err != nil || defaults.Timeout != 5*time.Second || defaults.MaxRetries != 2 {
		t.Fatalf("defaults = (%+v, %v)", defaults, err)
	}

	// ES: Con opciones validas los campos se sobrescriben respetando cero reintentos.
	// EN: With valid options, fields are overridden while allowing zero retries.
	custom, err := NewClientConfig(WithTimeout(500*time.Millisecond), WithMaxRetries(0))
	if err != nil || custom.Timeout != 500*time.Millisecond || custom.MaxRetries != 0 {
		t.Fatalf("custom = (%+v, %v)", custom, err)
	}

	// ES: Valores fuera de rango deben rechazarse con error explicito.
	// EN: Out-of-range values must be rejected with an explicit error.
	if _, err := NewClientConfig(WithTimeout(0)); err == nil {
		t.Fatal("expected error for zero timeout")
	}
	if _, err := NewClientConfig(WithMaxRetries(-1)); err == nil {
		t.Fatal("expected error for negative retries")
	}
}

// ES: TestDeferArgumentEvaluationVsClosure demuestra la diferencia entre argumento evaluado al registrar y closure.
// EN: TestDeferArgumentEvaluationVsClosure demonstrates immediate argument evaluation versus closure capture in defer.
func TestDeferArgumentEvaluationVsClosure(t *testing.T) {
	// ES: Pasar la variable como parametro a defer congela su valor inicial "started".
	// EN: Passing the variable as a defer parameter freezes its initial value "started".
	var badLog []string
	traceStatusBad(&badLog)
	if len(badLog) != 1 || badLog[0] != "started" {
		t.Fatalf("traceStatusBad recorded %v, expected immediate evaluation [\"started\"]", badLog)
	}

	// ES: Capturar la variable mediante un closure lee su estado final "completed".
	// EN: Capturing the variable via a closure reads its final state "completed".
	var goodLog []string
	traceStatus(&goodLog)
	if len(goodLog) != 1 || goodLog[0] != "completed" {
		t.Fatalf("traceStatus recorded %v, want final value [\"completed\"]", goodLog)
	}
}

// ES: TestScopedDeferReleasesPerIterationAndRecoverConfinesPanic comprueba liberacion por paso y recover.
// EN: TestScopedDeferReleasesPerIterationAndRecoverConfinesPanic verifies per-step release and panic recovery.
func TestScopedDeferReleasesPerIterationAndRecoverConfinesPanic(t *testing.T) {
	// ES: Verificamos que cada recurso se libere en el mismo orden FIFO de cada iteracion.
	// EN: Verify that each resource is released in FIFO order on every iteration.
	var released []string
	count := processBatchWithScopedDefer([]string{"a", "b", "c"}, func(item string) {
		released = append(released, item)
	})
	if count != 3 || len(released) != 3 || released[0] != "a" || released[2] != "c" {
		t.Fatalf("released = %v (count=%d), want [a b c] in FIFO order per iteration", released, count)
	}

	// ES: Confirmamos que un panic dentro de task se convierta en un error controlado.
	// EN: Confirm that a panic inside task is converted into a controlled error.
	err := runSafely(func() error {
		panic("plugin crash")
	})
	if err == nil || err.Error() != "recovered panic: plugin crash" {
		t.Fatalf("runSafely error = %v, want recovered panic error", err)
	}
}
