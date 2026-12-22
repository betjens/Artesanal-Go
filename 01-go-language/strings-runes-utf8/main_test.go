package main

import (
	"testing"
	"unicode/utf8"
)

// TestTextStatsBytesVsRunes comprueba la diferencia entre bytes UTF-8 y runas Unicode.
func TestTextStatsBytesVsRunes(t *testing.T) {
	// 'é' ocupa 2 bytes en UTF-8 y '☕' ocupa 3 bytes.
	byteLen, runeLen := textStats("Café ☕")
	if byteLen != 9 || runeLen != 6 {
		t.Fatalf("textStats = (%d bytes, %d runes), want (9, 6)", byteLen, runeLen)
	}
}

// TestFirstRunesPreservesValidUTF8 demuestra por que cortar por bytes `s[:n]` puede corromper UTF-8.
func TestFirstRunesPreservesValidUTF8(t *testing.T) {
	word := "piñata" // 'ñ' ocupa los indices de byte 2 y 3.
	rawByteSlice := word[:3]
	if utf8.ValidString(rawByteSlice) {
		t.Fatalf("expected raw byte slice %q to split multibyte rune", rawByteSlice)
	}

	safe := extractPrefixDetached(word, 3)
	if safe != "piñ" || !utf8.ValidString(safe) {
		t.Fatalf("extractPrefixDetached = %q, want valid UTF-8 %q", safe, "piñ")
	}
}

// TestTrimRightVsTrimSuffix demuestra el error clasico #39 de 100 Go Mistakes.
func TestTrimRightVsTrimSuffix(t *testing.T) {
	// "catalogo.go": antes de ".go" hay otra 'o', que pertenece al conjunto {'.', 'g', 'o'}.
	if got := stripExtensionBad("catalogo.go", ".go"); got != "catal" {
		t.Fatalf("stripExtensionBad = %q, want %q demonstrating TrimRight pitfall", got, "catal")
	}
	if got := stripExtension("catalogo.go", ".go"); got != "catalogo" {
		t.Fatalf("stripExtension = %q, want %q", got, "catalogo")
	}
}
