// ES: Pruebas unitarias de rotacion de segmentos, indexacion binaria y recuperacion desde disco del CommitLog.
// EN: Unit tests for segment rotation, binary indexing, and on-disk recovery of CommitLog.
package main

import (
	"errors"
	"testing"
)

// ES: TestCommitLogRotatesSegmentsPersistsAndReloads verifica rotacion por tamano, lectura indexada y reapertura desde disco.
// EN: TestCommitLogRotatesSegmentsPersistsAndReloads verifies size rotation, indexed reads, and reopening from disk.
func TestCommitLogRotatesSegmentsPersistsAndReloads(t *testing.T) {
	// ES: Configuramos maxSegmentBytes=40 para forzar rotacion tras 1 o 2 registros escritos.
	// EN: Set maxSegmentBytes=40 to force segment rotation after 1 or 2 written records.
	dir := t.TempDir()
	clog, err := OpenCommitLog(dir, 40)
	if err != nil {
		t.Fatal(err)
	}

	// ES: Anexamos cuatro eventos consecutivos verificando offsets monotonicos y creacion de multiples segmentos.
	// EN: Append four consecutive events verifying monotonic offsets and multi-segment creation.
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

	// ES: Reabrimos el commit log desde el mismo directorio para validar reconstruccion de segmentos e indices.
	// EN: Reopen the commit log from the same directory to validate segment and index reconstruction.
	reopened, err := OpenCommitLog(dir, 40)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()

	// ES: Comprobamos lectura exacta de todos los offsets validos y error fuera de rango en offset inexistente.
	// EN: Verify exact reads across all valid offsets and out-of-range error on a nonexistent offset.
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
