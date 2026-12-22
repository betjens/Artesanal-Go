package main

import (
	"encoding/json"
	"fmt"
)

// appendOnSubsliceBad toma parent[:2] conservando la capacidad restante del padre,
// por lo que append sobrescribe parent[2] accidentalmente.
func appendOnSubsliceBad(parent []int, extra int) []int {
	sub := parent[:2]
	return append(sub, extra)
}

// appendOnSubsliceSafe limita la capacidad con una expresion completa `parent[:2:2]`,
// forzando a append a alojar un nuevo array sin tocar `parent`.
func appendOnSubsliceSafe(parent []int, extra int) []int {
	sub := parent[:2:2]
	return append(sub, extra)
}

// extractHeaderDetached copia solo los 4 bytes necesarios para que el GC pueda liberar `packet`.
func extractHeaderDetached(packet []byte) []byte {
	if len(packet) < 4 {
		out := make([]byte, len(packet))
		copy(out, packet)
		return out
	}
	header := make([]byte, 4)
	copy(header, packet[:4])
	return header
}

// SessionPayload representa un objeto en heap referenciado desde un slice de punteros.
type SessionPayload struct {
	ID   string
	Data []byte
}

// shrinkPointerSliceSafe limpia con `clear` las referencias descartadas en el array subyacente
// para que el Garbage Collector pueda recolectar esos objetos inmediatamente.
func shrinkPointerSliceSafe(items []*SessionPayload, keep int) []*SessionPayload {
	if keep < 0 {
		keep = 0
	}
	if keep >= len(items) {
		return items
	}
	clear(items[keep:])
	return items[:keep]
}

// encodeIDsJSON muestra la diferencia observable en JSON entre un slice nil (`null`) y uno vacio (`[]`).
func encodeIDsJSON(ids []int) (string, error) {
	raw, err := json.Marshal(ids)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

func main() {
	base := []int{10, 20, 30, 40}
	branched := appendOnSubsliceSafe(base, 99)
	nilJSON, _ := encodeIDsJSON(nil)
	emptyJSON, _ := encodeIDsJSON([]int{})
	fmt.Printf("base=%v branched=%v nilJSON=%s emptyJSON=%s\n", base, branched, nilJSON, emptyJSON)
}
