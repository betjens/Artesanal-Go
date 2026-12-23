// ES: Pruebas unitarias de ventanas por EventTime, deduplicacion idempotente, watermarks y derecho de supresion sobre CDC.
// EN: Unit tests for EventTime windowing, idempotent deduplication, watermarks, and right-to-erasure over CDC streams.
package main

import (
	"testing"
	"time"
)

// ES: TestEventTimeBucketingIdempotencyWatermarkAndErasure verifica asignacion EventTime, deduplicacion, watermark y borrado.
// EN: TestEventTimeBucketingIdempotencyWatermarkAndErasure verifies EventTime bucketing, deduplication, watermarks, and erasure.
func TestEventTimeBucketingIdempotencyWatermarkAndErasure(t *testing.T) {
	consent := NewConsentRegistry()
	consent.SetConsent("ana", true)
	consent.SetConsent("no-tracking", false)

	agg := NewEventTimeWindowAggregator(time.Minute, consent)
	w1000 := time.Date(2026, 5, 1, 10, 0, 0, 0, time.UTC)
	w1001 := time.Date(2026, 5, 1, 10, 1, 0, 0, time.UTC)

	// ES: 1. Evento fuera de orden: ocurrio a las 10:00:40 pero llega a las 10:03:00, cayendo en la ventana w1000.
	// EN: 1. Out-of-order event: occurred at 10:00:40 but arrives at 10:03:00, landing in window w1000.
	if !agg.Ingest(CDCEvent{
		EventID:        "cdc-1",
		SubjectID:      "ana",
		AmountCents:    300,
		EventTime:      w1000.Add(40 * time.Second),
		ProcessingTime: w1000.Add(3 * time.Minute),
	}) {
		t.Fatal("expected cdc-1 to be accepted")
	}

	// ES: 2. Deduplicacion idempotente ante reentrega at-least-once del mismo EventID.
	// EN: 2. Idempotent deduplication upon at-least-once redelivery of the same EventID.
	if agg.Ingest(CDCEvent{EventID: "cdc-1", SubjectID: "ana", AmountCents: 300, EventTime: w1000.Add(40 * time.Second)}) {
		t.Fatal("expected duplicate cdc-1 to be ignored")
	}

	// ES: 3. Sujeto sin consentimiento: omitido por gobernanza de privacidad.
	// EN: 3. Subject without consent: skipped by privacy governance check.
	if agg.Ingest(CDCEvent{EventID: "cdc-2", SubjectID: "no-tracking", AmountCents: 999, EventTime: w1000.Add(10 * time.Second)}) {
		t.Fatal("expected event without consent to be skipped")
	}

	if got := agg.WindowTotal(w1000); got != 300 {
		t.Fatalf("WindowTotal(10:00) = %d, want 300", got)
	}

	// ES: 4. Avanzamos el watermark a 10:01:00; cualquier evento tardio de las 10:00:10 se descarta.
	// EN: 4. Advance watermark to 10:01:00; any late event from 10:00:10 is dropped.
	agg.AdvanceWatermark(w1001)
	if agg.Ingest(CDCEvent{EventID: "cdc-late", SubjectID: "ana", AmountCents: 100, EventTime: w1000.Add(10 * time.Second)}) {
		t.Fatal("expected event older than watermark to be dropped")
	}
	if agg.lateDropped != 1 || agg.consentSkipped != 1 {
		t.Fatalf("lateDropped=%d consentSkipped=%d, want 1 and 1", agg.lateDropped, agg.consentSkipped)
	}

	// ES: 5. Propagacion de derecho de supresion restando los datos derivados del sujeto eliminado.
	// EN: 5. Right-to-erasure propagation subtracting derived totals for the erased subject.
	agg.EraseSubject("ana")
	if got := agg.WindowTotal(w1000); got != 0 {
		t.Fatalf("WindowTotal after EraseSubject(ana) = %d, want 0", got)
	}
}
