// ES: Paquete main que implementa ventanas por EventTime sobre eventos CDC con watermarks, idempotencia y supresion por privacidad.
// EN: Package main implementing EventTime windowing over CDC events with watermarks, idempotency, and privacy erasure.
package main

import (
	"fmt"
	"time"
)

// ES: CDCEvent representa un cambio capturado desde una tabla operacional distinguiendo EventTime de ProcessingTime.
// EN: CDCEvent represents a change captured from an operational table distinguishing EventTime from ProcessingTime.
type CDCEvent struct {
	EventID     string
	SubjectID   string
	AmountCents int64
	// ES: EventTime registra cuando ocurrio realmente el hecho de negocio en el origen.
	// EN: EventTime records when the business fact actually occurred at the source.
	EventTime time.Time
	// ES: ProcessingTime registra cuando el evento llego al operador de streaming.
	// EN: ProcessingTime records when the event arrived at the stream operator.
	ProcessingTime time.Time
}

// ES: ConsentRegistry controla el consentimiento explicito por sujeto antes de derivar vistas analiticas.
// EN: ConsentRegistry enforces explicit per-subject consent before deriving analytical views.
type ConsentRegistry struct {
	consented map[string]bool
}

// ES: NewConsentRegistry inicializa un registro de consentimiento vacio.
// EN: NewConsentRegistry initializes an empty consent registry.
func NewConsentRegistry() *ConsentRegistry {
	return &ConsentRegistry{consented: make(map[string]bool)}
}

// ES: SetConsent actualiza si un sujeto autoriza el procesamiento derivado de sus eventos.
// EN: SetConsent updates whether a subject authorizes derived processing of their events.
func (reg *ConsentRegistry) SetConsent(subjectID string, allowed bool) {
	reg.consented[subjectID] = allowed
}

// ES: Allowed informa si existe consentimiento activo para el sujeto consultado.
// EN: Allowed reports whether active consent exists for the queried subject.
func (reg *ConsentRegistry) Allowed(subjectID string) bool {
	return reg.consented[subjectID]
}

// ES: EventTimeWindowAggregator agrupa eventos por ventanas fijas de EventTime con deduplicacion, watermarks y borrado por sujeto.
// EN: EventTimeWindowAggregator buckets events into fixed EventTime windows with deduplication, watermarks, and per-subject erasure.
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

// ES: NewEventTimeWindowAggregator construye un agregador de ventanas idempotente y consciente de consentimiento.
// EN: NewEventTimeWindowAggregator constructs an idempotent, consent-aware windowed stream aggregator.
func NewEventTimeWindowAggregator(windowSize time.Duration, consent *ConsentRegistry) *EventTimeWindowAggregator {
	return &EventTimeWindowAggregator{
		windowSize:     windowSize,
		seenEventIDs:   make(map[string]struct{}),
		windowTotals:   make(map[time.Time]int64),
		subjectContrib: make(map[string]map[time.Time]int64),
		consent:        consent,
	}
}

// ES: AdvanceWatermark avanza monotonicamente la marca de agua declarando cerrados los tiempos anteriores a wm.
// EN: AdvanceWatermark monotonically advances the watermark declaring timestamps older than wm closed.
func (agg *EventTimeWindowAggregator) AdvanceWatermark(wm time.Time) {
	if wm.After(agg.watermark) {
		agg.watermark = wm
	}
}

// ES: Ingest deduplica por EventID, verifica consentimiento, descarta eventos tardios bajo el watermark y acumula en EventTime.
// EN: Ingest deduplicates by EventID, checks consent, drops late events below the watermark, and accumulates by EventTime.
func (agg *EventTimeWindowAggregator) Ingest(event CDCEvent) (accepted bool) {
	// ES: Ignoramos reentregas duplicadas at-least-once y eventos de sujetos sin consentimiento activo.
	// EN: Ignore duplicate at-least-once redeliveries and events from subjects lacking active consent.
	if _, duplicated := agg.seenEventIDs[event.EventID]; duplicated {
		return false
	}
	if agg.consent != nil && !agg.consent.Allowed(event.SubjectID) {
		agg.consentSkipped++
		return false
	}
	// ES: Calculamos la ventana truncando EventTime y verificamos si llego demasiado tarde respecto al watermark.
	// EN: Compute the window start by truncating EventTime and check whether it arrived too late past the watermark.
	windowStart := event.EventTime.UTC().Truncate(agg.windowSize)
	if !agg.watermark.IsZero() && event.EventTime.Before(agg.watermark) {
		agg.lateDropped++
		return false
	}

	// ES: Registramos el EventID procesado y acumulamos tanto el total de ventana como el aporte por sujeto.
	// EN: Record the processed EventID and accumulate both the window total and the per-subject contribution.
	agg.seenEventIDs[event.EventID] = struct{}{}
	agg.windowTotals[windowStart] += event.AmountCents
	if agg.subjectContrib[event.SubjectID] == nil {
		agg.subjectContrib[event.SubjectID] = make(map[time.Time]int64)
	}
	agg.subjectContrib[event.SubjectID][windowStart] += event.AmountCents
	return true
}

// ES: WindowTotal devuelve el monto acumulado para la ventana de EventTime que inicia en windowStart.
// EN: WindowTotal returns the accumulated amount for the EventTime window starting at windowStart.
func (agg *EventTimeWindowAggregator) WindowTotal(windowStart time.Time) int64 {
	return agg.windowTotals[windowStart.UTC().Truncate(agg.windowSize)]
}

// ES: EraseSubject revoca el consentimiento y resta retroactivamente las contribuciones del sujeto en todas las ventanas derivadas.
// EN: EraseSubject revokes consent and retroactively subtracts the subject's contributions across all derived windows.
func (agg *EventTimeWindowAggregator) EraseSubject(subjectID string) {
	// ES: Desactivamos consentimiento futuro y localizamos los aportes historicos del usuario.
	// EN: Disable future consent and look up the user's historical window contributions.
	if agg.consent != nil {
		agg.consent.SetConsent(subjectID, false)
	}
	contribs, ok := agg.subjectContrib[subjectID]
	if !ok {
		return
	}
	// ES: Restamos cada contribucion acumulada y eliminamos el rastro del sujeto en la vista derivada.
	// EN: Subtract every accumulated contribution and purge the subject's footprint from the derived view.
	for win, amount := range contribs {
		agg.windowTotals[win] -= amount
	}
	delete(agg.subjectContrib, subjectID)
}

// ES: main demuestra que un evento retrasado en red e reintentado dos veces se contabiliza una sola vez en su ventana EventTime.
// EN: main demonstrates that a network-delayed event retried twice is counted once in its true EventTime window.
func main() {
	// ES: Habilitamos consentimiento para user-1 e inicializamos ventanas de 1 minuto.
	// EN: Enable consent for user-1 and initialize 1-minute tumbling windows.
	consent := NewConsentRegistry()
	consent.SetConsent("user-1", true)

	agg := NewEventTimeWindowAggregator(time.Minute, consent)
	t1000 := time.Date(2026, 1, 1, 10, 0, 15, 0, time.UTC)
	// ES: El evento llega con 2 minutos de atraso en ProcessingTime pero se asigna a la ventana 10:00.
	// EN: The event arrives 2 minutes late in ProcessingTime yet lands in the 10:00 EventTime window.
	agg.Ingest(CDCEvent{
		EventID:        "ev-1",
		SubjectID:      "user-1",
		AmountCents:    500,
		EventTime:      t1000,
		ProcessingTime: t1000.Add(2 * time.Minute),
	})
	// ES: Un reintento duplicado del broker con el mismo EventID es absorbido de forma idempotente.
	// EN: A duplicate broker retry carrying the same EventID is idempotently absorbed.
	agg.Ingest(CDCEvent{EventID: "ev-1", SubjectID: "user-1", AmountCents: 500, EventTime: t1000})

	win := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	fmt.Printf("window-10:00=%d\n", agg.WindowTotal(win))
}
