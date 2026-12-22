package main

import (
	"errors"
	"testing"
)

// TestCommitLogRotatesSegmentsPersistsAndReloads verifica rotacion, indice binario y reapertura desde disco.
func TestCommitLogRotatesSegmentsPersistsAndReloads(t *testing.T) {
	dir := t.TempDir()
	clog, err := OpenCommitLog(dir, 40) // Fuerza rotacion tras ~1-2 registros.
	if err != nil {
		t.Fatal(err)
	}

	records := []string{"event-zero", "event-one", "event-two", "event-three"}
	for i, rec := range records {
		off, err := clog.Append([]byte(rec))
		if err != nil || off != uint64(i) {
			t.Fatalf("Append(%d) = (%d, %v)", i, off, err)
		}
	}
	if clog.SegmentCount() < 2 {
		t.Fatalf("SegmentCount() = %d, expected >= 2 rotated segments", clog.SegmentCount())
	}
	if err := clog.Close(); err != nil {
		t.Fatalf("Close() error: %v", err)
	}

	// Reabrir desde el mismo directorio para verificar persistencia e indice.
	reopened, err := OpenCommitLog(dir, 40)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()

	for i, want := range records {
		got, err := reopened.Read(uint64(i))
		if err != nil || string(got) != want {
			t.Fatalf("Read(%d) = (%q, %v), want %q", i, got, err, want)
		}
	}
	if _, err := reopened.Read(99); !errors.Is(err, ErrOffsetOutOfRange) {
		t.Fatalf("Read(99) error = %v, want ErrOffsetOutOfRange", err)
	}
}
