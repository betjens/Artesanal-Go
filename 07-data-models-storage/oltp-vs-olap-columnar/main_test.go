package main

import (
	"testing"
	"time"
)

// TestOLTPAndColumnarOLAPAgreeOnAggregationsAndPointLookups verifica consistencia entre ambos layouts.
func TestOLTPAndColumnarOLAPAgreeOnAggregationsAndPointLookups(t *testing.T) {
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

// TestSummarizeLatenciesExposesTailOutlierHiddenByMean demuestra por que los SLA usan p95/p99 y no promedios.
func TestSummarizeLatenciesExposesTailOutlierHiddenByMean(t *testing.T) {
	samples := make([]time.Duration, 100)
	for i := 0; i < 95; i++ {
		samples[i] = 10 * time.Millisecond
	}
	for i := 95; i < 99; i++ {
		samples[i] = 50 * time.Millisecond
	}
	samples[99] = 2 * time.Second

	stats := SummarizeLatencies(samples)
	if stats.P50 != 10*time.Millisecond {
		t.Fatalf("P50 = %s, want 10ms", stats.P50)
	}
	if stats.P95 != 10*time.Millisecond || stats.P99 != 50*time.Millisecond {
		t.Fatalf("P95=%s P99=%s, want 10ms and 50ms", stats.P95, stats.P99)
	}
	// La media (~31.5ms) no describe ni al usuario tipico (10ms) ni al peor 1% (2s).
	if stats.Mean <= stats.P50 || stats.Mean >= 2*time.Second {
		t.Fatalf("unexpected Mean = %s", stats.Mean)
	}
}
