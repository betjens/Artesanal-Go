package main

import "testing"

var (
	layoutSumSink int64
	atomicSumSink uint64
)

func buildLayouts(count int) ([]OrderAoS, OrdersSoA) {
	aos := make([]OrderAoS, count)
	soa := OrdersSoA{
		Amounts:   make([]int64, count),
		ColdNotes: make([][120]byte, count),
	}
	for i := 0; i < count; i++ {
		val := int64(i + 1)
		aos[i].AmountCents = val
		soa.Amounts[i] = val
	}
	return aos, soa
}

// TestAoSAndSoAEquivalenceAndCounters verifica equivalencia funcional exacta.
func TestAoSAndSoAEquivalenceAndCounters(t *testing.T) {
	aos, soa := buildLayouts(128)
	if gotA, gotB := SumAoS(aos), SumSoA(soa); gotA != gotB || gotA != 128*129/2 {
		t.Fatalf("AoS=%d SoA=%d, want %d", gotA, gotB, 128*129/2)
	}

	if got := RunSharedCounters(500); got != 1000 {
		t.Fatalf("RunSharedCounters = %d, want 1000", got)
	}
	if got := RunPaddedCounters(500); got != 1000 {
		t.Fatalf("RunPaddedCounters = %d, want 1000", got)
	}
}

// BenchmarkDataLayoutAoSVsSoA compara localidad de cache sobre 4096 ordenes.
func BenchmarkDataLayoutAoSVsSoA(b *testing.B) {
	aos, soa := buildLayouts(4096)

	b.Run("AoS-fat-struct", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			layoutSumSink = SumAoS(aos)
		}
	})

	b.Run("SoA-contiguous-field", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			layoutSumSink = SumSoA(soa)
		}
	})
}

// BenchmarkFalseSharing compara contadores atomicos adyacentes frente a separados por padding de 64B.
func BenchmarkFalseSharing(b *testing.B) {
	const updatesPerGoroutine = 20_000

	b.Run("shared-cache-line", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			atomicSumSink = RunSharedCounters(updatesPerGoroutine)
		}
	})

	b.Run("padded-cache-lines", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			atomicSumSink = RunPaddedCounters(updatesPerGoroutine)
		}
	})
}
