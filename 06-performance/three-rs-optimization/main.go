// ES: Las tres R de la optimización de memoria en Go (Reduce, Reuse, Recycle) aplicadas al análisis de logs y formateo JSON.
// EN: The Three Rs of Go memory optimization (Reduce, Reuse, Recycle) applied to access-log parsing and JSON formatting.
package main

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"sync"
)

// ES: LogSummary agrupa las métricas extraídas de líneas con formato "<METHOD> <PATH> <STATUS> <BYTES>\n".
// EN: LogSummary aggregates metrics parsed from "<METHOD> <PATH> <STATUS> <BYTES>\n" access-log lines.
type LogSummary struct {
	Requests   int
	ErrorCount int
	TotalBytes int64
}

// ES: errMalformedLogLine señala una línea de registro con número inválido de campos o valores fuera de rango.
// EN: errMalformedLogLine signals an access-log line with invalid token count or out-of-range numeric fields.
var errMalformedLogLine = errors.New("malformed access log line")

// ES: SummarizeLogsNaive implementa la línea base leyendo todo en memoria y dividiendo strings por cada línea.
// EN: SummarizeLogsNaive implements the baseline by reading everything into memory and splitting strings per line.
func SummarizeLogsNaive(reader io.Reader) (LogSummary, error) {
	// ES: Línea base intencional: io.ReadAll más conversión a string y Split asignan memoria proporcional al lote completo.
	// EN: Intentional baseline: io.ReadAll plus string conversion and Split allocate memory proportional to input size.
	raw, err := io.ReadAll(reader)
	if err != nil {
		return LogSummary{}, err
	}
	text := strings.TrimSpace(string(raw))
	if text == "" {
		return LogSummary{}, nil
	}

	// ES: Divide cada línea con strings.Fields creando slices efímeros en el heap en cada iteración.
	// EN: Split each line via strings.Fields, allocating ephemeral heap slices on every iteration.
	var summary LogSummary
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) != 4 {
			return LogSummary{}, errMalformedLogLine
		}
		status, err := strconv.Atoi(fields[2])
		if err != nil || status < 100 || status > 599 {
			return LogSummary{}, errMalformedLogLine
		}
		size, err := strconv.ParseInt(fields[3], 10, 64)
		if err != nil || size < 0 {
			return LogSummary{}, errMalformedLogLine
		}
		summary.Requests++
		if status >= 400 {
			summary.ErrorCount++
		}
		summary.TotalBytes += size
	}
	return summary, nil
}

// ES: SummarizeLogsStreaming aplica Reduce y Reuse escaneando sobre un buffer reutilizable sin asignaciones por línea.
// EN: SummarizeLogsStreaming applies Reduce and Reuse by scanning over a caller buffer with zero allocations per line.
func SummarizeLogsStreaming(reader io.Reader, scratchBuf []byte) (LogSummary, error) {
	scanner := bufio.NewScanner(reader)
	// ES: Reutiliza scratchBuf cuando el llamador lo aporta para evitar reservar un buffer nuevo en el scanner.
	// EN: Reuse scratchBuf when supplied by the caller to avoid allocating a fresh internal scanner buffer.
	if len(scratchBuf) > 0 {
		scanner.Buffer(scratchBuf, max(len(scratchBuf), 64*1024))
	}

	// ES: Parsea directamente los bytes crudos de cada línea sin convertirlos a string.
	// EN: Parse raw byte slices directly on each scanned line without converting to string.
	var summary LogSummary
	for scanner.Scan() {
		line := bytes.TrimSpace(scanner.Bytes())
		if len(line) == 0 {
			continue
		}
		status, size, ok := parseTrailingStatusAndBytes(line)
		if !ok {
			return LogSummary{}, errMalformedLogLine
		}
		summary.Requests++
		if status >= 400 {
			summary.ErrorCount++
		}
		summary.TotalBytes += size
	}
	if err := scanner.Err(); err != nil {
		return LogSummary{}, err
	}
	return summary, nil
}

// ES: parseTrailingStatusAndBytes valida exactamente cuatro tokens ASCII y extrae código HTTP y bytes sin reservar memoria.
// EN: parseTrailingStatusAndBytes validates exactly four ASCII tokens and parses HTTP status and byte size without allocations.
func parseTrailingStatusAndBytes(line []byte) (status int, size int64, ok bool) {
	tokenCount := 0
	var tok2, tok3 []byte
	i := 0
	// ES: Recorre espacios y delimitadores manualmente para capturar el tercer y cuarto token como sub-slices.
	// EN: Scan whitespace boundaries manually to capture the third and fourth tokens as zero-copy subslices.
	for i < len(line) {
		for i < len(line) && (line[i] == ' ' || line[i] == '\t') {
			i++
		}
		if i >= len(line) {
			break
		}
		start := i
		for i < len(line) && line[i] != ' ' && line[i] != '\t' {
			i++
		}
		tokenCount++
		switch tokenCount {
		case 3:
			tok2 = line[start:i]
		case 4:
			tok3 = line[start:i]
		case 5:
			return 0, 0, false
		}
	}

	// ES: Comprueba que existan exactamente 4 columnas y que estado y tamaño estén en rango válido.
	// EN: Ensure there are exactly 4 columns and that status code and payload size fall within valid ranges.
	if tokenCount != 4 {
		return 0, 0, false
	}
	parsedStatus, okStatus := parsePositiveInt(tok2)
	if !okStatus || parsedStatus < 100 || parsedStatus > 599 {
		return 0, 0, false
	}
	parsedSize, okSize := parseNonNegativeInt64(tok3)
	if !okSize {
		return 0, 0, false
	}
	return parsedStatus, parsedSize, true
}

// ES: parsePositiveInt convierte dígitos ASCII en un int acotado sin usar strconv sobre strings.
// EN: parsePositiveInt converts ASCII digits into a bounded int without string conversions.
func parsePositiveInt(raw []byte) (int, bool) {
	v, ok := parseNonNegativeInt64(raw)
	if !ok || v > 1_000_000 {
		return 0, false
	}
	return int(v), true
}

// ES: parseNonNegativeInt64 decodifica un entero decimal no negativo directamente desde un slice de bytes.
// EN: parseNonNegativeInt64 decodes a non-negative base-10 integer directly from a byte slice.
func parseNonNegativeInt64(raw []byte) (int64, bool) {
	if len(raw) == 0 {
		return 0, false
	}
	// ES: Acumula dígito a dígito rechazando cualquier carácter fuera de '0'..'9'.
	// EN: Accumulate digit by digit while rejecting any byte outside '0'..'9'.
	var acc int64
	for _, b := range raw {
		if b < '0' || b > '9' {
			return 0, false
		}
		acc = acc*10 + int64(b-'0')
	}
	return acc, true
}

// ES: maxPooledBufferCap fija la capacidad máxima retenida al devolver un bytes.Buffer al sync.Pool.
// EN: maxPooledBufferCap caps the maximum buffer capacity retained when returning a bytes.Buffer to sync.Pool.
const maxPooledBufferCap = 16 * 1024

// ES: SummaryFormatter aplica Recycle mediante sync.Pool para reutilizar buffers temporales de serialización JSON.
// EN: SummaryFormatter applies Recycle via sync.Pool to reuse temporary JSON serialization buffers.
type SummaryFormatter struct {
	pool sync.Pool
}

// ES: NewSummaryFormatter inicializa un formateador cuyo sync.Pool crea buffers predimensionados a 128 bytes.
// EN: NewSummaryFormatter initializes a formatter whose sync.Pool allocates 128-byte pre-sized buffers.
func NewSummaryFormatter() *SummaryFormatter {
	return &SummaryFormatter{
		pool: sync.Pool{
			New: func() any {
				return bytes.NewBuffer(make([]byte, 0, 128))
			},
		},
	}
}

// ES: FormatJSON serializa LogSummary reciclando el buffer temporal y copiando el resultado final independiente.
// EN: FormatJSON serializes LogSummary by recycling a pooled buffer and returning an owned result copy.
func (formatter *SummaryFormatter) FormatJSON(summary LogSummary) []byte {
	// ES: Obtiene y limpia un buffer del pool, devolviéndolo en defer solo si no creció en exceso.
	// EN: Acquire and reset a pooled buffer, returning it on defer only if its capacity stayed bounded.
	buf := formatter.pool.Get().(*bytes.Buffer)
	buf.Reset()
	defer func() {
		// ES: Descarta buffers gigantes para no retener picos puntuales de memoria dentro del pool.
		// EN: Drop oversized buffers so transient memory spikes are not pinned inside the pool.
		if buf.Cap() <= maxPooledBufferCap {
			formatter.pool.Put(buf)
		}
	}()

	// ES: Formatea enteros con strconv.AppendInt sobre un arreglo en pila para evitar allocs intermedias.
	// EN: Format integers via strconv.AppendInt into a stack array to avoid intermediate heap allocations.
	buf.WriteString(`{"requests":`)
	var scratch [20]byte
	buf.Write(strconv.AppendInt(scratch[:0], int64(summary.Requests), 10))
	buf.WriteString(`,"errors":`)
	buf.Write(strconv.AppendInt(scratch[:0], int64(summary.ErrorCount), 10))
	buf.WriteString(`,"bytes":`)
	buf.Write(strconv.AppendInt(scratch[:0], summary.TotalBytes, 10))
	buf.WriteByte('}')

	// ES: Copia los bytes finales antes de liberar buf al pool para evitar aliasing entre llamadas.
	// EN: Copy final bytes before releasing buf back to the pool to prevent cross-caller aliasing.
	out := make([]byte, buf.Len())
	copy(out, buf.Bytes())
	return out
}

// ES: main procesa una muestra de tres líneas en modo streaming e imprime su resumen JSON reciclado.
// EN: main parses a three-line access-log sample in streaming mode and prints its pooled JSON summary.
func main() {
	sample := "GET /notes 200 512\nPOST /notes 500 64\nGET /healthz 200 16\n"
	// ES: Ejecuta el analizador sin asignaciones por línea y serializa el resultado con SummaryFormatter.
	// EN: Run the zero-per-line-alloc streaming parser and format the summary via SummaryFormatter.
	summary, err := SummarizeLogsStreaming(strings.NewReader(sample), make([]byte, 4096))
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("summary=%s\n", NewSummaryFormatter().FormatJSON(summary))
}
