// ES: Pruebas de equivalencia funcional para todas las variantes medidas en los experimentos de rendimiento.
// EN: Functional equivalence tests covering every variant measured in the performance experiments.
package main

import "testing"

// ES: TestDuplicateDetection comprueba que los algoritmos cuadrático y basado en mapa coincidan en todos los casos.
// EN: TestDuplicateDetection verifies that quadratic and map-based algorithms agree across all cases.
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

// ES: TestExperimentHelpers comprueba equivalencia entre constructores de strings, sumas de matriz y constructores de Point.
// EN: TestExperimentHelpers verifies equivalence across string builders, matrix traversals, and Point constructors.
func TestExperimentHelpers(t *testing.T) {
	// ES: Verifica que las tres estrategias de construcción de cadenas produzcan el mismo texto.
	// EN: Assert all three string construction strategies yield the exact same output string.
	parts := []string{"Go", " ", "performance"}
	concatenated, joined, built := buildWithConcat(parts), buildWithJoin(parts), buildWithBuilder(parts)
	if concatenated != joined || joined != built {
		t.Fatalf("string results differ: concat %q, join %q, builder %q", concatenated, joined, built)
	}

	// ES: Comprueba que sumar por filas y por columnas arroje el mismo total numérico.
	// EN: Verify row-major and column-major matrix traversals produce identical sums.
	matrix := makeMatrix(3)
	if rows, columns := sumRows(matrix), sumColumns(matrix); rows != 36 || columns != rows {
		t.Fatalf("row sum = %d and column sum = %d, want both 36", rows, columns)
	}

	// ES: Confirma igualdad de contenido entre el Point devuelto por valor y por puntero.
	// EN: Confirm value equality between the value-returned Point and dereferenced pointer Point.
	if value, pointer := makePointValue(7), makePointPointer(7); value != *pointer {
		t.Fatalf("value point %v differs from pointer point %v", value, pointer)
	}
}
