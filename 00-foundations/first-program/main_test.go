package main

import "testing"

// TestGreeting verifica el mensaje producido por el primer programa ejecutable.
func TestGreeting(t *testing.T) {
	if got := greeting(); got != "Hola, Go" {
		t.Fatalf("greeting() = %q, want %q", got, "Hola, Go")
	}
}
