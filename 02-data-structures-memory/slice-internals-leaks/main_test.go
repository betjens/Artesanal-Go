package main

import "testing"

// TestFullSliceExpressionPreventsOverwrite demuestra la corrupcion por capacidad compartida y su solucion.
func TestFullSliceExpressionPreventsOverwrite(t *testing.T) {
	corruptedParent := []int{10, 20, 30, 40}
	_ = appendOnSubsliceBad(corruptedParent, 99)
	if corruptedParent[2] != 99 {
		t.Fatalf("expected parent[2] to be overwritten to 99, got %v", corruptedParent)
	}

	safeParent := []int{10, 20, 30, 40}
	derived := appendOnSubsliceSafe(safeParent, 99)
	if safeParent[2] != 30 {
		t.Fatalf("safeParent was mutated: %v", safeParent)
	}
	if len(derived) != 3 || derived[2] != 99 {
		t.Fatalf("derived = %v, want [10 20 99]", derived)
	}
}

// TestExtractHeaderDetachedDropsExcessCapacity verifica que el header no retenga la capacidad del buffer grande.
func TestExtractHeaderDetachedDropsExcessCapacity(t *testing.T) {
	largePacket := make([]byte, 1<<16)
	copy(largePacket, []byte("GO12payload"))
	header := extractHeaderDetached(largePacket)
	if string(header) != "GO12" || cap(header) != 4 {
		t.Fatalf("header=%q cap=%d, want %q with cap=4", header, cap(header), "GO12")
	}
}

// TestShrinkPointerSliceSafeZerosTrailingPointers comprueba que los punteros descartados quedan en nil.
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
	// Inspeccionamos el array original `backing` para confirmar que indices 1 y 2 quedaron en nil.
	if backing[1] != nil || backing[2] != nil {
		t.Fatalf("trailing pointers still retained in backing array: %v, %v", backing[1], backing[2])
	}
}

// TestNilVsEmptySliceJSON verifica comportamiento de len() y serializacion JSON.
func TestNilVsEmptySliceJSON(t *testing.T) {
	var nilSlice []int
	emptySlice := []int{}
	if len(nilSlice) != 0 || len(emptySlice) != 0 {
		t.Fatal("both nil and empty slices must have len == 0")
	}
	gotNil, err := encodeIDsJSON(nilSlice)
	if err != nil || gotNil != "null" {
		t.Fatalf("nil slice JSON = %q (%v), want \"null\"", gotNil, err)
	}
	gotEmpty, err := encodeIDsJSON(emptySlice)
	if err != nil || gotEmpty != "[]" {
		t.Fatalf("empty slice JSON = %q (%v), want \"[]\"", gotEmpty, err)
	}
}
