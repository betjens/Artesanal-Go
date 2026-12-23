// ES: Registro write-ahead (WAL) en formato JSONL con fsync por escritura y validación al reproducir.
// EN: JSONL write-ahead log (WAL) with per-write fsync and strict validation during replay.
package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// ES: Operaciones soportadas en cada línea JSONL del archivo write-ahead log.
// EN: Operations supported on each JSONL line of the write-ahead log file.
const (
	walOpPut    = "put"
	walOpDelete = "delete"
)

// ES: errWALClosed indica que se intentó escribir sobre un registro WAL ya cerrado.
// EN: errWALClosed indicates an attempt to append to an already closed WAL handle.
var errWALClosed = errors.New("wal is closed")

// ES: walRecord representa una mutación serializada como línea JSON en el WAL.
// EN: walRecord represents a single store mutation serialized as a JSON line in the WAL.
type walRecord struct {
	Op    string `json:"op"`
	Key   string `json:"key"`
	Value string `json:"value,omitempty"`
}

// ES: walLog serializa escrituras concurrentes y sincroniza el descriptor de archivo en disco.
// EN: walLog serializes concurrent appends and syncs the underlying file descriptor to disk.
type walLog struct {
	mu   sync.Mutex
	file *os.File
}

// ES: openWAL crea o abre el archivo JSONL, valida entradas históricas y deja el cursor al final.
// EN: openWAL creates or opens the JSONL file, validates historical entries, and seeks to the end.
func openWAL(path string) (*walLog, []walRecord, error) {
	// ES: Garantiza que el directorio padre exista y abre el archivo con permisos restringidos 0600.
	// EN: Ensure the parent directory exists and open the file with restricted 0600 permissions.
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, nil, err
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, nil, err
	}

	// ES: Escanea línea por línea decodificando y validando cada operación histórica registrada.
	// EN: Scan line by line, decoding and validating every recorded historical operation.
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 64*1024), 2<<20)
	var records []walRecord
	lineNumber := 0
	for scanner.Scan() {
		lineNumber++
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var record walRecord
		if err := json.Unmarshal([]byte(line), &record); err != nil {
			_ = file.Close()
			return nil, nil, fmt.Errorf("wal line %d: %w", lineNumber, err)
		}
		if record.Key == "" || (record.Op != walOpPut && record.Op != walOpDelete) {
			_ = file.Close()
			return nil, nil, fmt.Errorf("wal line %d: invalid operation or key", lineNumber)
		}
		records = append(records, record)
	}

	// ES: Verifica ausencia de errores de E/S y posiciona el descriptor al final para futuros appends.
	// EN: Verify no scanner I/O errors occurred and seek to EOF for subsequent appends.
	if err := scanner.Err(); err != nil {
		_ = file.Close()
		return nil, nil, err
	}
	if _, err := file.Seek(0, io.SeekEnd); err != nil {
		_ = file.Close()
		return nil, nil, err
	}
	return &walLog{file: file}, records, nil
}

// ES: append codifica una entrada JSONL, la escribe en disco y ejecuta Sync antes de retornar.
// EN: append marshals a JSONL entry, writes it to disk, and calls Sync before returning.
func (log *walLog) append(record walRecord) error {
	// ES: Adquiere el cerrojo del WAL y verifica que el archivo continúe abierto.
	// EN: Acquire the WAL mutex and ensure the backing file is still open.
	log.mu.Lock()
	defer log.mu.Unlock()
	if log.file == nil {
		return errWALClosed
	}

	// ES: Serializa el registro terminado en salto de línea y fuerza volcado físico con Sync.
	// EN: Serialize the newline-delimited record and force a physical flush via Sync.
	payload, err := json.Marshal(record)
	if err != nil {
		return err
	}
	payload = append(payload, '\n')
	if _, err := log.file.Write(payload); err != nil {
		return err
	}
	return log.file.Sync()
}

// ES: close cierra de forma idempotente el descriptor de archivo del WAL bajo exclusión mutua.
// EN: close idempotently closes the WAL file descriptor under mutual exclusion.
func (log *walLog) close() error {
	// ES: Anula la referencia al archivo para rechazar escrituras posteriores con errWALClosed.
	// EN: Nil out the file reference so subsequent appends fail cleanly with errWALClosed.
	log.mu.Lock()
	defer log.mu.Unlock()
	if log.file == nil {
		return nil
	}
	err := log.file.Close()
	log.file = nil
	return err
}
