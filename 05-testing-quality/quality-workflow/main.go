// ES: Normalización determinista de etiquetas para flujo integral de pruebas en tabla, fuzzing y benchmarks.
// EN: Deterministic label normalization supporting a complete table-test, fuzzing, and benchmark workflow.
package main

import (
	"fmt"
	"strings"
)

// ES: normalizeLabel recorta espacios extremos y convierte el texto a minúsculas.
// EN: normalizeLabel trims leading/trailing whitespace and converts text to lowercase.
func normalizeLabel(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}

// ES: main imprime la forma normalizada de una cadena de ejemplo.
// EN: main prints the normalized form of a sample input string.
func main() {
	fmt.Println(normalizeLabel("  Artesanal Go  "))
}
