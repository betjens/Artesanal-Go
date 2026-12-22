package main

import (
	"bytes"
	"errors"
	"testing"
)

// TestNewAgeAndValidationError verifica errors.Is (centinela) y errors.As (tipo estructurado).
func TestNewAgeAndValidationError(t *testing.T) {
	age, err := NewAge(18)
	if err != nil || !age.IsAdult() {
		t.Fatalf("NewAge(18) = (%d, %v), adult=%t", age, err, age.IsAdult())
	}

	_, err = NewAge(-1)
	if !errors.Is(err, ErrInvalidAge) {
		t.Fatalf("errors.Is(%v, ErrInvalidAge) = false, want true", err)
	}
	var valErr *ValidationError
	if !errors.As(err, &valErr) || valErr.Field != "age" {
		t.Fatalf("errors.As extracted %+v, want Field=\"age\"", valErr)
	}
}

// TestNewProfileJoinsMultipleValidationErrors verifica envoltorio multiple con errors.Join.
func TestNewProfileJoinsMultipleValidationErrors(t *testing.T) {
	_, err := NewProfile("   ", 200)
	if err == nil {
		t.Fatal("NewProfile succeeded on invalid name and age")
	}
	if !errors.Is(err, ErrEmptyName) || !errors.Is(err, ErrInvalidAge) {
		t.Fatalf("joined error %v did not match both ErrEmptyName and ErrInvalidAge", err)
	}
}

type failingWriteCloser struct {
	bytes.Buffer
	closeErr error
}

func (f *failingWriteCloser) Close() error { return f.closeErr }

// TestExportProfileCapturesDeferredCloseError comprueba que un fallo en Close no se pierda.
func TestExportProfileCapturesDeferredCloseError(t *testing.T) {
	errDisk := errors.New("flush failed")
	sink := &failingWriteCloser{closeErr: errDisk}
	err := exportProfile(sink, Profile{Name: "Ada", Age: 30})
	if !errors.Is(err, errDisk) {
		t.Fatalf("exportProfile error = %v, want wrapped %v", err, errDisk)
	}
}
