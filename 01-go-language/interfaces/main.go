// ES: Ejemplos de interfaces en Go: satisfaccion implicita, composicion, comma-ok y trampa del nil tipado.
// EN: Go interface examples: implicit satisfaction, composition, comma-ok assertions, and the typed-nil trap.
package main

import "fmt"

// ES: Measurable describe cualquier valor que pueda calcular un area entera.
// EN: Measurable describes any value capable of calculating an integer area.
type Measurable interface {
	Area() int
}

// ES: Named describe cualquier valor con una etiqueta legible.
// EN: Named describes any value with a human-readable label.
type Named interface {
	Name() string
}

// ES: NamedShape compone dos interfaces pequenas sin acoplar tipos concretos.
// EN: NamedShape composes two small interfaces without coupling concrete types.
type NamedShape interface {
	Measurable
	Named
}

// ES: Rectangle guarda las dos dimensiones necesarias para calcular un area.
// EN: Rectangle holds the two dimensions needed to compute an area.
type Rectangle struct {
	// ES: Width representa el ancho del rectangulo.
	// EN: Width represents the width of the rectangle.
	Width int
	// ES: Height representa el alto del rectangulo.
	// EN: Height represents the height of the rectangle.
	Height int
}

// ES: Area implementa el comportamiento requerido por Measurable.
// EN: Area implements the behavior required by Measurable.
func (rectangle Rectangle) Area() int {
	return rectangle.Width * rectangle.Height
}

// ES: Name devuelve el identificador legible de la figura.
// EN: Name returns the human-readable identifier of the shape.
func (rectangle Rectangle) Name() string {
	return "rectangle"
}

// ES: areaOf depende de la operacion Area y no de un tipo concreto.
// EN: areaOf depends on the Area operation rather than on a concrete type.
func areaOf(shape Measurable) int {
	return shape.Area()
}

// ES: describe usa una asercion segura comma-ok para enriquecer la salida si implementa Named.
// EN: describe uses a safe comma-ok type assertion to enrich output when Named is implemented.
func describe(shape Measurable) string {
	if named, ok := shape.(Named); ok {
		return fmt.Sprintf("%s=%d", named.Name(), shape.Area())
	}
	return fmt.Sprintf("shape=%d", shape.Area())
}

// ES: makeShapeTypedNilBad ilustra la trampa clasica de devolver un puntero tipado nil envuelto en interfaz.
// EN: makeShapeTypedNilBad illustrates the classic pitfall of returning a typed nil pointer wrapped in an interface.
func makeShapeTypedNilBad(valid bool) Measurable {
	// ES: Declaramos un puntero concreto *Rectangle inicialmente nil.
	// EN: Declare a concrete *Rectangle pointer initially set to nil.
	var rect *Rectangle
	if valid {
		rect = &Rectangle{Width: 2, Height: 2}
	}
	// ES: Si !valid, la interfaz retiene el descriptor de tipo *Rectangle y NO sera igual a nil.
	// EN: If !valid, the returned interface retains the *Rectangle type descriptor and will NOT equal nil.
	return rect
}

// ES: makeShape devuelve explicitamente el literal nil sin tipo cuando no existe figura valida.
// EN: makeShape explicitly returns an untyped nil literal when no valid shape exists.
func makeShape(valid bool) Measurable {
	if !valid {
		return nil
	}
	return &Rectangle{Width: 2, Height: 2}
}

// ES: main demuestra satisfaccion implicita, composicion y aserciones seguras sobre Rectangle.
// EN: main demonstrates implicit satisfaction, composition, and safe assertions on Rectangle.
func main() {
	rectangle := Rectangle{Width: 3, Height: 4}
	fmt.Println("area:", areaOf(rectangle))
	fmt.Println("describe:", describe(rectangle))
}
