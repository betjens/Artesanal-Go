package main

import "fmt"

// Measurable describe cualquier valor que pueda calcular un area entera.
type Measurable interface {
	Area() int
}

// Rectangle guarda las dos dimensiones necesarias para calcular un area.
type Rectangle struct {
	Width  int
	Height int
}

// Area implementa el comportamiento requerido por Measurable.
func (rectangle Rectangle) Area() int {
	return rectangle.Width * rectangle.Height
}

// areaOf depende de la operacion Area, no de un tipo concreto.
func areaOf(shape Measurable) int {
	return shape.Area()
}

// main demuestra que Rectangle satisface Measurable implicitamente.
func main() {
	rectangle := Rectangle{Width: 3, Height: 4}
	fmt.Println("area:", areaOf(rectangle))
}
