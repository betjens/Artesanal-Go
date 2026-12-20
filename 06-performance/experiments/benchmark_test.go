package main

import (
	"strings"
	"testing"
)

// Estas variables globales hacen observable para el compilador cada resultado medido.
var (
	benchmarkBool   bool
	benchmarkString string
	benchmarkTotal  uint64
)

// Point es un valor pequeño para comparar retornos por valor y por puntero.
type Point struct {
	X int
}

// makePointValue devuelve un punto por valor.
func makePointValue(value int) Point {
	return Point{X: value}
}

// makePointPointer devuelve un puntero cuyo escape se puede inspeccionar.
func makePointPointer(value int) *Point {
	point := Point{X: value}
	return &point
}

// buildWithJoin combina las partes con la función Join de la biblioteca estándar.
func buildWithJoin(parts []string) string {
	return strings.Join(parts, "")
}

// buildWithConcat agrega una cadena por vez y puede asignar memoria repetidamente.
func buildWithConcat(parts []string) string {
	result := ""
	for _, part := range parts {
		result += part
	}
	return result
}

// buildWithBuilder reserva espacio y agrega cada parte a un único builder.
func buildWithBuilder(parts []string) string {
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

// makeMatrix llena las filas de forma contigua con valores crecientes.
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

// sumRows recorre cada fila en el orden en que están almacenados sus elementos.
func sumRows(matrix [][]uint64) uint64 {
	var sum uint64
	for row := range matrix {
		for column := range matrix[row] {
			sum += matrix[row][column]
		}
	}
	return sum
}

// sumColumns salta entre filas para cada columna y puede aprovechar menos la caché.
func sumColumns(matrix [][]uint64) uint64 {
	var sum uint64
	if len(matrix) == 0 {
		return sum
	}
	for column := range matrix[0] {
		for row := range matrix {
			sum += matrix[row][column]
		}
	}
	return sum
}

// BenchmarkDuplicateDetection compara el trabajo cuadrático con el lineal esperado.
func BenchmarkDuplicateDetection(b *testing.B) {
	values := make([]int, 256)
	for i := range values {
		values[i] = i
	}

	b.Run("quadratic", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			benchmarkBool = hasDuplicateQuadratic(values)
		}
	})
	b.Run("map", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			benchmarkBool = hasDuplicateMap(values)
		}
	})
}

// BenchmarkStringBuild compara tres formas de combinar las mismas partes de texto.
func BenchmarkStringBuild(b *testing.B) {
	parts := make([]string, 64)
	for i := range parts {
		parts[i] = "go"
	}

	b.Run("concat", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			benchmarkString = buildWithConcat(parts)
		}
	})
	b.Run("join", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			benchmarkString = buildWithJoin(parts)
		}
	})
	b.Run("builder", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			benchmarkString = buildWithBuilder(parts)
		}
	})
}

// BenchmarkCacheTraversal compara el acceso por filas con el acceso por columnas.
func BenchmarkCacheTraversal(b *testing.B) {
	matrix := makeMatrix(256)
	b.Run("rows", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			benchmarkTotal = sumRows(matrix)
		}
	})
	b.Run("columns", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			benchmarkTotal = sumColumns(matrix)
		}
	})
}
