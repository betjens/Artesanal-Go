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

// resolvePortShadowed ilustra el error clasico de variable shadowing con `:=` en un bloque interno.
func resolvePortShadowed(useCustom bool) int {
	port := 8080
	if useCustom {
		port := 9090 // Sombra local: NO modifica la variable `port` externa.
		_ = port
	}
	return port
}

// resolvePort asigna sobre la variable externa declarada previamente sin crear una sombra.
func resolvePort(useCustom bool) int {
	port := 8080
	if useCustom {
		port = 9090
	}
	return port
}

// Account ejemplifica como `for-range` copia cada elemento por valor al iterar.
type Account struct {
	Owner   string
	Balance int
}

// addBonusRangeCopy falla al mutar el slice porque `account` en `for _, account := range` es una copia.
func addBonusRangeCopy(accounts []Account, bonus int) {
	for _, account := range accounts {
		account.Balance += bonus
		_ = account
	}
}

// addBonus muta el elemento real del slice indexando por posicion `accounts[i]`.
func addBonus(accounts []Account, bonus int) {
	for i := range accounts {
		accounts[i].Balance += bonus
	}
}

// containsInMatrix usa una etiqueta de bucle explicita para salir de dos niveles anidados limpiamente.
func containsInMatrix(matrix [][]int, target int) (int, int, bool) {
	var foundRow, foundCol int
	found := false

search:
	for r, row := range matrix {
		for c, value := range row {
			if value == target {
				foundRow, foundCol, found = r, c, true
				break search
			}
		}
	}
	return foundRow, foundCol, found
}

// main muestra un ciclo, un switch sin expresion y la mutacion segura por indice en range.
func main() {
	const score = 75
	accounts := []Account{{Owner: "Ada", Balance: 100}}
	addBonus(accounts, 25)
	fmt.Printf("sum: %d\n", sumTo(5))
	fmt.Printf("result: %s\n", classify(score))
	fmt.Printf("port: %d balance: %d\n", resolvePort(true), accounts[0].Balance)
}
