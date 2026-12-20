package main

import (
	"errors"
	"testing"
)

// TestNewAge verifica que un valor valido se convierte y conserva su comportamiento.
func TestNewAge(t *testing.T) {
	age, err := NewAge(20)
	if err != nil {
		t.Fatalf("NewAge(20) returned error: %v", err)
	}
	if !age.IsAdult() {
		t.Fatalf("age %d should be adult", age)
	}
}

// TestNewAgeRejectsInvalidValue comprueba que el error puede identificarse con errors.Is.
func TestNewAgeRejectsInvalidValue(t *testing.T) {
	if _, err := NewAge(-1); !errors.Is(err, ErrInvalidAge) {
		t.Fatalf("NewAge(-1) error = %v, want %v", err, ErrInvalidAge)
	}
}
