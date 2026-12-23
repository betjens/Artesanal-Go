// ES: Pruebas unitarias de satisfaccion implicita, composicion de interfaces y nil tipado.
// EN: Unit tests for implicit satisfaction, interface composition, and typed-nil behavior.
package main

import "testing"

// ES: unitSquare implementa Measurable pero no Named para ejercitar la rama alternativa de describe.
// EN: unitSquare implements Measurable but not Named to exercise the fallback branch of describe.
type unitSquare struct{}

// ES: Area devuelve el area unitaria fija del cuadrado de prueba.
// EN: Area returns the fixed unit area of the test square.
func (unitSquare) Area() int { return 1 }

// ES: TestAreaOfAndDescribe verifica satisfaccion implicita, composicion y asercion comma-ok segura.
// EN: TestAreaOfAndDescribe verifies implicit satisfaction, composition, and safe comma-ok assertion.
func TestAreaOfAndDescribe(t *testing.T) {
	// ES: Evaluamos areaOf y describe tanto con un tipo que implementa Named como con uno que no.
	// EN: Evaluate areaOf and describe both with a type implementing Named and with one that does not.
	rect := Rectangle{Width: 3, Height: 4}
	if got := areaOf(rect); got != 12 {
		t.Fatalf("areaOf = %d, want 12", got)
	}
	if got := describe(rect); got != "rectangle=12" {
		t.Fatalf("describe(rect) = %q, want %q", got, "rectangle=12")
	}
	if got := describe(unitSquare{}); got != "shape=1" {
		t.Fatalf("describe(unitSquare) = %q, want %q", got, "shape=1")
	}

	// ES: Verificamos que Rectangle satisfaga tambien la interfaz compuesta NamedShape.
	// EN: Verify that Rectangle also satisfies the composed NamedShape interface.
	var composed NamedShape = rect
	if composed.Name() != "rectangle" || composed.Area() != 12 {
		t.Fatalf("NamedShape composition failed: %s / %d", composed.Name(), composed.Area())
	}
}

// ES: TestTypedNilInterfaceTrap demuestra que un puntero nil envuelto en interfaz NO es igual a nil.
// EN: TestTypedNilInterfaceTrap demonstrates that a nil pointer wrapped in an interface is NOT equal to nil.
func TestTypedNilInterfaceTrap(t *testing.T) {
	// ES: Confirmamos que la variante defectuosa devuelve una interfaz distinta de nil.
	// EN: Confirm that the buggy variant returns a non-nil interface value.
	bad := makeShapeTypedNilBad(false)
	if bad == nil {
		t.Fatal("expected typed-nil interface to be non-nil (demonstrating the Go nil-interface trap)")
	}

	// ES: Verificamos que makeShape devuelva un nil real cuando valid=false y una figura valida cuando valid=true.
	// EN: Verify that makeShape returns a true nil when valid=false and a valid shape when valid=true.
	good := makeShape(false)
	if good != nil {
		t.Fatalf("makeShape(false) = %#v, want true nil interface", good)
	}
	if valid := makeShape(true); valid == nil || valid.Area() != 4 {
		t.Fatalf("makeShape(true) = %#v, want non-nil shape with area 4", valid)
	}
}
