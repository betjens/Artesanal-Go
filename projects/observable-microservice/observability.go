package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"expvar"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Span modela un segmento individual de ejecucion con enlace padre-hijo compatible con W3C Trace Context.
type Span struct {
	TraceID      string `json:"trace_id"`
	SpanID       string `json:"span_id"`
	ParentSpanID string `json:"parent_span_id,omitempty"`
	Operation    string `json:"operation"`
	DurationUs   int64  `json:"duration_us"`
	StatusCode   int    `json:"status_code"`
}

type spanCtxKey struct{}

type activeSpan struct {
	traceID string
	spanID  string
}

// ParseTraceparent valida el formato W3C `00-<32hex-trace>-<16hex-span>-<2hex-flags>`.
func ParseTraceparent(header string) (traceID, parentSpanID string, ok bool) {
	parts := strings.Split(strings.TrimSpace(header), "-")
	if len(parts) != 4 || parts[0] != "00" || len(parts[1]) != 32 || len(parts[2]) != 16 || len(parts[3]) != 2 {
		return "", "", false
	}
	if _, err := hex.DecodeString(parts[1]); err != nil || parts[1] == strings.Repeat("0", 32) {
		return "", "", false
	}
	if _, err := hex.DecodeString(parts[2]); err != nil || parts[2] == strings.Repeat("0", 16) {
		return "", "", false
	}
	if _, err := hex.DecodeString(parts[3]); err != nil {
		return "", "", false
	}
	return strings.ToLower(parts[1]), strings.ToLower(parts[2]), true
}

// FormatTraceparent construye el valor W3C traceparent de salida.
func FormatTraceparent(traceID, spanID string) string {
	return "00-" + traceID + "-" + spanID + "-01"
}

func randomHexID(byteLen int) string {
	buf := make([]byte, byteLen)
	_, _ = rand.Read(buf)
	if buf[0] == 0 {
		buf[0] = 1
	}
	return hex.EncodeToString(buf)
}

// TraceCollector guarda en memoria una ventana acotada de los ultimos spans recolectados.
type TraceCollector struct {
	mu       sync.Mutex
	maxSpans int
	spans    []Span
}

// NewTraceCollector crea un recolector en memoria acotado sin variables globales.
func NewTraceCollector(maxSpans int) *TraceCollector {
	if maxSpans <= 0 {
		maxSpans = 128
	}
	return &TraceCollector{
		maxSpans: maxSpans,
		spans:    make([]Span, 0, maxSpans),
	}
}

// ContextWithRemoteParent inyecta un contexto de traza padre extraido de una cabecera HTTP entrante.
func ContextWithRemoteParent(ctx context.Context, traceID, parentSpanID string) context.Context {
	return context.WithValue(ctx, spanCtxKey{}, activeSpan{traceID: traceID, spanID: parentSpanID})
}

// StartSpan abre un span hijo respecto al contexto actual y devuelve una clausura para cerrarlo y registrarlo.
func (c *TraceCollector) StartSpan(ctx context.Context, operation string) (context.Context, Span, func(statusCode int)) {
	var traceID, parentID string
	if parent, ok := ctx.Value(spanCtxKey{}).(activeSpan); ok {
		traceID = parent.traceID
		parentID = parent.spanID
	} else {
		traceID = randomHexID(16)
	}
	spanID := randomHexID(8)
	started := time.Now()

	meta := Span{
		TraceID:      traceID,
		SpanID:       spanID,
		ParentSpanID: parentID,
		Operation:    operation,
	}
	nextCtx := context.WithValue(ctx, spanCtxKey{}, activeSpan{traceID: traceID, spanID: spanID})

	finish := func(statusCode int) {
		meta.DurationUs = time.Since(started).Microseconds()
		meta.StatusCode = statusCode
		c.record(meta)
	}
	return nextCtx, meta, finish
}

func (c *TraceCollector) record(span Span) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.spans) >= c.maxSpans {
		copy(c.spans, c.spans[1:])
		c.spans[len(c.spans)-1] = span
		return
	}
	c.spans = append(c.spans, span)
}

// RecentSpans devuelve una copia segura de los spans almacenados.
func (c *TraceCollector) RecentSpans() []Span {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]Span, len(c.spans))
	copy(out, c.spans)
	return out
}

// ServiceTelemetry agrupa contadores atomicos Prometheus y variables expvar aisladas por instancia.
type ServiceTelemetry struct {
	RequestsTotal       atomic.Uint64
	ErrorsTotal         atomic.Uint64
	LoadShedTotal       atomic.Uint64
	ReservationsCreated atomic.Uint64
	InFlight            atomic.Int64

	ExpRequests      *expvar.Int
	ExpReservations  *expvar.Int
	ExpShedded       *expvar.Int
	ExpResponsesCode *expvar.Map
}

// NewServiceTelemetry inicializa contadores atomicos y objetos expvar sin tocar el registro global.
func NewServiceTelemetry() *ServiceTelemetry {
	return &ServiceTelemetry{
		ExpRequests:      new(expvar.Int),
		ExpReservations:  new(expvar.Int),
		ExpShedded:       new(expvar.Int),
		ExpResponsesCode: new(expvar.Map).Init(),
	}
}

func (t *ServiceTelemetry) recordHTTPResult(status int) {
	t.RequestsTotal.Add(1)
	t.ExpRequests.Add(1)
	t.ExpResponsesCode.Add(strconv.Itoa(status), 1)
	if status >= 400 {
		t.ErrorsTotal.Add(1)
	}
}

// TracedInventoryRepository decora un InventoryRepository emitiendo spans hijos sin ensuciar el dominio.
type TracedInventoryRepository struct {
	inner     InventoryRepository
	collector *TraceCollector
}

// NewTracedInventoryRepository envuelve un repositorio de inventario con instrumentacion de spans locales.
func NewTracedInventoryRepository(inner InventoryRepository, collector *TraceCollector) *TracedInventoryRepository {
	return &TracedInventoryRepository{inner: inner, collector: collector}
}

func (r *TracedInventoryRepository) Reserve(ctx context.Context, reservation Reservation) error {
	spanCtx, _, finish := r.collector.StartSpan(ctx, "repo.reserve")
	err := r.inner.Reserve(spanCtx, reservation)
	finish(repoErrToStatus(err))
	return err
}

func (r *TracedInventoryRepository) GetReservation(ctx context.Context, id string) (Reservation, bool, error) {
	spanCtx, _, finish := r.collector.StartSpan(ctx, "repo.get_reservation")
	res, ok, err := r.inner.GetReservation(spanCtx, id)
	code := repoErrToStatus(err)
	if err == nil && !ok {
		code = http.StatusNotFound
	}
	finish(code)
	return res, ok, err
}

func (r *TracedInventoryRepository) Healthy(ctx context.Context) bool {
	return r.inner.Healthy(ctx)
}

func repoErrToStatus(err error) int {
	switch {
	case err == nil:
		return http.StatusOK
	case errors.Is(err, ErrInsufficientStock):
		return http.StatusConflict
	case errors.Is(err, ErrRepositoryUnavailable):
		return http.StatusServiceUnavailable
	default:
		return http.StatusInternalServerError
	}
}
