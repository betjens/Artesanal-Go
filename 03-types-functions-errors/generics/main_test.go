package main

import "testing"

// TestSumNumbersSupportsPrimitiveAndDefinedTypes comprueba inferencia de tipos y aproximacion `~`.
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

// TestFilterPreservesTypeAndHandlesEmpty verifica el algoritmo generico sobre tipos arbitrarios.
func TestFilterPreservesTypeAndHandlesEmpty(t *testing.T) {
	evens := Filter([]int{1, 2, 3, 4, 5}, func(n int) bool { return n%2 == 0 })
	if len(evens) != 2 || evens[0] != 2 || evens[1] != 4 {
		t.Fatalf("Filter evens = %v, want [2 4]", evens)
	}
	empty := Filter([]string{"go"}, func(s string) bool { return len(s) > 5 })
	if len(empty) != 0 {
		t.Fatalf("Filter empty = %v, want []", empty)
	}
}

// TestGenericSetDeduplicatesComparableElements comprueba Set[T comparable].
func TestGenericSetDeduplicatesComparableElements(t *testing.T) {
	set := NewSet("http", "grpc", "http")
	if set.Len() != 2 || !set.Contains("grpc") || set.Contains("websocket") {
		t.Fatalf("unexpected Set state: len=%d", set.Len())
	}
	set.Add("websocket")
	if set.Len() != 3 || !set.Contains("websocket") {
		t.Fatal("Set.Add did not insert new element")
	}
}
