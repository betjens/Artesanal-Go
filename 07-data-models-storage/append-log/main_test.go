// ES: Pruebas unitarias para el registro append-only en formato JSON Lines.
// EN: Unit tests for the append-only log in JSON Lines format.
package main

import (
	"path/filepath"
	"reflect"
	"testing"
)

// ES: TestAppendAndReadRecords comprueba que las lineas guardadas se pueden reconstruir en el mismo orden.
// EN: TestAppendAndReadRecords verifies that saved lines can be reconstructed in the exact same order.
func TestAppendAndReadRecords(t *testing.T) {
	// ES: Escribimos dos registros secuenciales en un archivo temporal aislado.
	// EN: Write two sequential records into an isolated temporary file.
	path := filepath.Join(t.TempDir(), "records.jsonl")
	want := []Record{{ID: "p-1", Name: "coffee"}, {ID: "p-2", Name: "tea"}}
	for _, record := range want {
		if err := appendRecord(path, record); err != nil {
			t.Fatalf("appendRecord returned error: %v", err)
		}
	}

	// ES: Releemos el log completo y validamos igualdad exacta con la secuencia original.
	// EN: Re-read the entire log and validate exact equality with the original sequence.
	got, err := readRecords(path)
	if err != nil {
		t.Fatalf("readRecords returned error: %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("records = %v, want %v", got, want)
	}
}
