// ES: Primer programa ejecutable en Go que demuestra la estructura minima de un paquete main.
// EN: First executable Go program demonstrating the minimal structure of a main package.
package main

import "fmt"

// ES: greeting devuelve el saludo inicial del ejemplo para facilitar su verificacion en pruebas.
// EN: greeting returns the initial greeting of the example to make unit testing straightforward.
func greeting() string {
	return "Hola, Go"
}

// ES: main imprime un mensaje por salida estandar como punto de entrada del ejecutable.
// EN: main prints a message to standard output as the entry point of the executable.
func main() {
	fmt.Println(greeting())
}
