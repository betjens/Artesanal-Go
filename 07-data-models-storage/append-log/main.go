package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
)

// Record es la unidad serializada que se agrega al archivo.
type Record struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// appendRecord agrega un objeto JSON seguido por un salto de linea.
func appendRecord(path string, record Record) error {
	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}

	encodeErr := json.NewEncoder(file).Encode(record)
	closeErr := file.Close()
	if encodeErr != nil {
		return encodeErr
	}
	return closeErr
}

// readRecords reconstruye la secuencia leyendo cada objeto JSON del archivo.
func readRecords(path string) ([]Record, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var records []Record
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		var record Record
		if err := json.Unmarshal(scanner.Bytes(), &record); err != nil {
			return nil, fmt.Errorf("decode record: %w", err)
		}
		records = append(records, record)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return records, nil
}

// main crea un archivo temporal, agrega dos filas JSON y reproduce su contenido.
func main() {
	file, err := os.CreateTemp("", "artesanal-go-log-*.jsonl")
	if err != nil {
		fmt.Println("create log:", err)
		return
	}
	path := file.Name()
	if err := file.Close(); err != nil {
		_ = os.Remove(path)
		fmt.Println("close log:", err)
		return
	}
	defer os.Remove(path)

	for _, record := range []Record{{ID: "p-1", Name: "coffee"}, {ID: "p-2", Name: "tea"}} {
		if err := appendRecord(path, record); err != nil {
			fmt.Println("append record:", err)
			return
		}
	}
	records, err := readRecords(path)
	if err != nil {
		fmt.Println("read records:", err)
		return
	}
	fmt.Printf("records: %d\n", len(records))
}
