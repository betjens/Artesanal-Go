package main

import "testing"

// TestSumTo comprueba el acumulado normal y el caso limite de cero.
func TestSumTo(t *testing.T) {
	if got := sumTo(5); got != 15 {
		t.Fatalf("sumTo(5) = %d, want 15", got)
	}
	if got := sumTo(0); got != 0 {
		t.Fatalf("sumTo(0) = %d, want 0", got)
	}
}

// TestClassify verifica los limites de cada categoria.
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

// TestShadowingVsAssignment demuestra como `:=` en un bloque interno oculta la variable externa.
func TestShadowingVsAssignment(t *testing.T) {
	if got := resolvePortShadowed(true); got != 8080 {
		t.Fatalf("resolvePortShadowed(true) = %d, want 8080 (shadowed bug)", got)
	}
	if got := resolvePort(true); got != 9090 {
		t.Fatalf("resolvePort(true) = %d, want 9090", got)
	}
}

// TestRangeValueCopyVsIndexMutation demuestra que range copia valores salvo que se indexe el slice.
func TestRangeValueCopyVsIndexMutation(t *testing.T) {
	accounts := []Account{{Owner: "Ada", Balance: 100}, {Owner: "Ken", Balance: 200}}
	addBonusRangeCopy(accounts, 50)
	if accounts[0].Balance != 100 || accounts[1].Balance != 200 {
		t.Fatalf("range copy unexpectedly mutated slice: %+v", accounts)
	}

	addBonus(accounts, 50)
	if accounts[0].Balance != 150 || accounts[1].Balance != 250 {
		t.Fatalf("indexed mutation balances = %+v, want 150 and 250", accounts)
	}
}

// TestContainsInMatrixLabeledBreak verifica la salida temprana de bucles anidados.
func TestContainsInMatrixLabeledBreak(t *testing.T) {
	matrix := [][]int{{1, 2}, {3, 4}}
	row, col, found := containsInMatrix(matrix, 3)
	if !found || row != 1 || col != 0 {
		t.Fatalf("containsInMatrix = (%d, %d, %t), want (1, 0, true)", row, col, found)
	}
	if _, _, ok := containsInMatrix(matrix, 99); ok {
		t.Fatal("containsInMatrix found nonexistent value")
	}
}
