package main

import (
	"testing"
	"time"
)

// TestEventTimeBucketingIdempotencyWatermarkAndErasure verifica CDC, event-time, deduplicacion y gobernanza.
func TestEventTimeBucketingIdempotencyWatermarkAndErasure(t *testing.T) {
	consent := NewConsentRegistry()
	consent.SetConsent("ana", true)
	consent.SetConsent("no-tracking", false)

	agg := NewEventTimeWindowAggregator(time.Minute, consent)
	w1000 := time.Date(2026, 5, 1, 10, 0, 0, 0, time.UTC)
	w1001 := time.Date(2026, 5, 1, 10, 1, 0, 0, time.UTC)

	// 1. Evento fuera de orden: ocurrio a las 10:00:40 pero llega a las 10:03:00 -> debe caer en w1000, NO en 10:03!
	if !agg.Ingest(CDCEvent{
		EventID:        "cdc-1",
		SubjectID:      "ana",
		AmountCents:    300,
		EventTime:      w1000.Add(40 * time.Second),
		ProcessingTime: w1000.Add(3 * time.Minute),
	}) {
		t.Fatal("expected cdc-1 to be accepted")
	}

	// 2. Deduplicacion idempotente ante reentrega at-least-once del mismo EventID.
	if agg.Ingest(CDCEvent{EventID: "cdc-1", SubjectID: "ana", AmountCents: 300, EventTime: w1000.Add(40 * time.Second)}) {
		t.Fatal("expected duplicate cdc-1 to be ignored")
	}

	// 3. Sujeto sin consentimiento: rechazado por gobernanza de privacidad.
	if agg.Ingest(CDCEvent{EventID: "cdc-2", SubjectID: "no-tracking", AmountCents: 999, EventTime: w1000.Add(10 * time.Second)}) {
		t.Fatal("expected event without consent to be skipped")
	}

	if got := agg.WindowTotal(w1000); got != 300 {
		t.Fatalf("WindowTotal(10:00) = %d, want 300", got)
	}

	// 4. Avanzamos watermark a 10:01:00; un evento rezagado de las 10:00:10 posterior al cierre se descarta como late.
	agg.AdvanceWatermark(w1001)
	if agg.Ingest(CDCEvent{EventID: "cdc-late", SubjectID: "ana", AmountCents: 100, EventTime: w1000.Add(10 * time.Second)}) {
		t.Fatal("expected event older than watermark to be dropped")
	}
	if agg.lateDropped != 1 || agg.consentSkipped != 1 {
		t.Fatalf("lateDropped=%d consentSkipped=%d, want 1 and 1", agg.lateDropped, agg.consentSkipped)
	}

	// 5. Propagacion de borrado / derecho de supresion sobre vistas derivadas.
	agg.EraseSubject("ana")
	if got := agg.WindowTotal(w1000); got != 0 {
		t.Fatalf("WindowTotal after EraseSubject(ana) = %d, want 0", got)
	}
}
