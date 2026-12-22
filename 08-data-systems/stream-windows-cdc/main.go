package main

import (
	"fmt"
	"time"
)

// CDCEvent representa un cambio capturado desde una tabla primaria (Change Data Capture).
type CDCEvent struct {
	EventID        string
	SubjectID      string
	AmountCents    int64
	EventTime      time.Time // Cuando ocurrio realmente el hecho de negocio
	ProcessingTime time.Time // Cuando llego al procesador de stream
}

// ConsentRegistry modela gobernanza y consentimiento explicito antes de derivar analitica personal (DDIA Cap. 14).
type ConsentRegistry struct {
	consented map[string]bool
}

// NewConsentRegistry inicializa el registro de privacidad por sujeto.
func NewConsentRegistry() *ConsentRegistry {
	return &ConsentRegistry{consented: make(map[string]bool)}
}

// SetConsent actualiza si el usuario autoriza procesamiento derivado.
func (reg *ConsentRegistry) SetConsent(subjectID string, allowed bool) {
	reg.consented[subjectID] = allowed
}

// Allowed informa si existe consentimiento activo para subjectID.
func (reg *ConsentRegistry) Allowed(subjectID string) bool {
	return reg.consented[subjectID]
}

// EventTimeWindowAggregator agrupa eventos por ventanas fijas de `EventTime` (no ProcessingTime!),
// deduplica reintentos por `EventID`, controla atrasos mediante `watermark` y soporta borrado por sujeto (erasure).
type EventTimeWindowAggregator struct {
	windowSize     time.Duration
	watermark      time.Time
	seenEventIDs   map[string]struct{}
	windowTotals   map[time.Time]int64
	subjectContrib map[string]map[time.Time]int64
	lateDropped    int
	consentSkipped int
	consent        *ConsentRegistry
}

// NewEventTimeWindowAggregator crea un procesador de stream idempotente y consciente de privacidad.
func NewEventTimeWindowAggregator(windowSize time.Duration, consent *ConsentRegistry) *EventTimeWindowAggregator {
	return &EventTimeWindowAggregator{
		windowSize:     windowSize,
		seenEventIDs:   make(map[string]struct{}),
		windowTotals:   make(map[time.Time]int64),
		subjectContrib: make(map[string]map[time.Time]int64),
		consent:        consent,
	}
}

// AdvanceWatermark declara que no se esperan mas eventos con EventTime estrictamente anterior a `wm`.
func (agg *EventTimeWindowAggregator) AdvanceWatermark(wm time.Time) {
	if wm.After(agg.watermark) {
		agg.watermark = wm
	}
}

// Ingest aplica deduplicacion idempotente, verificacion de consentimiento y asignacion a ventana de EventTime.
func (agg *EventTimeWindowAggregator) Ingest(event CDCEvent) (accepted bool) {
	if _, duplicated := agg.seenEventIDs[event.EventID]; duplicated {
		return false // Correccion end-to-end: ignora entregas duplicadas at-least-once.
	}
	if agg.consent != nil && !agg.consent.Allowed(event.SubjectID) {
		agg.consentSkipped++
		return false
	}
	windowStart := event.EventTime.UTC().Truncate(agg.windowSize)
	if !agg.watermark.IsZero() && event.EventTime.Before(agg.watermark) {
		agg.lateDropped++
		return false
	}

	agg.seenEventIDs[event.EventID] = struct{}{}
	agg.windowTotals[windowStart] += event.AmountCents
	if agg.subjectContrib[event.SubjectID] == nil {
		agg.subjectContrib[event.SubjectID] = make(map[time.Time]int64)
	}
	agg.subjectContrib[event.SubjectID][windowStart] += event.AmountCents
	return true
}

// WindowTotal devuelve el monto acumulado para la ventana que comienza en windowStart.
func (agg *EventTimeWindowAggregator) WindowTotal(windowStart time.Time) int64 {
	return agg.windowTotals[windowStart.UTC().Truncate(agg.windowSize)]
}

// EraseSubject propaga una solicitud de derecho de supresion/borrado limpiando los datos derivados del sujeto.
func (agg *EventTimeWindowAggregator) EraseSubject(subjectID string) {
	if agg.consent != nil {
		agg.consent.SetConsent(subjectID, false)
	}
	contribs, ok := agg.subjectContrib[subjectID]
	if !ok {
		return
	}
	for win, amount := range contribs {
		agg.windowTotals[win] -= amount
	}
	delete(agg.subjectContrib, subjectID)
}

func main() {
	consent := NewConsentRegistry()
	consent.SetConsent("user-1", true)

	agg := NewEventTimeWindowAggregator(time.Minute, consent)
	t1000 := time.Date(2026, 1, 1, 10, 0, 15, 0, time.UTC)
	// Llega con 2 minutos de retraso de red (ProcessingTime 10:02), pero se contabiliza en la ventana 10:00!
	agg.Ingest(CDCEvent{
		EventID:        "ev-1",
		SubjectID:      "user-1",
		AmountCents:    500,
		EventTime:      t1000,
		ProcessingTime: t1000.Add(2 * time.Minute),
	})
	// Reintento duplicado del broker: idempotente.
	agg.Ingest(CDCEvent{EventID: "ev-1", SubjectID: "user-1", AmountCents: 500, EventTime: t1000})

	win := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	fmt.Printf("window-10:00=%d\n", agg.WindowTotal(win))
}
