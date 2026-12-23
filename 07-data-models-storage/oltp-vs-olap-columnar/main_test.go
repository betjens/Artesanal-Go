// ES: Pruebas unitarias para layouts OLTP por filas, OLAP columnar y estadisticas de latencia de cola.
// EN: Unit tests for row-oriented OLTP, columnar OLAP layouts, and tail latency statistics.
package main

import (
	"testing"
	"time"
)

// ES: TestOLTPAndColumnarOLAPAgreeOnAggregationsAndPointLookups verifica consistencia entre ambos motores de almacenamiento.
// EN: TestOLTPAndColumnarOLAPAgreeOnAggregationsAndPointLookups verifies consistency across both storage engines.
func TestOLTPAndColumnarOLAPAgreeOnAggregationsAndPointLookups(t *testing.T) {
	// ES: Poblamos ambos almacenes con transacciones de distintas regiones.
	// EN: Populate both stores with transactions from different regions.
	records := []SaleRecord{
		{ID: 10, Region: "LATAM", ProductCode: "P1", AmountCents: 400},
		{ID: 20, Region: "EU", ProductCode: "P2", AmountCents: 900},
		{ID: 30, Region: "LATAM", ProductCode: "P3", AmountCents: 600},
	}
	oltp := NewOLTPStore()
	for _, rec := range records {
		oltp.Insert(rec)
	}
	olap := NewColumnarOLAP(records)

	// ES: Verificamos busqueda puntual en OLTP y coincidencia exacta de agregaciones en ambos esquemas.
	// EN: Verify OLTP point lookup and exact aggregation agreement across both layouts.
	if rec, ok := oltp.GetByID(20); !ok || rec.Region != "EU" {
		t.Fatalf("GetByID(20) = (%+v, %t)", rec, ok)
	}
	if got1, got2 := oltp.RevenueByRegion("LATAM"), olap.RevenueByRegion("LATAM"); got1 != 1000 || got2 != 1000 {
		t.Fatalf("LATAM revenue oltp=%d olap=%d, want 1000", got1, got2)
	}
	if olap.RevenueByRegion("APAC") != 0 {
		t.Fatal("expected 0 revenue for nonexistent region")
	}
}

// ES: TestSummarizeLatenciesExposesTailOutlierHiddenByMean demuestra por que los objetivos SLA usan p95/p99 en lugar de promedios.
// EN: TestSummarizeLatenciesExposesTailOutlierHiddenByMean demonstrates why SLA targets use p95/p99 instead of averages.
func TestSummarizeLatenciesExposesTailOutlierHiddenByMean(t *testing.T) {
	// ES: Construimos una distribucion bimodal con 95 muestras rapidas, 4 moderadas y 1 pico severo de 2s.
	// EN: Build a bimodal distribution with 95 fast samples, 4 moderate samples, and 1 severe 2s spike.
	samples := make([]time.Duration, 100)
	for i := range 95 {
		samples[i] = 10 * time.Millisecond
	}
	for i := 95; i < 99; i++ {
		samples[i] = 50 * time.Millisecond
	}
	samples[99] = 2 * time.Second

	// ES: Comprobamos percentiles exactos y verificamos como la media queda sesgada entre la mediana y la cola.
	// EN: Check exact percentiles and verify how the mean gets skewed between the median and the tail.
	stats := SummarizeLatencies(samples)
	if stats.P50 != 10*time.Millisecond {
		t.Fatalf("P50 = %s, want 10ms", stats.P50)
	}
	if stats.P95 != 10*time.Millisecond || stats.P99 != 50*time.Millisecond {
		t.Fatalf("P95=%s P99=%s, want 10ms and 50ms", stats.P95, stats.P99)
	}
	// ES: La media (~31.5ms) no describe ni al usuario tipico (10ms) ni al peor 1% (2s).
	// EN: The mean (~31.5ms) describes neither the typical user (10ms) nor the worst 1% (2s).
	if stats.Mean <= stats.P50 || stats.Mean >= 2*time.Second {
		t.Fatalf("unexpected Mean = %s", stats.Mean)
	}
}
