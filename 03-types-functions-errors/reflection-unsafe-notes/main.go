// ES: Notas practicas sobre alineacion de memoria con unsafe.Sizeof e inspeccion segura de struct tags con reflect.
// EN: Practical notes on memory alignment with unsafe.Sizeof and safe struct-tag inspection with reflect.
package main

import (
	"fmt"
	"reflect"
	"strings"
	"unsafe"
)

// ES: PaddedRecord ordena sus campos de forma ineficiente en 64 bits (24 bytes por relleno de alineacion).
// EN: PaddedRecord orders its fields inefficiently on 64-bit targets (24 bytes due to alignment padding).
type PaddedRecord struct {
	// ES: Active ocupa 1 byte seguido de 7 bytes de padding para alinear ID.
	// EN: Active takes 1 byte followed by 7 padding bytes to align ID.
	Active bool
	// ES: ID requiere alineacion de 8 bytes en arquitecturas de 64 bits.
	// EN: ID requires 8-byte alignment on 64-bit architectures.
	ID int64
	// ES: Deleted ocupa 1 byte seguido de otros 7 bytes de padding final.
	// EN: Deleted takes 1 byte followed by 7 trailing padding bytes.
	Deleted bool
}

// ES: CompactRecord agrupa los campos de mayor a menor alineacion reduciendo el tamano a 16 bytes en 64 bits.
// EN: CompactRecord groups fields from largest to smallest alignment, shrinking size to 16 bytes on 64-bit.
type CompactRecord struct {
	// ES: ID encabeza el struct para evitar relleno previo.
	// EN: ID leads the struct to avoid leading padding.
	ID int64
	// ES: Active comparte palabra con Deleted.
	// EN: Active shares the trailing word with Deleted.
	Active bool
	// ES: Deleted queda contiguo a Active dejando solo 6 bytes de relleno final.
	// EN: Deleted sits next to Active, leaving only 6 trailing padding bytes.
	Deleted bool
}

// ES: recordSizes devuelve el tamano en bytes de ambas disposiciones evaluado en compilacion con unsafe.Sizeof.
// EN: recordSizes returns the byte size of both layouts evaluated at compile time via unsafe.Sizeof.
func recordSizes() (padded uintptr, compact uintptr) {
	return unsafe.Sizeof(PaddedRecord{}), unsafe.Sizeof(CompactRecord{})
}

// ES: CommandInput ejemplifica metadatos declarativos leidos con reflect en los bordes del sistema.
// EN: CommandInput exemplifies declarative metadata read via reflect at system boundaries.
type CommandInput struct {
	// ES: Action es obligatorio segun su etiqueta required:"true".
	// EN: Action is mandatory according to its required:"true" struct tag.
	Action string `required:"true"`
	// ES: Target tambien es obligatorio para ejecutar el comando.
	// EN: Target is also mandatory to execute the command.
	Target string `required:"true"`
	// ES: Notes es opcional y puede permanecer vacio.
	// EN: Notes is optional and may remain empty.
	Notes string `required:"false"`
}

// ES: validateRequiredTags inspecciona struct tags required:"true" sobre structs pasados por valor o puntero.
// EN: validateRequiredTags inspects required:"true" struct tags on structs passed by value or pointer.
func validateRequiredTags(value any) ([]string, error) {
	// ES: Desreferenciamos punteros no nulos y rechazamos cualquier entrada que no sea un struct.
	// EN: Dereference non-nil pointers and reject any input whose underlying kind is not a struct.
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

	// ES: Recorremos los campos del tipo buscando etiquetas required:"true" cuyo valor string este vacio.
	// EN: Iterate over the type's fields looking for required:"true" tags with empty string values.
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

// ES: main compara los tamanos de struct alineado vs desalineado y valida etiquetas requeridas.
// EN: main compares padded versus compact struct sizes and validates required struct tags.
func main() {
	padded, compact := recordSizes()
	missing, _ := validateRequiredTags(CommandInput{Action: "deploy"})
	fmt.Printf("padded=%dB compact=%dB missing=%v\n", padded, compact, missing)
}
