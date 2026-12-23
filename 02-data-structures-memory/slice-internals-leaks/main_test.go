// ES: Pruebas unitarias de expresiones completas de slice, prevencion de fugas de capacidad y slices nil vs vacios.
// EN: Unit tests for full slice expressions, capacity-leak prevention, and nil versus empty slices.
package main

import "testing"

// ES: TestFullSliceExpressionPreventsOverwrite demuestra la corrupcion por capacidad compartida y su solucion.
// EN: TestFullSliceExpressionPreventsOverwrite demonstrates shared-capacity corruption and its fix.
func TestFullSliceExpressionPreventsOverwrite(t *testing.T) {
	// ES: Sin tercer indice, append sobre el subslice pisa el tercer elemento del slice padre.
	// EN: Without a third index, appending to the subslice overwrites the parent slice's third element.
	corruptedParent := []int{10, 20, 30, 40}
	_ = appendOnSubsliceBad(corruptedParent, 99)
	if corruptedParent[2] != 99 {
		t.Fatalf("expected parent[2] to be overwritten to 99, got %v", corruptedParent)
	}

	// ES: Con parent[:2:2], el padre conserva su valor original y el derivado recibe su propio buffer.
	// EN: With parent[:2:2], the parent keeps its original value and the derived slice gets its own buffer.
	safeParent := []int{10, 20, 30, 40}
	derived := appendOnSubsliceSafe(safeParent, 99)
	if safeParent[2] != 30 {
		t.Fatalf("safeParent was mutated: %v", safeParent)
	}
	if len(derived) != 3 || derived[2] != 99 {
		t.Fatalf("derived = %v, want [10 20 99]", derived)
	}
}

// ES: TestExtractHeaderDetachedDropsExcessCapacity verifica que la cabecera no retenga el buffer de 64 KiB.
// EN: TestExtractHeaderDetachedDropsExcessCapacity verifies that the header does not retain the 64 KiB buffer.
func TestExtractHeaderDetachedDropsExcessCapacity(t *testing.T) {
	// ES: Copiamos un prefijo sobre un paquete de 64 KiB y comprobamos que el resultado tenga cap == 4.
	// EN: Copy a prefix into a 64 KiB packet and verify that the extracted header has cap == 4.
	largePacket := make([]byte, 1<<16)
	copy(largePacket, []byte("GO12payload"))
	header := extractHeaderDetached(largePacket)
	if string(header) != "GO12" || cap(header) != 4 {
		t.Fatalf("header=%q cap=%d, want %q with cap=4", header, cap(header), "GO12")
	}
}

// ES: TestShrinkPointerSliceSafeZerosTrailingPointers comprueba que los punteros descartados queden en nil.
// EN: TestShrinkPointerSliceSafeZerosTrailingPointers verifies that discarded pointers are zeroed to nil.
func TestShrinkPointerSliceSafeZerosTrailingPointers(t *testing.T) {
	backing := []*SessionPayload{
		{ID: "s1", Data: make([]byte, 1024)},
		{ID: "s2", Data: make([]byte, 1024)},
		{ID: "s3", Data: make([]byte, 1024)},
	}
	trimmed := shrinkPointerSliceSafe(backing, 1)
	if len(trimmed) != 1 || trimmed[0].ID != "s1" {
		t.Fatalf("trimmed = %+v, want length 1 with s1", trimmed)
	}
	// ES: Inspeccionamos el array original backing para confirmar que los indices 1 y 2 quedaron en nil.
	// EN: Inspect the original backing array to confirm that indices 1 and 2 were set to nil.
	if backing[1] != nil || backing[2] != nil {
		t.Fatalf("trailing pointers still retained in backing array: %v, %v", backing[1], backing[2])
	}
}

// ES: TestNilVsEmptySliceJSON verifica el comportamiento de len() y la diferencia al serializar a JSON.
// EN: TestNilVsEmptySliceJSON verifies len() behavior and the difference when serializing to JSON.
func TestNilVsEmptySliceJSON(t *testing.T) {
	// ES: Tanto un slice nil como uno vacio tienen longitud cero en Go.
	// EN: Both a nil slice and an empty slice report length zero in Go.
	var nilSlice []int
	emptySlice := []int{}
	if len(nilSlice) != 0 || len(emptySlice) != 0 {
		t.Fatal("both nil and empty slices must have len == 0")
	}

	// ES: Sin embargo, encoding/json distingue nil ("null") de un slice vacio inicializado ("[]").
	// EN: However, encoding/json distinguishes nil ("null") from an initialized empty slice ("[]").
	gotNil, err := encodeIDsJSON(nilSlice)
	if err != nil || gotNil != "null" {
		t.Fatalf("nil slice JSON = %q (%v), want \"null\"", gotNil, err)
	}
	gotEmpty, err := encodeIDsJSON(emptySlice)
	if err != nil || gotEmpty != "[]" {
		t.Fatalf("empty slice JSON = %q (%v), want \"[]\"", gotEmpty, err)
	}
}
