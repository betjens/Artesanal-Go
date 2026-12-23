// ES: Pruebas de equivalencia, resistencia ante recolección de basura en sync.Pool y benchmarks de las Tres R.
// EN: Equivalence tests, sync.Pool garbage-collection resilience checks, and Three Rs microbenchmarks.
package main

import (
	"bytes"
	"runtime"
	"strings"
	"testing"
)

// ES: Sumideros a nivel de paquete para anclar los resultados producidos en cada iteración de benchmark.
// EN: Package-level sinks anchoring results produced during each benchmark iteration.
var (
	summarySink LogSummary
	jsonSink    []byte
)

// ES: buildLogBatch construye un lote sintético determinista de líneas de acceso HTTP válidas.
// EN: buildLogBatch builds a deterministic synthetic batch of valid HTTP access-log lines.
func buildLogBatch(lines int) []byte {
	var b strings.Builder
	for i := range lines {
		if i%5 == 0 {
			b.WriteString("POST /api/payments 503 128\n")
		} else {
			b.WriteString("GET /api/notes 200 2048\n")
		}
	}
	return []byte(b.String())
}

// ES: TestNaiveAndStreamingProduceIdenticalResults verifica que la versión optimizada preserve exactamente la semántica base.
// EN: TestNaiveAndStreamingProduceIdenticalResults verifies that the streaming optimizer preserves exact baseline semantics.
func TestNaiveAndStreamingProduceIdenticalResults(t *testing.T) {
	payload := buildLogBatch(50)
	scratch := make([]byte, 4096)

	// ES: Compara salidas sobre un lote válido de 50 peticiones con un 20 % de errores 503.
	// EN: Compare outputs on a valid 50-request batch containing 20% HTTP 503 errors.
	naive, err1 := SummarizeLogsNaive(bytes.NewReader(payload))
	stream, err2 := SummarizeLogsStreaming(bytes.NewReader(payload), scratch)
	if err1 != nil || err2 != nil {
		t.Fatalf("unexpected errors: naive=%v stream=%v", err1, err2)
	}
	if naive != stream || stream.Requests != 50 || stream.ErrorCount != 10 {
		t.Fatalf("mismatch naive=%+v stream=%+v", naive, stream)
	}

	// ES: Verifica que ambas implementaciones rechacen entradas malformadas o fuera de rango.
	// EN: Verify that both implementations reject malformed or out-of-range log lines.
	for _, bad := range []string{"BADLINE\n", "GET /x abc 10\n", "GET /x 999 10\n", "GET /x 200 -5\n", "A B 200 10 EXTRA\n"} {
		if _, err := SummarizeLogsNaive(strings.NewReader(bad)); err == nil {
			t.Fatalf("naive accepted malformed line %q", bad)
		}
		if _, err := SummarizeLogsStreaming(strings.NewReader(bad), scratch); err == nil {
			t.Fatalf("streaming accepted malformed line %q", bad)
		}
	}
}

// ES: TestSummaryFormatterSurvivesGarbageCollection demuestra que sync.Pool sigue funcionando tras vaciarse en ciclos de GC.
// EN: TestSummaryFormatterSurvivesGarbageCollection verifies sync.Pool correctness even after GC cycles clear pooled buffers.
func TestSummaryFormatterSurvivesGarbageCollection(t *testing.T) {
	formatter := NewSummaryFormatter()
	input := LogSummary{Requests: 12, ErrorCount: 2, TotalBytes: 4096}

	first := string(formatter.FormatJSON(input))
	// ES: Fuerza dos ciclos de GC; sync.Pool puede descartar sus elementos libres en cualquier recolección.
	// EN: Force two GC cycles; sync.Pool may evict its pooled items during any collection.
	runtime.GC()
	runtime.GC()
	second := string(formatter.FormatJSON(input))

	// ES: Comprueba que FormatJSON reconstruya o recicle buffers produciendo JSON idéntico antes y después del GC.
	// EN: Assert FormatJSON allocates or recycles seamlessly, producing identical JSON before and after GC.
	want := `{"requests":12,"errors":2,"bytes":4096}`
	if first != want || second != want {
		t.Fatalf("FormatJSON before/after GC = %q / %q, want %q", first, second, want)
	}
}

// ES: BenchmarkLogSummarization compara asignaciones y latencia entre la línea base ingenua y Reduce+Reuse en streaming.
// EN: BenchmarkLogSummarization compares allocations and latency between the naive baseline and streaming Reduce+Reuse.
func BenchmarkLogSummarization(b *testing.B) {
	payload := buildLogBatch(200)
	scratch := make([]byte, 4096)

	// ES: Mide la línea base que carga todo y divide cadenas por línea usando b.Loop.
	// EN: Measure the naive baseline loading all bytes and splitting strings per line via b.Loop.
	b.Run("baseline-naive", func(b *testing.B) {
		b.ReportAllocs()
		var reader bytes.Reader
		for b.Loop() {
			reader.Reset(payload)
			res, err := SummarizeLogsNaive(&reader)
			if err != nil {
				b.Fatal(err)
			}
			summarySink = res
		}
	})

	// ES: Mide el escaneo en streaming reutilizando tanto bytes.Reader como el buffer scratch.
	// EN: Measure streaming scan reusing both bytes.Reader and the caller-provided scratch buffer.
	b.Run("optimized-streaming-reuse", func(b *testing.B) {
		b.ReportAllocs()
		var reader bytes.Reader
		for b.Loop() {
			reader.Reset(payload)
			res, err := SummarizeLogsStreaming(&reader, scratch)
			if err != nil {
				b.Fatal(err)
			}
			summarySink = res
		}
	})
}

// ES: BenchmarkSummaryFormatterPool compara concatenación con nuevas asignaciones por llamada frente al pool de buffers.
// EN: BenchmarkSummaryFormatterPool compares fresh per-call string allocations against sync.Pool buffer recycling.
func BenchmarkSummaryFormatterPool(b *testing.B) {
	sample := LogSummary{Requests: 200, ErrorCount: 40, TotalBytes: 332800}

	b.Run("fresh-fmt-sprintf", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			jsonSink = []byte(
				`{"requests":` + strings.TrimSpace(string(appendInt(sample.Requests))) +
					`,"errors":` + string(appendInt(sample.ErrorCount)) +
					`,"bytes":` + string(appendInt64(sample.TotalBytes)) + `}`,
			)
		}
	})

	b.Run("pooled-buffer-recycle", func(b *testing.B) {
		formatter := NewSummaryFormatter()
		b.ReportAllocs()
		for b.Loop() {
			jsonSink = formatter.FormatJSON(sample)
		}
	})
}

// ES: appendInt convierte un int a bytes decimales delegando en appendInt64 para la línea base del benchmark.
// EN: appendInt converts an int to decimal bytes by delegating to appendInt64 for the benchmark baseline.
func appendInt(v int) []byte { return appendInt64(int64(v)) }

// ES: appendInt64 envuelve intToString produciendo un nuevo slice de bytes en la variante base sin pool.
// EN: appendInt64 wraps intToString, allocating a fresh byte slice in the non-pooled baseline variant.
func appendInt64(v int64) []byte { return []byte(strings.TrimSpace(intToString(v))) }

// ES: intToString formatea un entero no negativo en decimal para simular asignaciones de strings en la línea base.
// EN: intToString formats a non-negative integer in base 10 to model baseline string allocations.
func intToString(v int64) string {
	if v == 0 {
		return "0"
	}
	// ES: Escribe los dígitos de derecha a izquierda sobre un buffer fijo de 20 bytes antes de convertir a string.
	// EN: Write base-10 digits right-to-left into a 20-byte buffer before converting to string.
	var buf [20]byte
	pos := len(buf)
	for v > 0 {
		pos--
		buf[pos] = byte('0' + v%10)
		v /= 10
	}
	return string(buf[pos:])
}
