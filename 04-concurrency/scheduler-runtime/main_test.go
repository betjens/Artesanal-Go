package main

import "testing"

// TestParallelChunkSumMatchesSequentialAcrossWorkerCounts comprueba particionado exacto y casos borde.
func TestParallelChunkSumMatchesSequentialAcrossWorkerCounts(t *testing.T) {
	if got := ParallelChunkSum(nil, 4); got != 0 {
		t.Fatalf("ParallelChunkSum(nil) = %d, want 0", got)
	}

	values := make([]int, 103) // Tamano primo para ejercitar el ultimo bloque mas corto.
	want := 0
	for i := range values {
		values[i] = i + 1
		want += values[i]
	}

	for _, workers := range []int{0, 1, 2, 4, 16, 200} {
		if got := ParallelChunkSum(values, workers); got != want {
			t.Fatalf("ParallelChunkSum(workers=%d) = %d, want %d", workers, got, want)
		}
	}
}
