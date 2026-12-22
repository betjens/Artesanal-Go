package main

import (
	"bytes"
	"runtime"
	"strings"
	"testing"
)

var (
	summarySink LogSummary
	jsonSink    []byte
)

func buildLogBatch(lines int) []byte {
	var b strings.Builder
	for i := 0; i < lines; i++ {
		if i%5 == 0 {
			b.WriteString("POST /api/payments 503 128\n")
		} else {
			b.WriteString("GET /api/notes 200 2048\n")
		}
	}
	return []byte(b.String())
}

// TestNaiveAndStreamingProduceIdenticalResults garantiza equivalencia funcional antes y despues de optimizar.
func TestNaiveAndStreamingProduceIdenticalResults(t *testing.T) {
	payload := buildLogBatch(50)
	scratch := make([]byte, 4096)

	naive, err1 := SummarizeLogsNaive(bytes.NewReader(payload))
	stream, err2 := SummarizeLogsStreaming(bytes.NewReader(payload), scratch)
	if err1 != nil || err2 != nil {
		t.Fatalf("unexpected errors: naive=%v stream=%v", err1, err2)
	}
	if naive != stream || stream.Requests != 50 || stream.ErrorCount != 10 {
		t.Fatalf("mismatch naive=%+v stream=%+v", naive, stream)
	}

	for _, bad := range []string{"BADLINE\n", "GET /x abc 10\n", "GET /x 999 10\n", "GET /x 200 -5\n", "A B 200 10 EXTRA\n"} {
		if _, err := SummarizeLogsNaive(strings.NewReader(bad)); err == nil {
			t.Fatalf("naive accepted malformed line %q", bad)
		}
		if _, err := SummarizeLogsStreaming(strings.NewReader(bad), scratch); err == nil {
			t.Fatalf("streaming accepted malformed line %q", bad)
		}
	}
}

// TestSummaryFormatterSurvivesGarbageCollection demuestra que sync.Pool funciona aunque el GC lo vacie.
func TestSummaryFormatterSurvivesGarbageCollection(t *testing.T) {
	formatter := NewSummaryFormatter()
	input := LogSummary{Requests: 12, ErrorCount: 2, TotalBytes: 4096}

	first := string(formatter.FormatJSON(input))
	// Forzamos ciclos de GC: sync.Pool puede descartar los buffers reciclados en cualquier momento.
	runtime.GC()
	runtime.GC()
	second := string(formatter.FormatJSON(input))

	want := `{"requests":12,"errors":2,"bytes":4096}`
	if first != want || second != want {
		t.Fatalf("FormatJSON before/after GC = %q / %q, want %q", first, second, want)
	}
}

// BenchmarkLogSummarization compara Baseline vs Reduce+Reuse sobre el mismo lote de 200 lineas.
func BenchmarkLogSummarization(b *testing.B) {
	payload := buildLogBatch(200)
	scratch := make([]byte, 4096)

	b.Run("baseline-naive", func(b *testing.B) {
		b.ReportAllocs()
		var reader bytes.Reader
		for i := 0; i < b.N; i++ {
			reader.Reset(payload)
			res, err := SummarizeLogsNaive(&reader)
			if err != nil {
				b.Fatal(err)
			}
			summarySink = res
		}
	})

	b.Run("optimized-streaming-reuse", func(b *testing.B) {
		b.ReportAllocs()
		var reader bytes.Reader
		for i := 0; i < b.N; i++ {
			reader.Reset(payload)
			res, err := SummarizeLogsStreaming(&reader, scratch)
			if err != nil {
				b.Fatal(err)
			}
			summarySink = res
		}
	})
}

// BenchmarkSummaryFormatterPool compara asignar bytes.Buffer por llamada frente a reciclarlo con sync.Pool.
func BenchmarkSummaryFormatterPool(b *testing.B) {
	sample := LogSummary{Requests: 200, ErrorCount: 40, TotalBytes: 332800}

	b.Run("fresh-fmt-sprintf", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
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
		for i := 0; i < b.N; i++ {
			jsonSink = formatter.FormatJSON(sample)
		}
	})
}

func appendInt(v int) []byte     { return appendInt64(int64(v)) }
func appendInt64(v int64) []byte { return []byte(strings.TrimSpace(intToString(v))) }
func intToString(v int64) string {
	if v == 0 {
		return "0"
	}
	var buf [20]byte
	pos := len(buf)
	for v > 0 {
		pos--
		buf[pos] = byte('0' + v%10)
		v /= 10
	}
	return string(buf[pos:])
}
