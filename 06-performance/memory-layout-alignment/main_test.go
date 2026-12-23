// ES: Pruebas y benchmarks comparativos de disposición de datos AoS vs SoA y contención por false sharing.
// EN: Comparative tests and benchmarks for AoS vs SoA data layouts and cache-line false sharing.
package main

import "testing"

// ES: Variables sumidero a nivel de paquete para evitar que el compilador elimine las llamadas medidas.
// EN: Package-level sink variables preventing the compiler from eliding measured benchmark calls.
var (
	layoutSumSink int64
	atomicSumSink uint64
)

// ES: buildLayouts construye representaciones equivalentes en formato AoS y SoA para count órdenes.
// EN: buildLayouts constructs equivalent AoS and SoA representations populated with count orders.
func buildLayouts(count int) ([]OrderAoS, OrdersSoA) {
	aos := make([]OrderAoS, count)
	soa := OrdersSoA{
		Amounts:   make([]int64, count),
		ColdNotes: make([][120]byte, count),
	}
	// ES: Asigna exactamente el mismo monto secuencial en ambas estructuras de datos.
	// EN: Populate both data layouts with the exact same sequential amount values.
	for i := range count {
		val := int64(i + 1)
		aos[i].AmountCents = val
		soa.Amounts[i] = val
	}
	return aos, soa
}

// ES: TestAoSAndSoAEquivalenceAndCounters comprueba equivalencia numérica entre disposiciones y contadores atómicos.
// EN: TestAoSAndSoAEquivalenceAndCounters verifies numerical equivalence across layouts and atomic counter variants.
func TestAoSAndSoAEquivalenceAndCounters(t *testing.T) {
	// ES: Verifica la fórmula de Gauss para 128 elementos tanto en AoS como en SoA.
	// EN: Verify the closed-form Gauss sum for 128 items across both AoS and SoA layouts.
	aos, soa := buildLayouts(128)
	if gotA, gotB := SumAoS(aos), SumSoA(soa); gotA != gotB || gotA != 128*129/2 {
		t.Fatalf("AoS=%d SoA=%d, want %d", gotA, gotB, 128*129/2)
	}

	// ES: Confirma que ambas variantes concurrentes alcancen exactamente 2 * 500 incrementos.
	// EN: Confirm both concurrent counter layouts reach 2 * 500 total increments.
	if got := RunSharedCounters(500); got != 1000 {
		t.Fatalf("RunSharedCounters = %d, want 1000", got)
	}
	if got := RunPaddedCounters(500); got != 1000 {
		t.Fatalf("RunPaddedCounters = %d, want 1000", got)
	}
}

// ES: BenchmarkDataLayoutAoSVsSoA mide el efecto de la densidad de caché al sumar 4096 órdenes con b.Loop.
// EN: BenchmarkDataLayoutAoSVsSoA measures cache-density impact when summing 4096 orders using b.Loop.
func BenchmarkDataLayoutAoSVsSoA(b *testing.B) {
	aos, soa := buildLayouts(4096)

	b.Run("AoS-fat-struct", func(b *testing.B) {
		for b.Loop() {
			layoutSumSink = SumAoS(aos)
		}
	})

	b.Run("SoA-contiguous-field", func(b *testing.B) {
		for b.Loop() {
			layoutSumSink = SumSoA(soa)
		}
	})
}

// ES: BenchmarkFalseSharing compara el rendimiento de contadores atómicos en línea compartida frente a líneas separadas.
// EN: BenchmarkFalseSharing compares atomic counter throughput on a shared cache line versus padded cache lines.
func BenchmarkFalseSharing(b *testing.B) {
	const updatesPerGoroutine = 20_000

	b.Run("shared-cache-line", func(b *testing.B) {
		for b.Loop() {
			atomicSumSink = RunSharedCounters(updatesPerGoroutine)
		}
	})

	b.Run("padded-cache-lines", func(b *testing.B) {
		for b.Loop() {
			atomicSumSink = RunPaddedCounters(updatesPerGoroutine)
		}
	})
}
