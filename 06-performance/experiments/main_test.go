package main

import "testing"

// TestDuplicateDetection comprueba que ambos algoritmos devuelven el mismo resultado.
func TestDuplicateDetection(t *testing.T) {
	tests := []struct {
		name   string
		values []int
		want   bool
	}{
		{name: "empty", values: []int{}, want: false},
		{name: "unique", values: []int{1, 2, 3}, want: false},
		{name: "duplicate", values: []int{1, 2, 1}, want: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := hasDuplicateQuadratic(test.values); got != test.want {
				t.Errorf("quadratic result = %t, want %t", got, test.want)
			}
			if got := hasDuplicateMap(test.values); got != test.want {
				t.Errorf("map result = %t, want %t", got, test.want)
			}
		})
	}
}

// TestExperimentHelpers comprueba que las variantes de los benchmarks dan resultados equivalentes.
func TestExperimentHelpers(t *testing.T) {
	parts := []string{"Go", " ", "performance"}
	concatenated, joined, built := buildWithConcat(parts), buildWithJoin(parts), buildWithBuilder(parts)
	if concatenated != joined || joined != built {
		t.Fatalf("string results differ: concat %q, join %q, builder %q", concatenated, joined, built)
	}

	matrix := makeMatrix(3)
	if rows, columns := sumRows(matrix), sumColumns(matrix); rows != 36 || columns != rows {
		t.Fatalf("row sum = %d and column sum = %d, want both 36", rows, columns)
	}

	if value, pointer := makePointValue(7), makePointPointer(7); value != *pointer {
		t.Fatalf("value point %v differs from pointer point %v", value, pointer)
	}
}
