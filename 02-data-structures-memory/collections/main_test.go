// ES: Pruebas unitarias sobre semantica de copia en arrays, memoria compartida en slices, maps y punteros.
// EN: Unit tests covering array copy semantics, slice shared storage, map lookups, and pointers.
package main

import "testing"

// ES: TestAddTag comprueba que addTag devuelve una coleccion con el elemento nuevo agregado.
// EN: TestAddTag verifies that addTag returns a collection containing the newly appended element.
func TestAddTag(t *testing.T) {
	got := addTag([]string{"go"}, "backend")
	if len(got) != 2 || got[1] != "backend" {
		t.Fatalf("addTag result = %v, want [go backend]", got)
	}
}

// ES: TestArrayArgumentIsCopied comprueba que replaceFirst no altera el array del llamador.
// EN: TestArrayArgumentIsCopied verifies that replaceFirst does not alter the caller's array.
func TestArrayArgumentIsCopied(t *testing.T) {
	pair := [2]string{"Go", "slices"}
	_ = replaceFirst(pair, "changed")
	if pair[0] != "Go" {
		t.Fatalf("original array changed to %q", pair[0])
	}
}

// ES: TestSliceArgumentSharesElements comprueba que el cambio de un elemento del slice es visible al llamador.
// EN: TestSliceArgumentSharesElements verifies that mutating a slice element is visible to the caller.
func TestSliceArgumentSharesElements(t *testing.T) {
	tags := []string{"Go", "slices"}
	setFirst(tags, "go")
	if tags[0] != "go" {
		t.Fatalf("first slice element = %q, want go", tags[0])
	}
}

// ES: TestStockFor distingue una clave presente en el map de una clave ausente.
// EN: TestStockFor distinguishes a key present in the map from a missing key.
func TestStockFor(t *testing.T) {
	stock := map[string]int{"book": 3}

	if quantity, found := stockFor(stock, "book"); !found || quantity != 3 {
		t.Fatalf("stockFor(book) = (%d, %t), want (3, true)", quantity, found)
	}
	if quantity, found := stockFor(stock, "pen"); found || quantity != 0 {
		t.Fatalf("stockFor(pen) = (%d, %t), want (0, false)", quantity, found)
	}
}

// ES: TestIncrement comprueba que pasar un puntero permite modificar la variable original.
// EN: TestIncrement verifies that passing a pointer allows modifying the original variable.
func TestIncrement(t *testing.T) {
	value := 2
	increment(&value)
	if value != 3 {
		t.Fatalf("incremented value = %d, want 3", value)
	}
}
