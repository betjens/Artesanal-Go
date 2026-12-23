// ES: Pruebas unitarias de restricciones genericas, filtrado tipado y deduplicacion con Set[T comparable].
// EN: Unit tests for generic constraints, type-safe filtering, and deduplication with Set[T comparable].
package main

import "testing"

// ES: TestSumNumbersSupportsPrimitiveAndDefinedTypes comprueba inferencia de tipos y aproximacion ~.
// EN: TestSumNumbersSupportsPrimitiveAndDefinedTypes verifies type inference and ~ approximation.
func TestSumNumbersSupportsPrimitiveAndDefinedTypes(t *testing.T) {
	if got := SumNumbers([]int{1, 2, 3, 4}); got != 10 {
		t.Fatalf("SumNumbers([]int) = %d, want 10", got)
	}
	if got := SumNumbers([]Cents{100, 250}); got != Cents(350) {
		t.Fatalf("SumNumbers([]Cents) = %d, want 350", got)
	}
	if got := SumNumbers([]float64{1.5, 2.5}); got != 4.0 {
		t.Fatalf("SumNumbers([]float64) = %v, want 4.0", got)
	}
}

// ES: TestFilterPreservesTypeAndHandlesEmpty verifica el algoritmo generico sobre tipos arbitrarios.
// EN: TestFilterPreservesTypeAndHandlesEmpty verifies the generic filter over arbitrary element types.
func TestFilterPreservesTypeAndHandlesEmpty(t *testing.T) {
	// ES: Filtramos enteros pares y comprobamos que conserve orden y valores esperados.
	// EN: Filter even integers and verify that order and expected values are preserved.
	evens := Filter([]int{1, 2, 3, 4, 5}, func(n int) bool { return n%2 == 0 })
	if len(evens) != 2 || evens[0] != 2 || evens[1] != 4 {
		t.Fatalf("Filter evens = %v, want [2 4]", evens)
	}

	// ES: Cuando ningun elemento cumple el predicado debe devolverse un slice vacio.
	// EN: When no element matches the predicate, an empty slice must be returned.
	empty := Filter([]string{"go"}, func(s string) bool { return len(s) > 5 })
	if len(empty) != 0 {
		t.Fatalf("Filter empty = %v, want []", empty)
	}
}

// ES: TestGenericSetDeduplicatesComparableElements comprueba insercion y consulta en Set[T comparable].
// EN: TestGenericSetDeduplicatesComparableElements verifies insertion and lookup on Set[T comparable].
func TestGenericSetDeduplicatesComparableElements(t *testing.T) {
	// ES: Inicializamos el conjunto con duplicados y verificamos su cardinalidad inicial.
	// EN: Initialize the set with duplicates and verify its initial cardinality.
	set := NewSet("http", "grpc", "http")
	if set.Len() != 2 || !set.Contains("grpc") || set.Contains("websocket") {
		t.Fatalf("unexpected Set state: len=%d", set.Len())
	}

	// ES: Insertamos un nuevo protocolo y comprobamos que aumente la cardinalidad.
	// EN: Insert a new protocol and verify that cardinality increases.
	set.Add("websocket")
	if set.Len() != 3 || !set.Contains("websocket") {
		t.Fatal("Set.Add did not insert new element")
	}
}
