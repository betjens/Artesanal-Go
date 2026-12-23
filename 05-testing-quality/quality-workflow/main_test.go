// ES: Suite de calidad que combina pruebas orientadas por tabla, fuzzing de propiedades y microbenchmark.
// EN: Quality suite combining table-driven unit tests, property-based fuzzing, and a microbenchmark.
package main

import (
	"strings"
	"testing"
)

// ES: TestNormalizeLabel usa casos en tabla para validar entradas comunes, vacías y ya normalizadas.
// EN: TestNormalizeLabel uses table-driven cases to validate typical, blank, and already-normalized inputs.
func TestNormalizeLabel(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "trim and lowercase", input: "  Go TEST  ", want: "go test"},
		{name: "empty", input: "   ", want: ""},
		{name: "already normalized", input: "go", want: "go"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := normalizeLabel(test.input); got != test.want {
				t.Errorf("normalizeLabel(%q) = %q, want %q", test.input, got, test.want)
			}
		})
	}
}

// ES: FuzzNormalizeLabel comprueba que la salida esté normalizada y sea idempotente para cualquier cadena arbitraria.
// EN: FuzzNormalizeLabel checks that the output is normalized and idempotent across arbitrary fuzzed strings.
func FuzzNormalizeLabel(f *testing.F) {
	// ES: Registra semillas iniciales representativas en el corpus de fuzzing.
	// EN: Seed the fuzzing corpus with representative baseline strings.
	for _, seed := range []string{"Go", "  backend ", ""} {
		f.Add(seed)
	}

	// ES: Verifica equivalencia frente a la especificación e idempotencia al reaplicar normalizeLabel.
	// EN: Assert equivalence against the reference transformation and idempotence upon re-application.
	f.Fuzz(func(t *testing.T, input string) {
		got := normalizeLabel(input)
		if got != strings.ToLower(strings.TrimSpace(input)) {
			t.Fatalf("normalizeLabel(%q) = %q, want trimmed lowercase input", input, got)
		}
		if normalizeLabel(got) != got {
			t.Fatalf("normalizeLabel(%q) is not idempotent", got)
		}
	})
}

// ES: BenchmarkNormalizeLabel mide el coste de normalización usando b.Loop con una entrada representativa.
// EN: BenchmarkNormalizeLabel measures normalization cost via b.Loop on a representative input.
func BenchmarkNormalizeLabel(b *testing.B) {
	for b.Loop() {
		_ = normalizeLabel("  Artesanal Go  ")
	}
}
