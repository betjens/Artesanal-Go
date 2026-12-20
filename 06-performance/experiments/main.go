package main

import "fmt"

// hasDuplicateQuadratic compara cada par; su trabajo crece de forma cuadrática.
func hasDuplicateQuadratic(values []int) bool {
	for i := 0; i < len(values); i++ {
		for j := i + 1; j < len(values); j++ {
			if values[i] == values[j] {
				return true
			}
		}
	}
	return false
}

// hasDuplicateMap guarda los valores vistos y tiene tiempo lineal esperado con un map.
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

// main imprime el resultado de ambos métodos con la misma entrada.
func main() {
	values := []int{1, 2, 3, 2}
	fmt.Printf("duplicate: %t %t\n", hasDuplicateQuadratic(values), hasDuplicateMap(values))
}
