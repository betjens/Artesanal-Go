// ES: Paquete main que demuestra un registro append-only codificado como JSON Lines.
// EN: Package main demonstrating an append-only log encoded as JSON Lines.
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
)

// ES: Record es la unidad serializada que se agrega secuencialmente al archivo.
// EN: Record is the serialized unit appended sequentially to the file.
type Record struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// ES: appendRecord agrega un objeto JSON seguido por un salto de linea al final del archivo.
// EN: appendRecord appends a JSON object followed by a newline at the end of the file.
func appendRecord(path string, record Record) error {
	// ES: Abrimos el archivo en modo append-only creandolo si aun no existe.
	// EN: Open the file in append-only mode, creating it if it does not exist yet.
	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}

	// ES: Serializamos el registro como una linea JSON y cerramos verificando ambos errores.
	// EN: Serialize the record as a JSON line and close while checking both errors.
	encodeErr := json.NewEncoder(file).Encode(record)
	closeErr := file.Close()
	if encodeErr != nil {
		return encodeErr
	}
	return closeErr
}

// ES: readRecords reconstruye la secuencia leyendo cada objeto JSON del archivo linea por linea.
// EN: readRecords reconstructs the sequence by reading each JSON object from the file line by line.
func readRecords(path string) ([]Record, error) {
	// ES: Abrimos el archivo de registro en modo solo lectura.
	// EN: Open the log file in read-only mode.
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	// ES: Escaneamos cada linea JSON y decodificamos cada entrada en orden de llegada.
	// EN: Scan each JSON line and decode each entry in arrival order.
	var records []Record
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		var record Record
		if err := json.Unmarshal(scanner.Bytes(), &record); err != nil {
			return nil, fmt.Errorf("decode record: %w", err)
		}
		records = append(records, record)
	}
	// ES: Verificamos errores de E/S del scanner antes de devolver los registros reconstruidos.
	// EN: Check scanner I/O errors before returning the reconstructed records.
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return records, nil
}

// ES: main crea un archivo temporal, agrega dos filas JSON y reproduce su contenido.
// EN: main creates a temporary file, appends two JSON rows, and replays its contents.
func main() {
	// ES: Inicializamos un archivo temporal limpio para almacenar el log JSONL.
	// EN: Initialize a clean temporary file to store the JSONL log.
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

	// ES: Agregamos dos registros inmutables al final del archivo.
	// EN: Append two immutable records to the end of the file.
	for _, record := range []Record{{ID: "p-1", Name: "coffee"}, {ID: "p-2", Name: "tea"}} {
		if err := appendRecord(path, record); err != nil {
			fmt.Println("append record:", err)
			return
		}
	}
	// ES: Leemos todos los registros persistidos para confirmar la reconstruccion secuencial.
	// EN: Read all persisted records to confirm sequential reconstruction.
	records, err := readRecords(path)
	if err != nil {
		fmt.Println("read records:", err)
		return
	}
	fmt.Printf("records: %d\n", len(records))
}
