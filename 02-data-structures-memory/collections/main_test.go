package main

import "testing"

// TestAddTag comprueba que addTag devuelve una coleccion con el elemento nuevo.
func TestAddTag(t *testing.T) {
	got := addTag([]string{"go"}, "backend")
	if len(got) != 2 || got[1] != "backend" {
		t.Fatalf("addTag result = %v, want [go backend]", got)
	}
}

// TestArrayArgumentIsCopied comprueba que la funcion no altera el array del llamador.
func TestArrayArgumentIsCopied(t *testing.T) {
	pair := [2]string{"Go", "slices"}
	_ = replaceFirst(pair, "changed")
	if pair[0] != "Go" {
		t.Fatalf("original array changed to %q", pair[0])
	}
}

// TestSliceArgumentSharesElements comprueba que el cambio de un elemento es visible al llamador.
func TestSliceArgumentSharesElements(t *testing.T) {
	tags := []string{"Go", "slices"}
	setFirst(tags, "go")
	if tags[0] != "go" {
		t.Fatalf("first slice element = %q, want go", tags[0])
	}
}

// TestStockFor distingue una clave presente de una clave ausente.
func TestStockFor(t *testing.T) {
	stock := map[string]int{"book": 3}

	if quantity, found := stockFor(stock, "book"); !found || quantity != 3 {
		t.Fatalf("stockFor(book) = (%d, %t), want (3, true)", quantity, found)
	}
	if quantity, found := stockFor(stock, "pen"); found || quantity != 0 {
		t.Fatalf("stockFor(pen) = (%d, %t), want (0, false)", quantity, found)
	}
}

// TestIncrement comprueba que el puntero permite cambiar la variable original.
func TestIncrement(t *testing.T) {
	value := 2
	increment(&value)
	if value != 3 {
		t.Fatalf("incremented value = %d, want 3", value)
	}
}
