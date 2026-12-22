package main

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// textStats devuelve longitud en bytes UTF-8 y cantidad real de puntos de codigo Unicode (runas).
func textStats(text string) (bytes int, runes int) {
	return len(text), utf8.RuneCountInString(text)
}

// firstRunes extrae los primeros limit caracteres Unicode sin partir secuencias multibyte UTF-8.
func firstRunes(text string, limit int) string {
	if limit <= 0 {
		return ""
	}
	count := 0
	for byteIndex := range text {
		if count == limit {
			return text[:byteIndex]
		}
		count++
	}
	return text
}

// stripExtensionBad usa TrimRight (conjunto de caracteres), eliminando letras adicionales del nombre.
func stripExtensionBad(filename, ext string) string {
	return strings.TrimRight(filename, ext)
}

// stripExtension usa TrimSuffix (sufijo exacto) para remover unicamente la extension final.
func stripExtension(filename, ext string) string {
	return strings.TrimSuffix(filename, ext)
}

// extractPrefixDetached clona el prefijo para no retener en memoria el buffer de un string enorme.
func extractPrefixDetached(largePayload string, maxRunes int) string {
	return strings.Clone(firstRunes(largePayload, maxRunes))
}

func main() {
	sample := "Café ☕"
	byteLen, runeLen := textStats(sample)
	fmt.Printf("sample=%q bytes=%d runes=%d prefix=%q file=%q\n",
		sample, byteLen, runeLen, extractPrefixDetached(sample, 4), stripExtension("catalogo.go", ".go"))
}
