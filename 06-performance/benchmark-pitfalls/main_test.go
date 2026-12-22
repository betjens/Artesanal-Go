package main

import (
	"fmt"
	"sort"
	"testing"
)

var benchmarkSink []int

// TestFilterAndSortPositiveDoesNotMutateInput comprueba pureza y orden ascendente.
func TestFilterAndSortPositiveDoesNotMutateInput(t *testing.T) {
	original := []int{5, -2, 3, 0, 1}
	snapshot := append([]int(nil), original...)

	got := FilterAndSortPositive(original)
	if len(got) != 3 || got[0] != 1 || got[1] != 3 || got[2] != 5 {
		t.Fatalf("FilterAndSortPositive = %v, want [1 3 5]", got)
	}
	for i := range original {
		if original[i] != snapshot[i] {
			t.Fatalf("input mutated at %d: got %v, want %v", i, original, snapshot)
		}
	}
}

// TestMakeDeterministicDatasetIsReproducible garantiza que dos corridas midan exactamente los mismos datos.
func TestMakeDeterministicDatasetIsReproducible(t *testing.T) {
	a := MakeDeterministicDataset(64)
	b := MakeDeterministicDataset(64)
	for i := range a {
		if a[i] != b[i] {
			t.Fatalf("dataset mismatch at index %d: %d != %d", i, a[i], b[i])
		}
	}
}

// BenchmarkSetupIncludedBad ilustra el error de construir los datos dentro del bucle medido o sin ResetTimer.
func BenchmarkSetupIncludedBad(b *testing.B) {
	b.ReportAllocs()
	var local []int
	for i := 0; i < b.N; i++ {
		dataset := MakeDeterministicDataset(256) // Contamina la medicion con el coste del generador!
		local = FilterAndSortPositive(dataset)
	}
	benchmarkSink = local
}

// BenchmarkInPlaceMutationBad ilustra el error de ordenar el mismo slice en su sitio en cada iteracion:
// la iteracion 0 ordena datos desordenados, pero las iteraciones 1..b.N-1 miden un slice YA ordenado!
func BenchmarkInPlaceMutationBad(b *testing.B) {
	dataset := MakeDeterministicDataset(256)
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		sort.Ints(dataset)
	}
	benchmarkSink = dataset
}

// BenchmarkFilterAndSortControlled aisla setup con ResetTimer, parametriza tamanos y ancla el resultado.
func BenchmarkFilterAndSortControlled(b *testing.B) {
	for _, size := range []int{64, 256, 1024} {
		b.Run(fmt.Sprintf("size=%d", size), func(b *testing.B) {
			dataset := MakeDeterministicDataset(size)
			b.ReportAllocs()
			b.ResetTimer()

			var local []int
			for i := 0; i < b.N; i++ {
				local = FilterAndSortPositive(dataset)
			}
			benchmarkSink = local
		})
	}
}
