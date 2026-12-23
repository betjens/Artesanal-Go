// ES: Microbenchmarks comparativos de complejidad algorítmica, construcción de cadenas y localidad de caché.
// EN: Comparative microbenchmarks for algorithmic complexity, string construction, and CPU cache locality.
package main

import (
	"strings"
	"testing"
)

// ES: Variables sumidero globales para hacer observables los resultados ante el optimizador del compilador.
// EN: Package-level sink variables keeping benchmark outputs observable to the compiler optimizer.
var (
	benchmarkBool   bool
	benchmarkString string
	benchmarkTotal  uint64
)

// ES: Point modela una estructura pequeña para inspeccionar retorno por valor frente a escape por puntero.
// EN: Point models a small struct for inspecting value return versus pointer escape behavior.
type Point struct {
	X int
}

// ES: makePointValue devuelve un Point por valor permaneciendo en la pila del llamador.
// EN: makePointValue returns a Point by value so it stays on the caller stack.
func makePointValue(value int) Point {
	return Point{X: value}
}

// ES: makePointPointer devuelve un puntero a Point útil para inspeccionar análisis de escape con -gcflags=-m.
// EN: makePointPointer returns a pointer to Point useful for inspecting escape analysis via -gcflags=-m.
func makePointPointer(value int) *Point {
	point := Point{X: value}
	return &point
}

// ES: buildWithJoin une fragmentos de texto con strings.Join en una sola reserva dimensionada.
// EN: buildWithJoin concatenates string slices using strings.Join with single-pass sizing.
func buildWithJoin(parts []string) string {
	return strings.Join(parts, "")
}

// ES: buildWithConcat concatena incrementalmente con += generando asignaciones intermedias repetidas.
// EN: buildWithConcat incrementally concatenates with +=, causing repeated intermediate allocations.
func buildWithConcat(parts []string) string {
	result := ""
	for _, part := range parts {
		result += part
	}
	return result
}

// ES: buildWithBuilder precalcula la longitud total y escribe todas las partes en un único strings.Builder.
// EN: buildWithBuilder precomputes total byte length and writes all parts into a single strings.Builder.
func buildWithBuilder(parts []string) string {
	// ES: Suma los tamaños de cada fragmento para reservar exactamente una vez con Grow.
	// EN: Sum fragment lengths upfront so Grow allocates the backing buffer only once.
	length := 0
	for _, part := range parts {
		length += len(part)
	}

	var builder strings.Builder
	builder.Grow(length)
	for _, part := range parts {
		builder.WriteString(part)
	}
	return builder.String()
}

// ES: makeMatrix construye una matriz cuadrada inicializada con enteros crecientes por fila.
// EN: makeMatrix allocates a square matrix populated with monotonically increasing values per row.
func makeMatrix(size int) [][]uint64 {
	matrix := make([][]uint64, size)
	for row := range matrix {
		matrix[row] = make([]uint64, size)
		for column := range matrix[row] {
			matrix[row][column] = uint64(row*size + column)
		}
	}
	return matrix
}

// ES: sumRows recorre cada fila secuencialmente aprovechando la localidad espacial en líneas de caché.
// EN: sumRows traverses each row sequentially, exploiting spatial locality across CPU cache lines.
func sumRows(matrix [][]uint64) uint64 {
	var sum uint64
	for row := range matrix {
		for column := range matrix[row] {
			sum += matrix[row][column]
		}
	}
	return sum
}

// ES: sumColumns salta de fila en fila por columna degradando la localidad espacial de caché.
// EN: sumColumns jumps across rows for each column, degrading spatial CPU cache locality.
func sumColumns(matrix [][]uint64) uint64 {
	var sum uint64
	if len(matrix) == 0 {
		return sum
	}
	// ES: Recorre primero el índice de columna provocando saltos entre slices de distintas filas.
	// EN: Iterate column-outer and row-inner, causing strided jumps across separate row allocations.
	for column := range matrix[0] {
		for row := range matrix {
			sum += matrix[row][column]
		}
	}
	return sum
}

// ES: BenchmarkDuplicateDetection compara búsqueda cuadrática O(n^2) frente a tabla hash O(n) esperado.
// EN: BenchmarkDuplicateDetection compares O(n^2) pairwise scan against expected O(n) map lookup.
func BenchmarkDuplicateDetection(b *testing.B) {
	// ES: Inicializa 256 enteros únicos para ejercitar el peor caso sin retorno temprano.
	// EN: Initialize 256 unique integers to exercise the full scan without early return.
	values := make([]int, 256)
	for i := range values {
		values[i] = i
	}

	b.Run("quadratic", func(b *testing.B) {
		for b.Loop() {
			benchmarkBool = hasDuplicateQuadratic(values)
		}
	})
	b.Run("map", func(b *testing.B) {
		for b.Loop() {
			benchmarkBool = hasDuplicateMap(values)
		}
	})
}

// ES: BenchmarkStringBuild compara asignaciones y tiempo entre concatenación, strings.Join y strings.Builder.
// EN: BenchmarkStringBuild compares allocations and latency across += concatenation, strings.Join, and strings.Builder.
func BenchmarkStringBuild(b *testing.B) {
	// ES: Prepara 64 fragmentos cortos idénticos fuera de los sub-benchmarks medidos.
	// EN: Prepare 64 short identical string parts outside the timed sub-benchmarks.
	parts := make([]string, 64)
	for i := range parts {
		parts[i] = "go"
	}

	b.Run("concat", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			benchmarkString = buildWithConcat(parts)
		}
	})
	b.Run("join", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			benchmarkString = buildWithJoin(parts)
		}
	})
	b.Run("builder", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			benchmarkString = buildWithBuilder(parts)
		}
	})
}

// ES: BenchmarkCacheTraversal compara el recorrido contiguo por filas frente al recorrido por columnas.
// EN: BenchmarkCacheTraversal compares contiguous row-major traversal against column-major traversal.
func BenchmarkCacheTraversal(b *testing.B) {
	matrix := makeMatrix(256)
	b.Run("rows", func(b *testing.B) {
		for b.Loop() {
			benchmarkTotal = sumRows(matrix)
		}
	})
	b.Run("columns", func(b *testing.B) {
		for b.Loop() {
			benchmarkTotal = sumColumns(matrix)
		}
	})
}
