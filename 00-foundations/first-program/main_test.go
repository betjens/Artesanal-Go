// ES: Pruebas del primer programa ejecutable en Go.
// EN: Tests for the first executable Go program.
package main

import "testing"

// ES: TestGreeting verifica el mensaje producido por la funcion greeting.
// EN: TestGreeting verifies the message produced by the greeting function.
func TestGreeting(t *testing.T) {
	if got := greeting(); got != "Hola, Go" {
		t.Fatalf("greeting() = %q, want %q", got, "Hola, Go")
	}
}
