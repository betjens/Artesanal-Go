package main

import (
	"errors"
	"testing"
)

// TestNextDistributesEndpoints comprueba que las consultas alternan entre servicios.
func TestNextDistributesEndpoints(t *testing.T) {
	var registry Registry
	if err := registry.Register("service-a"); err != nil {
		t.Fatal(err)
	}
	if err := registry.Register("service-b"); err != nil {
		t.Fatal(err)
	}

	for _, want := range []string{"service-a", "service-b", "service-a"} {
		if got, found := registry.Next(); !found || got != want {
			t.Fatalf("Next() = (%q, %t), want (%q, true)", got, found, want)
		}
	}
}

// TestRemoveAndDuplicateRegister comprueba que quitar y registrar no duplica destinos.
func TestRemoveAndDuplicateRegister(t *testing.T) {
	var registry Registry
	_ = registry.Register("service-a")
	_ = registry.Register("service-a")
	registry.Remove("service-a")
	if _, found := registry.Next(); found {
		t.Fatal("registry returned an endpoint after removal")
	}
}

// TestRemovePreservesRoundRobinPosition comprueba el siguiente destino tras quitar uno anterior.
func TestRemovePreservesRoundRobinPosition(t *testing.T) {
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

// TestRegisterRejectsEmptyEndpoint comprueba que no se agrega una direccion vacia.
func TestRegisterRejectsEmptyEndpoint(t *testing.T) {
	var registry Registry
	if err := registry.Register(""); !errors.Is(err, errEmptyEndpoint) {
		t.Fatalf("Register error = %v, want %v", err, errEmptyEndpoint)
	}
}
