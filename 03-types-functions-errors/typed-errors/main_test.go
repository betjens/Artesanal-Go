// ES: Pruebas unitarias de errors.Is, errors.As, errors.Join y captura de errores en Close diferido.
// EN: Unit tests for errors.Is, errors.As, errors.Join, and deferred Close error capture.
package main

import (
	"bytes"
	"errors"
	"testing"
)

// ES: TestNewAgeAndValidationError verifica errors.Is con centinela y errors.As con tipo estructurado.
// EN: TestNewAgeAndValidationError verifies errors.Is against a sentinel and errors.As against a structured type.
func TestNewAgeAndValidationError(t *testing.T) {
	// ES: Comprobamos primero una edad valida que alcanza la mayoria de edad.
	// EN: First verify a valid age that meets the adulthood threshold.
	age, err := NewAge(18)
	if err != nil || !age.IsAdult() {
		t.Fatalf("NewAge(18) = (%d, %v), adult=%t", age, err, age.IsAdult())
	}

	// ES: Luego forzamos una edad negativa e inspeccionamos tanto el centinela como ValidationError.
	// EN: Next force a negative age and inspect both the sentinel error and ValidationError.
	_, err = NewAge(-1)
	if !errors.Is(err, ErrInvalidAge) {
		t.Fatalf("errors.Is(%v, ErrInvalidAge) = false, want true", err)
	}
	var valErr *ValidationError
	if !errors.As(err, &valErr) || valErr.Field != "age" {
		t.Fatalf("errors.As extracted %+v, want Field=\"age\"", valErr)
	}
}

// ES: TestNewProfileJoinsMultipleValidationErrors verifica la union de multiples errores con errors.Join.
// EN: TestNewProfileJoinsMultipleValidationErrors verifies multi-error wrapping via errors.Join.
func TestNewProfileJoinsMultipleValidationErrors(t *testing.T) {
	_, err := NewProfile("   ", 200)
	if err == nil {
		t.Fatal("NewProfile succeeded on invalid name and age")
	}
	if !errors.Is(err, ErrEmptyName) || !errors.Is(err, ErrInvalidAge) {
		t.Fatalf("joined error %v did not match both ErrEmptyName and ErrInvalidAge", err)
	}
}

// ES: failingWriteCloser simula un destino cuya escritura en memoria funciona pero falla al cerrar.
// EN: failingWriteCloser simulates a sink whose in-memory write succeeds but fails upon Close.
type failingWriteCloser struct {
	bytes.Buffer
	// ES: closeErr define el error artificial devuelto al invocar Close.
	// EN: closeErr defines the synthetic error returned when Close is invoked.
	closeErr error
}

// ES: Close devuelve el error simulado configurado en failingWriteCloser.
// EN: Close returns the simulated error configured on failingWriteCloser.
func (f *failingWriteCloser) Close() error { return f.closeErr }

// ES: TestExportProfileCapturesDeferredCloseError comprueba que un fallo en Close no se pierda.
// EN: TestExportProfileCapturesDeferredCloseError verifies that a deferred Close failure is not lost.
func TestExportProfileCapturesDeferredCloseError(t *testing.T) {
	// ES: Inyectamos un error de cierre y confirmamos que exportProfile lo propague envuelto.
	// EN: Inject a close failure and confirm that exportProfile propagates it wrapped.
	errDisk := errors.New("flush failed")
	sink := &failingWriteCloser{closeErr: errDisk}
	err := exportProfile(sink, Profile{Name: "Ada", Age: 30})
	if !errors.Is(err, errDisk) {
		t.Fatalf("exportProfile error = %v, want wrapped %v", err, errDisk)
	}
}
