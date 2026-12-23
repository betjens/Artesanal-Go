// ES: Pruebas unitarias de conteo UTF-8, corte seguro por runas y diferencia entre TrimRight y TrimSuffix.
// EN: Unit tests for UTF-8 counting, safe rune slicing, and TrimRight versus TrimSuffix behavior.
package main

import (
	"testing"
	"unicode/utf8"
)

// ES: TestTextStatsBytesVsRunes comprueba la diferencia entre bytes UTF-8 y runas Unicode.
// EN: TestTextStatsBytesVsRunes verifies the difference between UTF-8 bytes and Unicode runes.
func TestTextStatsBytesVsRunes(t *testing.T) {
	// ES: 'é' ocupa 2 bytes en UTF-8 y '☕' ocupa 3 bytes, sumando 9 bytes para 6 runas.
	// EN: 'é' takes 2 bytes in UTF-8 and '☕' takes 3 bytes, totaling 9 bytes for 6 runes.
	byteLen, runeLen := textStats("Café ☕")
	if byteLen != 9 || runeLen != 6 {
		t.Fatalf("textStats = (%d bytes, %d runes), want (9, 6)", byteLen, runeLen)
	}
}

// ES: TestFirstRunesPreservesValidUTF8 demuestra por que cortar por bytes s[:n] puede corromper UTF-8.
// EN: TestFirstRunesPreservesValidUTF8 demonstrates why raw byte slicing s[:n] can corrupt UTF-8.
func TestFirstRunesPreservesValidUTF8(t *testing.T) {
	// ES: En "piñata", la letra 'ñ' ocupa los indices de byte 2 y 3; cortar en 3 rompe la secuencia UTF-8.
	// EN: In "piñata", the letter 'ñ' spans byte indices 2 and 3; slicing at 3 breaks the UTF-8 sequence.
	word := "piñata"
	rawByteSlice := word[:3]
	if utf8.ValidString(rawByteSlice) {
		t.Fatalf("expected raw byte slice %q to split multibyte rune", rawByteSlice)
	}

	// ES: Verificamos que extractPrefixDetached corte por runas completas conservando UTF-8 valido.
	// EN: Verify that extractPrefixDetached slices on full rune boundaries preserving valid UTF-8.
	safe := extractPrefixDetached(word, 3)
	if safe != "piñ" || !utf8.ValidString(safe) {
		t.Fatalf("extractPrefixDetached = %q, want valid UTF-8 %q", safe, "piñ")
	}
}

// ES: TestTrimRightVsTrimSuffix demuestra la trampa clasica de usar un conjunto de corte en vez de sufijo.
// EN: TestTrimRightVsTrimSuffix demonstrates the classic pitfall of using a cutset instead of an exact suffix.
func TestTrimRightVsTrimSuffix(t *testing.T) {
	// ES: En "catalogo.go", antes de ".go" hay otra 'o' que pertenece al conjunto {'.', 'g', 'o'}.
	// EN: In "catalogo.go", right before ".go" there is another 'o' belonging to the cutset {'.', 'g', 'o'}.
	if got := stripExtensionBad("catalogo.go", ".go"); got != "catal" {
		t.Fatalf("stripExtensionBad = %q, want %q demonstrating TrimRight pitfall", got, "catal")
	}
	if got := stripExtension("catalogo.go", ".go"); got != "catalogo" {
		t.Fatalf("stripExtension = %q, want %q", got, "catalogo")
	}
}
