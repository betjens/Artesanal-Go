package main

import (
	"fmt"
	"reflect"
	"strings"
	"unsafe"
)

// PaddedRecord ordena sus campos de forma ineficiente en arquitecturas de 64 bits:
// bool (1B) + 7B padding + int64 (8B) + bool (1B) + 7B padding = 24 bytes.
type PaddedRecord struct {
	Active  bool
	ID      int64
	Deleted bool
}

// CompactRecord agrupa los campos de mayor a menor alineacion:
// int64 (8B) + bool (1B) + bool (1B) + 6B padding = 16 bytes.
type CompactRecord struct {
	ID      int64
	Active  bool
	Deleted bool
}

// recordSizes devuelve el tamano en bytes de ambas disposiciones usando unsafe.Sizeof (evaluado en compilacion).
func recordSizes() (padded uintptr, compact uintptr) {
	return unsafe.Sizeof(PaddedRecord{}), unsafe.Sizeof(CompactRecord{})
}

// CommandInput ejemplifica metadatos declarativos leidos con reflect en los bordes del sistema.
type CommandInput struct {
	Action string `required:"true"`
	Target string `required:"true"`
	Notes  string `required:"false"`
}

// validateRequiredTags inspecciona struct tags `required:"true"` sobre structs por valor o puntero.
func validateRequiredTags(value any) ([]string, error) {
	rv := reflect.ValueOf(value)
	if rv.Kind() == reflect.Pointer {
		if rv.IsNil() {
			return nil, fmt.Errorf("nil pointer passed to validator")
		}
		rv = rv.Elem()
	}
	if rv.Kind() != reflect.Struct {
		return nil, fmt.Errorf("expected struct, got %s", rv.Kind())
	}

	rt := rv.Type()
	var missing []string
	for i := 0; i < rt.NumField(); i++ {
		fieldType := rt.Field(i)
		if fieldType.Tag.Get("required") != "true" {
			continue
		}
		fieldVal := rv.Field(i)
		if fieldVal.Kind() == reflect.String && strings.TrimSpace(fieldVal.String()) == "" {
			missing = append(missing, fieldType.Name)
		}
	}
	return missing, nil
}

func main() {
	padded, compact := recordSizes()
	missing, _ := validateRequiredTags(CommandInput{Action: "deploy"})
	fmt.Printf("padded=%dB compact=%dB missing=%v\n", padded, compact, missing)
}
