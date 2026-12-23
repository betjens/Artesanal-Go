// ES: Comparación de detección de duplicados mediante barrido cuadrático sin memoria extra frente a mapa predimensionado.
// EN: Duplicate detection comparison pitting zero-allocation quadratic scan against a pre-sized hash map.
package main

import "fmt"

// ES: hasDuplicateQuadratic compara todos los pares posibles con coste temporal cuadrático O(n^2).
// EN: hasDuplicateQuadratic compares every pair of elements with quadratic O(n^2) time complexity.
func hasDuplicateQuadratic(values []int) bool {
	for i := range values {
		for j := i + 1; j < len(values); j++ {
			if values[i] == values[j] {
				return true
			}
		}
	}
	return false
}

// ES: hasDuplicateMap registra elementos vistos en un map predimensionado con tiempo lineal esperado O(n).
// EN: hasDuplicateMap tracks seen items in a pre-sized map with expected O(n) linear time complexity.
func hasDuplicateMap(values []int) bool {
	seen := make(map[int]struct{}, len(values))
	for _, value := range values {
		if _, found := seen[value]; found {
			return true
		}
		seen[value] = struct{}{}
	}
	return false
}

// ES: main ejecuta ambas estrategias sobre la misma muestra con un elemento repetido.
// EN: main runs both duplicate-detection strategies on the same sample slice containing a duplicate.
func main() {
	values := []int{1, 2, 3, 2}
	fmt.Printf("duplicate: %t %t\n", hasDuplicateQuadratic(values), hasDuplicateMap(values))
}
