// ES: Pruebas de particionado paralelo exacto para distintas cardinalidades de workers y tamaños primos.
// EN: Tests for exact parallel chunk summing across varied worker counts and prime input sizes.
package main

import "testing"

// ES: TestParallelChunkSumMatchesSequentialAcrossWorkerCounts verifica casos vacíos y múltiples configuraciones de workers.
// EN: TestParallelChunkSumMatchesSequentialAcrossWorkerCounts checks empty inputs and multiple worker counts.
func TestParallelChunkSumMatchesSequentialAcrossWorkerCounts(t *testing.T) {
	if got := ParallelChunkSum(nil, 4); got != 0 {
		t.Fatalf("ParallelChunkSum(nil) = %d, want 0", got)
	}

	// ES: Usa longitud prima (103) para ejercitar bloques finales de menor tamaño.
	// EN: Use a prime length (103) to exercise shorter trailing chunk boundaries.
	values := make([]int, 103)
	want := 0
	for i := range values {
		values[i] = i + 1
		want += values[i]
	}

	// ES: Comprueba equivalencia exacta desde selección automática (0) hasta exceso de workers (200).
	// EN: Verify exact equivalence from automatic worker count (0) up to oversubscribed workers (200).
	for _, workers := range []int{0, 1, 2, 4, 16, 200} {
		if got := ParallelChunkSum(values, workers); got != want {
			t.Fatalf("ParallelChunkSum(workers=%d) = %d, want %d", workers, got, want)
		}
	}
}
