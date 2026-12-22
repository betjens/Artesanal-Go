package main

import (
	"fmt"
	"sort"
)

// FilterAndSortPositive representa una operacion pura cuyo coste depende del tamano y distribucion de entrada.
// Clona los positivos antes de ordenar para que llamadas repetidas en un benchmark no muten el slice fuente.
func FilterAndSortPositive(input []int) []int {
	positives := make([]int, 0, len(input))
	for _, value := range input {
		if value > 0 {
			positives = append(positives, value)
		}
	}
	sort.Ints(positives)
	return positives
}

// MakeDeterministicDataset construye una entrada reproducible sin depender de relojes o aleatoriedad externa.
func MakeDeterministicDataset(size int) []int {
	data := make([]int, size)
	seed := uint64(0x9e3779b97f4a7c15)
	for i := 0; i < size; i++ {
		seed = seed*6364136223846793005 + 1442695040888963407
		val := int(int32(seed >> 32))
		if i%3 == 0 && val > 0 {
			val = -val
		}
		data[i] = val
	}
	return data
}

func main() {
	sample := []int{9, -3, 4, 0, 1, -8, 7}
	sorted := FilterAndSortPositive(sample)
	fmt.Printf("input=%v sorted-positives=%v\n", sample, sorted)
}
