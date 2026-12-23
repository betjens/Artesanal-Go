// ES: Pruebas unitarias de registro idempotente, baja segura y balanceo round-robin en Registry.
// EN: Unit tests for idempotent registration, safe removal, and round-robin balancing in Registry.
package main

import (
	"errors"
	"testing"
)

// ES: TestNextDistributesEndpoints comprueba que las consultas alternan circularmente entre los servicios registrados.
// EN: TestNextDistributesEndpoints verifies that lookups alternate circularly across registered services.
func TestNextDistributesEndpoints(t *testing.T) {
	var registry Registry
	if err := registry.Register("service-a"); err != nil {
		t.Fatal(err)
	}
	if err := registry.Register("service-b"); err != nil {
		t.Fatal(err)
	}

	// ES: Verificamos la secuencia a -> b -> a en tres llamadas consecutivas.
	// EN: Verify the a -> b -> a sequence across three consecutive calls.
	for _, want := range []string{"service-a", "service-b", "service-a"} {
		if got, found := registry.Next(); !found || got != want {
			t.Fatalf("Next() = (%q, %t), want (%q, true)", got, found, want)
		}
	}
}

// ES: TestRemoveAndDuplicateRegister comprueba que registrar dos veces el mismo destino no deja entradas residuales al borrarlo.
// EN: TestRemoveAndDuplicateRegister verifies that registering the same target twice leaves no residual entry upon removal.
func TestRemoveAndDuplicateRegister(t *testing.T) {
	// ES: Registramos service-a por duplicado, lo eliminamos una vez y comprobamos que el registro quede vacio.
	// EN: Register service-a twice, remove it once, and confirm the registry becomes empty.
	var registry Registry
	_ = registry.Register("service-a")
	_ = registry.Register("service-a")
	registry.Remove("service-a")
	if _, found := registry.Next(); found {
		t.Fatal("registry returned an endpoint after removal")
	}
}

// ES: TestRemovePreservesRoundRobinPosition comprueba que eliminar un elemento previo al cursor no salta el siguiente turno.
// EN: TestRemovePreservesRoundRobinPosition verifies that removing an item before the cursor does not skip the next turn.
func TestRemovePreservesRoundRobinPosition(t *testing.T) {
	// ES: Registramos tres servicios, consumimos los dos primeros y quitamos service-a antes del turno de service-c.
	// EN: Register three services, consume the first two, and remove service-a right before service-c's turn.
	var registry Registry
	for _, endpoint := range []string{"service-a", "service-b", "service-c"} {
		if err := registry.Register(endpoint); err != nil {
			t.Fatal(err)
		}
	}
	_, _ = registry.Next()
	_, _ = registry.Next()
	registry.Remove("service-a")
	if got, found := registry.Next(); !found || got != "service-c" {
		t.Fatalf("Next() after removal = (%q, %t), want (service-c, true)", got, found)
	}
}

// ES: TestRegisterRejectsEmptyEndpoint comprueba que una cadena vacia se rechaza con errEmptyEndpoint.
// EN: TestRegisterRejectsEmptyEndpoint verifies that an empty string is rejected with errEmptyEndpoint.
func TestRegisterRejectsEmptyEndpoint(t *testing.T) {
	var registry Registry
	if err := registry.Register(""); !errors.Is(err, errEmptyEndpoint) {
		t.Fatalf("Register error = %v, want %v", err, errEmptyEndpoint)
	}
}
