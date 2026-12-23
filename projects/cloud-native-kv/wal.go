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

const (
	walOpPut    = "put"
	walOpDelete = "delete"
)

var errWALClosed = errors.New("wal is closed")

type walRecord struct {
	Op    string `json:"op"`
	Key   string `json:"key"`
	Value string `json:"value,omitempty"`
}

type walLog struct {
	mu   sync.Mutex
	file *os.File
}

// openWAL abre o crea el archivo JSONL, lee entradas previas y posiciona el cursor al final.
func openWAL(path string) (*walLog, []walRecord, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, nil, err
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, nil, err
	}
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

// append escribe y sincroniza una entrada JSONL antes de confirmar la operacion en memoria.
func (log *walLog) append(record walRecord) error {
	log.mu.Lock()
	defer log.mu.Unlock()
	if log.file == nil {
		return errWALClosed
	}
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

// close sincroniza y cierra el descriptor del WAL.
func (log *walLog) close() error {
	log.mu.Lock()
	defer log.mu.Unlock()
	if log.file == nil {
		return nil
	}
	err := log.file.Close()
	log.file = nil
	return err
}
