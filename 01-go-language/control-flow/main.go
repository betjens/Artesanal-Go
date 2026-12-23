// ES: Ejemplos de flujo de control en Go: bucles, switch sin expresion, shadowing, copias en range y break etiquetado.
// EN: Go control-flow examples: loops, expressionless switch, variable shadowing, range copies, and labeled break.
package main

import "fmt"

// ES: sumTo acumula los enteros desde 1 hasta limit; con un limite no positivo devuelve cero.
// EN: sumTo accumulates integers from 1 up to limit; for a non-positive limit it returns zero.
func sumTo(limit int) int {
	sum := 0
	for value := 1; value <= limit; value++ {
		sum += value
	}
	return sum
}

// ES: classify usa un switch sin expresion para evaluar intervalos de puntaje en orden.
// EN: classify uses an expressionless switch to evaluate score ranges in order.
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

// ES: resolvePortShadowed ilustra el error clasico de variable shadowing con := en un bloque interno.
// EN: resolvePortShadowed illustrates the classic variable shadowing bug using := inside an inner block.
func resolvePortShadowed(useCustom bool) int {
	port := 8080
	if useCustom {
		// ES: Sombra local: crea otra variable port y NO modifica la variable externa.
		// EN: Local shadow: creates a new port variable and does NOT modify the outer variable.
		port := 9090
		_ = port
	}
	return port
}

// ES: resolvePort asigna sobre la variable externa declarada previamente sin crear una sombra.
// EN: resolvePort assigns to the previously declared outer variable without creating a shadow.
func resolvePort(useCustom bool) int {
	port := 8080
	if useCustom {
		port = 9090
	}
	return port
}

// ES: Account ejemplifica como for-range copia cada elemento por valor al iterar un slice.
// EN: Account exemplifies how for-range copies each element by value when iterating over a slice.
type Account struct {
	// ES: Owner identifica al titular de la cuenta.
	// EN: Owner identifies the account holder.
	Owner string
	// ES: Balance almacena el saldo entero actual.
	// EN: Balance stores the current integer balance.
	Balance int
}

// ES: addBonusRangeCopy falla al mutar el slice porque account en for-range es una copia local.
// EN: addBonusRangeCopy fails to mutate the slice because account in for-range is a local copy.
func addBonusRangeCopy(accounts []Account, bonus int) {
	for _, account := range accounts {
		account.Balance += bonus
		_ = account
	}
}

// ES: addBonus muta el elemento real del slice indexando directamente por posicion accounts[i].
// EN: addBonus mutates the actual slice element by indexing directly via accounts[i].
func addBonus(accounts []Account, bonus int) {
	for i := range accounts {
		accounts[i].Balance += bonus
	}
}

// ES: containsInMatrix usa una etiqueta de bucle explicita para salir de dos niveles anidados limpiamente.
// EN: containsInMatrix uses an explicit loop label to break out of two nested levels cleanly.
func containsInMatrix(matrix [][]int, target int) (int, int, bool) {
	// ES: Inicializamos las coordenadas de resultado antes de iniciar la busqueda bidimensional.
	// EN: Initialize result coordinates before starting the two-dimensional search.
	var foundRow, foundCol int
	found := false

	// ES: Etiquetamos el bucle externo para cortar ambas dimensiones al hallar target.
	// EN: Label the outer loop so both dimensions terminate immediately upon finding target.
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

// ES: main muestra un ciclo, un switch sin expresion y la mutacion segura por indice en range.
// EN: main demonstrates a loop, an expressionless switch, and safe index-based mutation in range.
func main() {
	// ES: Preparamos datos de ejemplo y aplicamos la bonificacion mutando por indice.
	// EN: Prepare sample data and apply the bonus using index-based mutation.
	const score = 75
	accounts := []Account{{Owner: "Ada", Balance: 100}}
	addBonus(accounts, 25)

	// ES: Imprimimos los resultados de cada construccion de control de flujo.
	// EN: Print the results of each control-flow construct.
	fmt.Printf("sum: %d\n", sumTo(5))
	fmt.Printf("result: %s\n", classify(score))
	fmt.Printf("port: %d balance: %d\n", resolvePort(true), accounts[0].Balance)
}
