// ES: Internals de slices y prevencion de fugas de memoria: capacidad compartida, copia desacoplada y clear.
// EN: Slice internals and memory-leak prevention: shared capacity, detached copying, and clear.
package main

import (
	"encoding/json"
	"fmt"
)

// ES: appendOnSubsliceBad toma parent[:2] conservando la capacidad del padre y sobrescribe parent[2] al hacer append.
// EN: appendOnSubsliceBad takes parent[:2] retaining the parent's capacity and overwrites parent[2] on append.
func appendOnSubsliceBad(parent []int, extra int) []int {
	sub := parent[:2]
	return append(sub, extra)
}

// ES: appendOnSubsliceSafe limita la capacidad con parent[:2:2] forzando a append a alojar un nuevo array.
// EN: appendOnSubsliceSafe caps capacity with parent[:2:2], forcing append to allocate a new backing array.
func appendOnSubsliceSafe(parent []int, extra int) []int {
	sub := parent[:2:2]
	return append(sub, extra)
}

// ES: extractHeaderDetached copia solo los 4 bytes necesarios para que el GC pueda liberar el buffer grande packet.
// EN: extractHeaderDetached copies only the needed 4 bytes so the GC can reclaim the large packet buffer.
func extractHeaderDetached(packet []byte) []byte {
	// ES: Si el paquete tiene menos de 4 bytes clonamos unicamente los bytes disponibles.
	// EN: If the packet has fewer than 4 bytes, clone only the available bytes.
	if len(packet) < 4 {
		out := make([]byte, len(packet))
		copy(out, packet)
		return out
	}

	// ES: Alojamos un slice independiente de capacidad exacta 4 y copiamos la cabecera.
	// EN: Allocate an independent slice of exact capacity 4 and copy the header bytes.
	header := make([]byte, 4)
	copy(header, packet[:4])
	return header
}

// ES: SessionPayload representa un objeto en heap referenciado desde un slice de punteros.
// EN: SessionPayload represents a heap object referenced from a slice of pointers.
type SessionPayload struct {
	// ES: ID identifica de manera unica la sesion almacenada.
	// EN: ID uniquely identifies the stored session.
	ID string
	// ES: Data simula un bloque de memoria pesado asociado a la sesion.
	// EN: Data simulates a heavy memory block associated with the session.
	Data []byte
}

// ES: shrinkPointerSliceSafe limpia con clear las referencias descartadas para que el GC recolecte esos objetos.
// EN: shrinkPointerSliceSafe zeroes discarded references with clear so the GC can collect those objects.
func shrinkPointerSliceSafe(items []*SessionPayload, keep int) []*SessionPayload {
	// ES: Normalizamos limites invalidos o recortes que no reducen la longitud actual.
	// EN: Normalize invalid bounds or trims that do not shrink the current length.
	if keep < 0 {
		keep = 0
	}
	if keep >= len(items) {
		return items
	}

	// ES: Ponemos en nil la cola del array subyacente antes de devolver el subslice recortado.
	// EN: Zero out the tail of the backing array to nil before returning the shortened subslice.
	clear(items[keep:])
	return items[:keep]
}

// ES: encodeIDsJSON muestra la diferencia observable en JSON entre un slice nil (null) y uno vacio ([]).
// EN: encodeIDsJSON shows the observable JSON difference between a nil slice (null) and an empty slice ([]).
func encodeIDsJSON(ids []int) (string, error) {
	raw, err := json.Marshal(ids)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

// ES: main compara subslices con capacidad acotada y la serializacion JSON de slices nil frente a vacios.
// EN: main compares capacity-capped subslices and JSON serialization of nil versus empty slices.
func main() {
	// ES: Derivamos un nuevo slice sin mutar base y codificamos ambas variantes de slice vacio.
	// EN: Derive a new slice without mutating base and encode both variants of an empty slice.
	base := []int{10, 20, 30, 40}
	branched := appendOnSubsliceSafe(base, 99)
	nilJSON, _ := encodeIDsJSON(nil)
	emptyJSON, _ := encodeIDsJSON([]int{})
	fmt.Printf("base=%v branched=%v nilJSON=%s emptyJSON=%s\n", base, branched, nilJSON, emptyJSON)
}
