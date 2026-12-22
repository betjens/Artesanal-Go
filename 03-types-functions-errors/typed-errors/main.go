package main

import (
	"errors"
	"fmt"
	"io"
	"strings"
)

// Age es un tipo definido que representa una edad validada.
type Age int

var (
	// ErrInvalidAge identifica valores fuera del rango aceptado por NewAge.
	ErrInvalidAge = errors.New("age must be between 0 and 130")
	// ErrEmptyName identifica nombres ausentes o compuestos solo por espacios.
	ErrEmptyName = errors.New("name is required")
)

// ValidationError aporta contexto estructurado (campo) conservando la causa original mediante Unwrap.
type ValidationError struct {
	Field string
	Err   error
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("invalid field %q: %v", e.Field, e.Err)
}

func (e *ValidationError) Unwrap() error {
	return e.Err
}

// NewAge valida el entero antes de convertirlo a Age.
func NewAge(value int) (Age, error) {
	if value < 0 || value > 130 {
		return 0, &ValidationError{Field: "age", Err: ErrInvalidAge}
	}
	return Age(value), nil
}

// IsAdult informa si la edad alcanza el umbral de mayoria de edad usado en este ejemplo.
func (age Age) IsAdult() bool {
	return age >= 18
}

// Profile combina varios campos y acumula todos los errores de validacion con errors.Join.
type Profile struct {
	Name string
	Age  Age
}

// NewProfile valida todos los campos a la vez en lugar de fallar solo en el primero.
func NewProfile(name string, rawAge int) (Profile, error) {
	var errs []error
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		errs = append(errs, &ValidationError{Field: "name", Err: ErrEmptyName})
	}
	age, err := NewAge(rawAge)
	if err != nil {
		errs = append(errs, err)
	}
	if len(errs) > 0 {
		return Profile{}, fmt.Errorf("create profile: %w", errors.Join(errs...))
	}
	return Profile{Name: trimmed, Age: age}, nil
}

// exportProfile escribe el perfil y combina cualquier error de escritura con el de Close() en defer.
func exportProfile(wc io.WriteCloser, profile Profile) (err error) {
	defer func() {
		err = errors.Join(err, wc.Close())
	}()
	_, writeErr := fmt.Fprintf(wc, "%s:%d", profile.Name, profile.Age)
	if writeErr != nil {
		return fmt.Errorf("write profile: %w", writeErr)
	}
	return nil
}

// main comprueba el error antes de utilizar el valor devuelto.
func main() {
	profile, err := NewProfile("Ada", 20)
	if err != nil {
		fmt.Println("invalid profile:", err)
		return
	}
	fmt.Printf("profile=%s adult=%t\n", profile.Name, profile.Age.IsAdult())
}
