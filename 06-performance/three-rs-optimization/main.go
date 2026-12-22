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

// LogSummary resume metricas extraidas de lineas con formato: "<METHOD> <PATH> <STATUS> <BYTES>\n".
type LogSummary struct {
	Requests   int
	ErrorCount int
	TotalBytes int64
}

var errMalformedLogLine = errors.New("malformed access log line")

// SummarizeLogsNaive (Baseline) carga todo en memoria y divide strings en cada linea,
// generando multiples asignaciones en el heap proporcionales al numero de lineas.
func SummarizeLogsNaive(reader io.Reader) (LogSummary, error) {
	raw, err := io.ReadAll(reader)
	if err != nil {
		return LogSummary{}, err
	}
	text := strings.TrimSpace(string(raw))
	if text == "" {
		return LogSummary{}, nil
	}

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

// SummarizeLogsStreaming aplica Reduce + Reuse: recorre en streaming con un buffer fijo
// y parsea enteros ASCII directamente sobre `scanner.Bytes()` con 0 asignaciones por linea.
func SummarizeLogsStreaming(reader io.Reader, scratchBuf []byte) (LogSummary, error) {
	scanner := bufio.NewScanner(reader)
	if len(scratchBuf) > 0 {
		scanner.Buffer(scratchBuf, max(len(scratchBuf), 64*1024))
	}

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

// parseTrailingStatusAndBytes valida 4 tokens separados por espacios y decodifica status y bytes sin allocs.
func parseTrailingStatusAndBytes(line []byte) (status int, size int64, ok bool) {
	tokenCount := 0
	var tok2, tok3 []byte
	i := 0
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

func parsePositiveInt(raw []byte) (int, bool) {
	v, ok := parseNonNegativeInt64(raw)
	if !ok || v > 1_000_000 {
		return 0, false
	}
	return int(v), true
}

func parseNonNegativeInt64(raw []byte) (int64, bool) {
	if len(raw) == 0 {
		return 0, false
	}
	var acc int64
	for _, b := range raw {
		if b < '0' || b > '9' {
			return 0, false
		}
		acc = acc*10 + int64(b-'0')
	}
	return acc, true
}

const maxPooledBufferCap = 16 * 1024

// SummaryFormatter aplica Recycle con sync.Pool para reciclar buffers temporales de serializacion.
// IMPORTANTE: sync.Pool NO es una cache persistente; el GC puede vaciarlo en cualquier momento.
type SummaryFormatter struct {
	pool sync.Pool
}

// NewSummaryFormatter configura un pool cuya funcion New crea buffers de capacidad inicial moderada.
func NewSummaryFormatter() *SummaryFormatter {
	return &SummaryFormatter{
		pool: sync.Pool{
			New: func() any {
				return bytes.NewBuffer(make([]byte, 0, 128))
			},
		},
	}
}

// FormatJSON serializa LogSummary reciclando el buffer temporal y descartando buffers sobredimensionados.
func (formatter *SummaryFormatter) FormatJSON(summary LogSummary) []byte {
	buf := formatter.pool.Get().(*bytes.Buffer)
	buf.Reset()
	defer func() {
		// Evita retener en el pool un buffer gigante producido por un pico puntual de memoria.
		if buf.Cap() <= maxPooledBufferCap {
			formatter.pool.Put(buf)
		}
	}()

	buf.WriteString(`{"requests":`)
	var scratch [20]byte
	buf.Write(strconv.AppendInt(scratch[:0], int64(summary.Requests), 10))
	buf.WriteString(`,"errors":`)
	buf.Write(strconv.AppendInt(scratch[:0], int64(summary.ErrorCount), 10))
	buf.WriteString(`,"bytes":`)
	buf.Write(strconv.AppendInt(scratch[:0], summary.TotalBytes, 10))
	buf.WriteByte('}')

	out := make([]byte, buf.Len())
	copy(out, buf.Bytes())
	return out
}

func main() {
	sample := "GET /notes 200 512\nPOST /notes 500 64\nGET /healthz 200 16\n"
	summary, err := SummarizeLogsStreaming(strings.NewReader(sample), make([]byte, 4096))
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("summary=%s\n", NewSummaryFormatter().FormatJSON(summary))
}
