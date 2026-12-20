package main

import "fmt"

// sumTo acumula los enteros desde 1 hasta limit; con un limite no positivo devuelve cero.
func sumTo(limit int) int {
	sum := 0
	for value := 1; value <= limit; value++ {
		sum += value
	}
	return sum
}

// classify usa un switch sin expresion para evaluar condiciones en orden.
func classify(score int) string {
	switch {
	case score < 0:
		return "invalid"
	case score < 60:
		return "fail"
	case score < 100:
		return "pass"
	default:
		return "invalid"
	}
}

// main muestra un ciclo y una seleccion condicional con datos concretos.
func main() {
	const score = 75
	fmt.Printf("sum: %d\n", sumTo(5))
	fmt.Printf("result: %s\n", classify(score))
}
