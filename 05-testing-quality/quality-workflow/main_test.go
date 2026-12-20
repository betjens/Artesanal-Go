package main

import (
	"strings"
	"testing"
)

// TestNormalizeLabel usa casos en tabla para revisar entradas normales y limites.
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

// FuzzNormalizeLabel comprueba que la salida esta normalizada y es idempotente.
func FuzzNormalizeLabel(f *testing.F) {
	for _, seed := range []string{"Go", "  backend ", ""} {
		f.Add(seed)
	}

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

// BenchmarkNormalizeLabel mide la normalizacion con una entrada representativa.
func BenchmarkNormalizeLabel(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = normalizeLabel("  Artesanal Go  ")
	}
}
