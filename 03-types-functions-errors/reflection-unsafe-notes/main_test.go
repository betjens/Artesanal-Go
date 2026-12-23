// ES: Pruebas unitarias de ahorro por alineacion de campos en structs y validacion defensiva con reflect.
// EN: Unit tests for struct field alignment savings and defensive validation using reflect.
package main

import (
	"testing"
	"unsafe"
)

// ES: TestStructAlignmentSavesMemory comprueba que ordenar campos reduce padding sin aritmetica de punteros.
// EN: TestStructAlignmentSavesMemory verifies that ordering fields reduces padding without pointer arithmetic.
func TestStructAlignmentSavesMemory(t *testing.T) {
	padded, compact := recordSizes()
	if compact >= padded {
		t.Fatalf("expected compact (%dB) < padded (%dB)", compact, padded)
	}
	if unsafe.Sizeof(int64(0)) == 8 && (padded != 24 || compact != 16) {
		t.Fatalf("on 64-bit word size got padded=%d compact=%d, want 24 and 16", padded, compact)
	}
}

// ES: TestValidateRequiredTagsInspectsStructAndRejectsInvalidKinds comprueba reflect con guardas de Kind.
// EN: TestValidateRequiredTagsInspectsStructAndRejectsInvalidKinds verifies reflect inspection with Kind guards.
func TestValidateRequiredTagsInspectsStructAndRejectsInvalidKinds(t *testing.T) {
	// ES: Un campo requerido con solo espacios debe reportarse como faltante.
	// EN: A required field containing only whitespace must be reported as missing.
	missing, err := validateRequiredTags(CommandInput{Action: "build", Target: "  "})
	if err != nil || len(missing) != 1 || missing[0] != "Target" {
		t.Fatalf("missing=%v err=%v, want [Target]", missing, err)
	}

	// ES: Tambien debe aceptar un puntero valido a struct cuando todos los requeridos estan presentes.
	// EN: It must also accept a valid struct pointer when all required fields are populated.
	okMissing, err := validateRequiredTags(&CommandInput{Action: "build", Target: "api"})
	if err != nil || len(okMissing) != 0 {
		t.Fatalf("valid pointer missing=%v err=%v, want empty", okMissing, err)
	}

	// ES: Punteros nil y valores primitivos deben fallar sin provocar panic en reflect.
	// EN: Nil pointers and primitive values must return an error without panicking in reflect.
	var nilInput *CommandInput
	if _, err := validateRequiredTags(nilInput); err == nil {
		t.Fatal("expected error for nil pointer")
	}
	if _, err := validateRequiredTags(42); err == nil {
		t.Fatal("expected error for non-struct input")
	}
}
