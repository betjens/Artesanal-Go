// ES: Pruebas unitarias de construcciones de flujo de control, shadowing y mutacion en bucles range.
// EN: Unit tests for control-flow constructs, variable shadowing, and range loop mutation.
package main

import "testing"

// ES: TestSumTo comprueba el acumulado normal y el caso limite de cero.
// EN: TestSumTo verifies normal accumulation and the zero boundary case.
func TestSumTo(t *testing.T) {
	if got := sumTo(5); got != 15 {
		t.Fatalf("sumTo(5) = %d, want 15", got)
	}
	if got := sumTo(0); got != 0 {
		t.Fatalf("sumTo(0) = %d, want 0", got)
	}
}

// ES: TestClassify verifica los limites de cada categoria mediante pruebas dirigidas por tabla.
// EN: TestClassify verifies the boundaries of each category using table-driven tests.
func TestClassify(t *testing.T) {
	tests := []struct {
		score int
		want  string
	}{
		{score: -1, want: "invalid"},
		{score: 59, want: "fail"},
		{score: 60, want: "pass"},
		{score: 99, want: "pass"},
		{score: 100, want: "invalid"},
	}

	for _, test := range tests {
		if got := classify(test.score); got != test.want {
			t.Errorf("classify(%d) = %q, want %q", test.score, got, test.want)
		}
	}
}

// ES: TestShadowingVsAssignment demuestra como := en un bloque interno oculta la variable externa.
// EN: TestShadowingVsAssignment demonstrates how := inside an inner block hides the outer variable.
func TestShadowingVsAssignment(t *testing.T) {
	if got := resolvePortShadowed(true); got != 8080 {
		t.Fatalf("resolvePortShadowed(true) = %d, want 8080 (shadowed bug)", got)
	}
	if got := resolvePort(true); got != 9090 {
		t.Fatalf("resolvePort(true) = %d, want 9090", got)
	}
}

// ES: TestRangeValueCopyVsIndexMutation demuestra que range copia valores salvo que se indexe el slice.
// EN: TestRangeValueCopyVsIndexMutation demonstrates that range copies values unless the slice is indexed.
func TestRangeValueCopyVsIndexMutation(t *testing.T) {
	// ES: Comprobamos primero que iterar copiando el valor deja intacto el slice original.
	// EN: Verify first that iterating over value copies leaves the original slice unchanged.
	accounts := []Account{{Owner: "Ada", Balance: 100}, {Owner: "Ken", Balance: 200}}
	addBonusRangeCopy(accounts, 50)
	if accounts[0].Balance != 100 || accounts[1].Balance != 200 {
		t.Fatalf("range copy unexpectedly mutated slice: %+v", accounts)
	}

	// ES: Aplicamos la version por indice y verificamos que los saldos se actualicen.
	// EN: Apply the index-based version and verify that balances are updated.
	addBonus(accounts, 50)
	if accounts[0].Balance != 150 || accounts[1].Balance != 250 {
		t.Fatalf("indexed mutation balances = %+v, want 150 and 250", accounts)
	}
}

// ES: TestContainsInMatrixLabeledBreak verifica la salida temprana de bucles anidados.
// EN: TestContainsInMatrixLabeledBreak verifies early exit from nested loops.
func TestContainsInMatrixLabeledBreak(t *testing.T) {
	// ES: Buscamos un elemento existente y verificamos fila y columna exactas.
	// EN: Search for an existing element and verify exact row and column indices.
	matrix := [][]int{{1, 2}, {3, 4}}
	row, col, found := containsInMatrix(matrix, 3)
	if !found || row != 1 || col != 0 {
		t.Fatalf("containsInMatrix = (%d, %d, %t), want (1, 0, true)", row, col, found)
	}

	// ES: Confirmamos que un valor ausente reporte found=false.
	// EN: Confirm that a missing value reports found=false.
	if _, _, ok := containsInMatrix(matrix, 99); ok {
		t.Fatal("containsInMatrix found nonexistent value")
	}
}
