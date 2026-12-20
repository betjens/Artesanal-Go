package main

import (
	"path/filepath"
	"reflect"
	"testing"
)

// TestAppendAndReadRecords comprueba que las lineas guardadas se pueden reconstruir.
func TestAppendAndReadRecords(t *testing.T) {
	path := filepath.Join(t.TempDir(), "records.jsonl")
	want := []Record{{ID: "p-1", Name: "coffee"}, {ID: "p-2", Name: "tea"}}
	for _, record := range want {
		if err := appendRecord(path, record); err != nil {
			t.Fatalf("appendRecord returned error: %v", err)
		}
	}

	got, err := readRecords(path)
	if err != nil {
		t.Fatalf("readRecords returned error: %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("records = %v, want %v", got, want)
	}
}
