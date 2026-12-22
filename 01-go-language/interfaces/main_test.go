package main

import "testing"

type unitSquare struct{}

func (unitSquare) Area() int { return 1 }

// TestAreaOfAndDescribe verifica satisfaccion implicita y asercion comma-ok segura.
func TestAreaOfAndDescribe(t *testing.T) {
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

	var composed NamedShape = rect
	if composed.Name() != "rectangle" || composed.Area() != 12 {
		t.Fatalf("NamedShape composition failed: %s / %d", composed.Name(), composed.Area())
	}
}

// TestTypedNilInterfaceTrap demuestra que un puntero nil envuelto en interfaz NO es `== nil`.
func TestTypedNilInterfaceTrap(t *testing.T) {
	bad := makeShapeTypedNilBad(false)
	if bad == nil {
		t.Fatal("expected typed-nil interface to be non-nil (demonstrating the Go nil-interface trap)")
	}

	good := makeShape(false)
	if good != nil {
		t.Fatalf("makeShape(false) = %#v, want true nil interface", good)
	}
	if valid := makeShape(true); valid == nil || valid.Area() != 4 {
		t.Fatalf("makeShape(true) = %#v, want non-nil shape with area 4", valid)
	}
}
