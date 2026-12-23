// ES: Tipos de dominio validados, errores centinela, errores estructurados con Unwrap y errors.Join.
// EN: Validated domain types, sentinel errors, structured errors with Unwrap, and errors.Join.
package main

import (
	"errors"
	"fmt"
	"io"
	"strings"
)

// ES: Age es un tipo definido que representa una edad previamente validada.
// EN: Age is a defined type representing a previously validated age.
type Age int

// ES: Errores centinela exportados para comparacion semantica con errors.Is.
// EN: Exported sentinel errors for semantic comparison via errors.Is.
var (
	// ES: ErrInvalidAge identifica valores fuera del rango aceptado por NewAge.
	// EN: ErrInvalidAge identifies values outside the range accepted by NewAge.
	ErrInvalidAge = errors.New("age must be between 0 and 130")
	// ES: ErrEmptyName identifica nombres ausentes o compuestos solo por espacios.
	// EN: ErrEmptyName identifies missing names or names consisting solely of whitespace.
	ErrEmptyName = errors.New("name is required")
)

// ES: ValidationError aporta contexto estructurado del campo fallido conservando la causa mediante Unwrap.
// EN: ValidationError adds structured context for the failing field while preserving the root cause via Unwrap.
type ValidationError struct {
	// ES: Field indica el nombre del campo que no supero la validacion.
	// EN: Field indicates the name of the field that failed validation.
	Field string
	// ES: Err guarda el error subyacente envuelto.
	// EN: Err holds the wrapped underlying error.
	Err error
}

// ES: Error formatea el mensaje legible del fallo de validacion.
// EN: Error formats the human-readable validation failure message.
func (e *ValidationError) Error() string {
	return fmt.Sprintf("invalid field %q: %v", e.Field, e.Err)
}

// ES: Unwrap expone la causa original para que funcione con errors.Is y errors.As.
// EN: Unwrap exposes the underlying cause so it integrates with errors.Is and errors.As.
func (e *ValidationError) Unwrap() error {
	return e.Err
}

// ES: NewAge valida el entero recibido antes de convertirlo al tipo Age.
// EN: NewAge validates the given integer before converting it into an Age value.
func NewAge(value int) (Age, error) {
	if value < 0 || value > 130 {
		return 0, &ValidationError{Field: "age", Err: ErrInvalidAge}
	}
	return Age(value), nil
}

// ES: IsAdult informa si la edad alcanza el umbral de mayoria de edad usado en este ejemplo.
// EN: IsAdult reports whether the age meets the adulthood threshold used in this example.
func (age Age) IsAdult() bool {
	return age >= 18
}

// ES: Profile combina varios campos de dominio y acumula errores de validacion con errors.Join.
// EN: Profile combines domain fields and accumulates validation errors using errors.Join.
type Profile struct {
	// ES: Name contiene el nombre normalizado sin espacios extremos.
	// EN: Name holds the normalized name trimmed of leading and trailing whitespace.
	Name string
	// ES: Age almacena la edad validada del perfil.
	// EN: Age stores the validated age of the profile.
	Age Age
}

// ES: NewProfile valida todos los campos a la vez en lugar de abortar solo en el primero.
// EN: NewProfile validates all fields at once rather than failing on the first error alone.
func NewProfile(name string, rawAge int) (Profile, error) {
	// ES: Recolectamos de forma independiente los fallos de nombre y de edad.
	// EN: Independently collect validation failures for both name and age.
	var errs []error
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		errs = append(errs, &ValidationError{Field: "name", Err: ErrEmptyName})
	}
	age, err := NewAge(rawAge)
	if err != nil {
		errs = append(errs, err)
	}

	// ES: Si hubo errores los unimos en un solo arbol compatible con errors.Is y errors.As.
	// EN: If any errors occurred, join them into a single error tree compatible with errors.Is and errors.As.
	if len(errs) > 0 {
		return Profile{}, fmt.Errorf("create profile: %w", errors.Join(errs...))
	}
	return Profile{Name: trimmed, Age: age}, nil
}

// ES: exportProfile escribe el perfil y combina cualquier error de escritura con el de Close() en defer.
// EN: exportProfile writes the profile and joins any write error with a deferred Close() error.
func exportProfile(wc io.WriteCloser, profile Profile) (err error) {
	// ES: Unimos el resultado de Close al retorno nombrado err para no perder fallos de vaciado a disco.
	// EN: Join the Close error onto the named return err so flush-on-close failures are never lost.
	defer func() {
		err = errors.Join(err, wc.Close())
	}()
	_, writeErr := fmt.Fprintf(wc, "%s:%d", profile.Name, profile.Age)
	if writeErr != nil {
		return fmt.Errorf("write profile: %w", writeErr)
	}
	return nil
}

// ES: main construye un Profile validado antes de consultar sus metodos de dominio.
// EN: main constructs a validated Profile before querying its domain methods.
func main() {
	profile, err := NewProfile("Ada", 20)
	if err != nil {
		fmt.Println("invalid profile:", err)
		return
	}
	fmt.Printf("profile=%s adult=%t\n", profile.Name, profile.Age.IsAdult())
}
