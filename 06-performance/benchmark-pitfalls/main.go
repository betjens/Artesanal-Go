// ES: Funciones puras y conjuntos de datos deterministas para contrastar errores frecuentes en benchmarks de Go.
// EN: Pure functions and deterministic datasets illustrating common Go benchmarking pitfalls and fixes.
package main

import (
	"fmt"
	"sort"
)

// ES: FilterAndSortPositive extrae los enteros positivos en un slice nuevo y los ordena sin mutar la entrada.
// EN: FilterAndSortPositive copies positive integers into a fresh slice and sorts them without mutating the input.
func FilterAndSortPositive(input []int) []int {
	// ES: Clona únicamente los valores positivos para preservar intacto el slice fuente entre iteraciones.
	// EN: Copy only positive values so repeated benchmark iterations never mutate the source slice.
	positives := make([]int, 0, len(input))
	for _, value := range input {
		if value > 0 {
			positives = append(positives, value)
		}
	}
	sort.Ints(positives)
	return positives
}

// ES: MakeDeterministicDataset genera un slice pseudoaleatorio reproducible sin depender del reloj ni estado global.
// EN: MakeDeterministicDataset generates a reproducible pseudo-random slice free of clock or global RNG state.
func MakeDeterministicDataset(size int) []int {
	data := make([]int, size)
	seed := uint64(0x9e3779b97f4a7c15)
	// ES: Avanza un generador congruencial lineal fijo e intercala valores negativos cada tres posiciones.
	// EN: Step a fixed linear congruential generator and inject negative values every third index.
	for i := range size {
		seed = seed*6364136223846793005 + 1442695040888963407
		val := int(int32(seed >> 32))
		if i%3 == 0 && val > 0 {
			val = -val
		}
		data[i] = val
	}
	return data
}

// ES: main muestra el filtrado y ordenamiento ascendente de positivos sobre una muestra pequeña.
// EN: main demonstrates filtering and ascending sorting of positive values on a small sample.
func main() {
	sample := []int{9, -3, 4, 0, 1, -8, 7}
	sorted := FilterAndSortPositive(sample)
	fmt.Printf("input=%v sorted-positives=%v\n", sample, sorted)
}
