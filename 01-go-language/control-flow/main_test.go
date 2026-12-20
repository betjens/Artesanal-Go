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
