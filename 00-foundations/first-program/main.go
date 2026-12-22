package main

import "fmt"

// greeting devuelve el saludo inicial del ejemplo para facilitar su verificacion.
func greeting() string {
	return "Hola, Go"
}

// main imprime un mensaje para mostrar la entrada minima de un ejecutable Go.
func main() {
	fmt.Println(greeting())
}
