package main

import (
	"fmt"
	"strings"
)

// normalizeLabel recorta espacios laterales y convierte el texto a minusculas.
func normalizeLabel(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}

// main imprime la forma normalizada que se prueba y mide en este paquete.
func main() {
	fmt.Println(normalizeLabel("  Artesanal Go  "))
}
