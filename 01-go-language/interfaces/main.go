package main

import "fmt"

// Measurable describe cualquier valor que pueda calcular un area entera.
type Measurable interface {
	Area() int
}

// Named describe cualquier valor con una etiqueta legible.
type Named interface {
	Name() string
}

// NamedShape compone dos interfaces pequenas sin acoplar tipos concretos.
type NamedShape interface {
	Measurable
	Named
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

// Name devuelve el identificador legible de la figura.
func (rectangle Rectangle) Name() string {
	return "rectangle"
}

// areaOf depende de la operacion Area, no de un tipo concreto.
func areaOf(shape Measurable) int {
	return shape.Area()
}

// describe usa una asercion segura comma-ok para enriquecer la salida si implementa Named.
func describe(shape Measurable) string {
	if named, ok := shape.(Named); ok {
		return fmt.Sprintf("%s=%d", named.Name(), shape.Area())
	}
	return fmt.Sprintf("shape=%d", shape.Area())
}

// makeShapeTypedNilBad ilustra la trampa clasica: devolver un puntero tipado nil como interfaz.
func makeShapeTypedNilBad(valid bool) Measurable {
	var rect *Rectangle // tipo concreto *Rectangle, valor nil
	if valid {
		rect = &Rectangle{Width: 2, Height: 2}
	}
	return rect // Si !valid, la interfaz devuelta tiene tipo=*Rectangle y valor=nil -> NO es `== nil`!
}

// makeShape devuelve explicitamente el literal `nil` cuando no existe figura valida.
func makeShape(valid bool) Measurable {
	if !valid {
		return nil
	}
	return &Rectangle{Width: 2, Height: 2}
}

// main demuestra satisfaccion implicita, composicion y aserciones seguras.
func main() {
	rectangle := Rectangle{Width: 3, Height: 4}
	fmt.Println("area:", areaOf(rectangle))
	fmt.Println("describe:", describe(rectangle))
}
