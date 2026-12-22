package main

import (
	"testing"
	"unsafe"
)

// TestStructAlignmentSavesMemory comprueba que ordenar campos reduce padding sin punteros inseguros.
func TestStructAlignmentSavesMemory(t *testing.T) {
	padded, compact := recordSizes()
	if compact >= padded {
		t.Fatalf("expected compact (%dB) < padded (%dB)", compact, padded)
	}
	if unsafe.Sizeof(int64(0)) == 8 && (padded != 24 || compact != 16) {
		t.Fatalf("on 64-bit word size got padded=%d compact=%d, want 24 and 16", padded, compact)
	}
}

// TestValidateRequiredTagsInspectsStructAndRejectsInvalidKinds comprueba reflect con guardas de Kind.
func TestValidateRequiredTagsInspectsStructAndRejectsInvalidKinds(t *testing.T) {
	missing, err := validateRequiredTags(CommandInput{Action: "build", Target: "  "})
	if err != nil || len(missing) != 1 || missing[0] != "Target" {
		t.Fatalf("missing=%v err=%v, want [Target]", missing, err)
	}

	okMissing, err := validateRequiredTags(&CommandInput{Action: "build", Target: "api"})
	if err != nil || len(okMissing) != 0 {
		t.Fatalf("valid pointer missing=%v err=%v, want empty", okMissing, err)
	}

	var nilInput *CommandInput
	if _, err := validateRequiredTags(nilInput); err == nil {
		t.Fatal("expected error for nil pointer")
	}
	if _, err := validateRequiredTags(42); err == nil {
		t.Fatal("expected error for non-struct input")
	}
}
