// ES: Manejo correcto de strings, runas Unicode, codificacion UTF-8, sufijos y clonacion de memoria.
// EN: Proper handling of strings, Unicode runes, UTF-8 encoding, suffixes, and memory cloning.
package main

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// ES: textStats devuelve longitud en bytes UTF-8 y cantidad real de puntos de codigo Unicode (runas).
// EN: textStats returns UTF-8 byte length and the actual count of Unicode code points (runes).
func textStats(text string) (bytes int, runes int) {
	return len(text), utf8.RuneCountInString(text)
}

// ES: firstRunes extrae los primeros limit caracteres Unicode sin partir secuencias multibyte UTF-8.
// EN: firstRunes extracts the first limit Unicode characters without splitting multibyte UTF-8 sequences.
func firstRunes(text string, limit int) string {
	// ES: Si el limite no es positivo devolvemos de inmediato la cadena vacia.
	// EN: If the limit is non-positive, immediately return the empty string.
	if limit <= 0 {
		return ""
	}

	// ES: Iteramos con range sobre el string para avanzar por fronteras validas de runa UTF-8.
	// EN: Iterate with range over the string to advance along valid UTF-8 rune boundaries.
	count := 0
	for byteIndex := range text {
		if count == limit {
			return text[:byteIndex]
		}
		count++
	}
	return text
}

// ES: stripExtensionBad usa TrimRight (conjunto de caracteres), eliminando letras adicionales del nombre.
// EN: stripExtensionBad uses TrimRight (cutset of characters), stripping extra letters from the filename.
func stripExtensionBad(filename, ext string) string {
	return strings.TrimRight(filename, ext)
}

// ES: stripExtension usa TrimSuffix (sufijo exacto) para remover unicamente la extension final.
// EN: stripExtension uses TrimSuffix (exact suffix) to remove only the trailing extension.
func stripExtension(filename, ext string) string {
	return strings.TrimSuffix(filename, ext)
}

// ES: extractPrefixDetached clona el prefijo para no retener en memoria el buffer de un string enorme.
// EN: extractPrefixDetached clones the prefix so the backing buffer of a large string is not retained in memory.
func extractPrefixDetached(largePayload string, maxRunes int) string {
	return strings.Clone(firstRunes(largePayload, maxRunes))
}

// ES: main muestra metricas de bytes frente a runas, recorte UTF-8 seguro y remocion exacta de sufijo.
// EN: main displays byte-versus-rune metrics, safe UTF-8 truncation, and exact suffix removal.
func main() {
	sample := "Café ☕"
	byteLen, runeLen := textStats(sample)
	fmt.Printf("sample=%q bytes=%d runes=%d prefix=%q file=%q\n",
		sample, byteLen, runeLen, extractPrefixDetached(sample, 4), stripExtension("catalogo.go", ".go"))
}
