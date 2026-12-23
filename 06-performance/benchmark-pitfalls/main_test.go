// ES: Pruebas y microbenchmarks que contrastan antipatrones de medición frente a benchmarks controlados con b.Loop.
// EN: Tests and microbenchmarks contrasting measurement anti-patterns against controlled b.Loop benchmarks.
package main

import (
	"fmt"
	"sort"
	"testing"
)

// ES: benchmarkSink retiene el resultado medido a nivel de paquete para impedir la eliminación de código muerto.
// EN: benchmarkSink retains the measured slice at package scope to prevent dead-code elimination by the compiler.
var benchmarkSink []int

// ES: TestFilterAndSortPositiveDoesNotMutateInput comprueba el orden ascendente y la inmutabilidad de la entrada.
// EN: TestFilterAndSortPositiveDoesNotMutateInput verifies ascending output order and input immutability.
func TestFilterAndSortPositiveDoesNotMutateInput(t *testing.T) {
	original := []int{5, -2, 3, 0, 1}
	snapshot := append([]int(nil), original...)

	// ES: Ejecuta la función bajo prueba y valida los elementos positivos resultantes.
	// EN: Run the function under test and check the resulting sorted positive elements.
	got := FilterAndSortPositive(original)
	if len(got) != 3 || got[0] != 1 || got[1] != 3 || got[2] != 5 {
		t.Fatalf("FilterAndSortPositive = %v, want [1 3 5]", got)
	}

	// ES: Confirma posición por posición que el slice original no sufrió modificaciones.
	// EN: Confirm index by index that the original input slice was not mutated.
	for i := range original {
		if original[i] != snapshot[i] {
			t.Fatalf("input mutated at %d: got %v, want %v", i, original, snapshot)
		}
	}
}

// ES: TestMakeDeterministicDatasetIsReproducible garantiza que dos invocaciones produzcan exactamente la misma secuencia.
// EN: TestMakeDeterministicDatasetIsReproducible guarantees two calls produce the exact same integer sequence.
func TestMakeDeterministicDatasetIsReproducible(t *testing.T) {
	a := MakeDeterministicDataset(64)
	b := MakeDeterministicDataset(64)
	for i := range a {
		if a[i] != b[i] {
			t.Fatalf("dataset mismatch at index %d: %d != %d", i, a[i], b[i])
		}
	}
}

// ES: BenchmarkSetupIncludedBad ilustra el antipatrón de reconstruir los datos de entrada dentro del bucle medido.
// EN: BenchmarkSetupIncludedBad illustrates the anti-pattern of rebuilding input data inside the timed loop.
func BenchmarkSetupIncludedBad(b *testing.B) {
	b.ReportAllocs()
	var local []int
	// ES: Antipatrón intencional: el coste del generador contamina cada iteración de b.N.
	// EN: Intentional anti-pattern: dataset generation overhead pollutes every b.N iteration.
	for i := 0; i < b.N; i++ {
		dataset := MakeDeterministicDataset(256)
		local = FilterAndSortPositive(dataset)
	}
	benchmarkSink = local
}

// ES: BenchmarkInPlaceMutationBad ilustra el antipatrón de mutar el mismo slice en cada vuelta del benchmark.
// EN: BenchmarkInPlaceMutationBad illustrates the anti-pattern of sorting the same slice in place across iterations.
func BenchmarkInPlaceMutationBad(b *testing.B) {
	dataset := MakeDeterministicDataset(256)
	b.ResetTimer()
	b.ReportAllocs()
	// ES: Antipatrón intencional: tras i=0, todas las iteraciones restantes miden un slice ya ordenado.
	// EN: Intentional anti-pattern: after i=0, all subsequent iterations measure an already-sorted slice.
	for i := 0; i < b.N; i++ {
		sort.Ints(dataset)
	}
	benchmarkSink = dataset
}

// ES: BenchmarkFilterAndSortControlled aísla la preparación automáticamente con b.Loop y parametriza tamaños de entrada.
// EN: BenchmarkFilterAndSortControlled isolates setup automatically via b.Loop and parameterizes input sizes.
func BenchmarkFilterAndSortControlled(b *testing.B) {
	for _, size := range []int{64, 256, 1024} {
		b.Run(fmt.Sprintf("size=%d", size), func(b *testing.B) {
			dataset := MakeDeterministicDataset(size)
			b.ReportAllocs()

			// ES: b.Loop excluye la preparación previa y evita optimizaciones indebidas del bucle.
			// EN: b.Loop excludes setup overhead above and prevents unintended loop optimizations.
			var local []int
			for b.Loop() {
				local = FilterAndSortPositive(dataset)
			}
			benchmarkSink = local
		})
	}
}
