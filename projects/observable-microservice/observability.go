// ES: Paquete main implementa trazas compatibles con W3C Trace Context, métricas atómicas y decoradores de repositorio.
// EN: Package main implements W3C Trace Context compatible tracing, atomic metrics, and repository decorators.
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

// ES: Span modela un segmento individual de ejecución con enlace padre-hijo compatible con W3C Trace Context.
// EN: Span models an individual execution segment with W3C Trace Context compatible parent-child linkage.
type Span struct {
	TraceID      string `json:"trace_id"`
	SpanID       string `json:"span_id"`
	ParentSpanID string `json:"parent_span_id,omitempty"`
	Operation    string `json:"operation"`
	DurationUs   int64  `json:"duration_us"`
	StatusCode   int    `json:"status_code"`
}

// ES: spanCtxKey es la clave privada usada para propagar el span activo dentro de context.Context.
// EN: spanCtxKey is the private key used to propagate the active span inside context.Context.
type spanCtxKey struct{}

// ES: activeSpan conserva los identificadores de traza y span padre activos en el contexto.
// EN: activeSpan holds the active trace and parent span identifiers in the context.
type activeSpan struct {
	traceID string
	spanID  string
}

// ES: ParseTraceparent valida el formato W3C 00-<32hex-trace>-<16hex-span>-<2hex-flags>.
// EN: ParseTraceparent validates the W3C 00-<32hex-trace>-<16hex-span>-<2hex-flags> format.
func ParseTraceparent(header string) (traceID, parentSpanID string, ok bool) {
	// ES: Divide el encabezado en sus cuatro segmentos y comprueba longitudes exactas y versión 00.
	// EN: Split the header into its four segments and check exact lengths and version 00.
	parts := strings.Split(strings.TrimSpace(header), "-")
	if len(parts) != 4 || parts[0] != "00" || len(parts[1]) != 32 || len(parts[2]) != 16 || len(parts[3]) != 2 {
		return "", "", false
	}

	// ES: Verifica codificación hexadecimal válida y prohíbe identificadores completamente en cero.
	// EN: Verify valid hexadecimal encoding and forbid all-zero identifiers.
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

// ES: FormatTraceparent construye el valor W3C traceparent de salida con bandera sampled activa.
// EN: FormatTraceparent builds the outbound W3C traceparent value with the sampled flag enabled.
func FormatTraceparent(traceID, spanID string) string {
	return "00-" + traceID + "-" + spanID + "-01"
}

// ES: randomHexID genera un identificador hexadecimal aleatorio no nulo de byteLen bytes.
// EN: randomHexID generates a non-zero random hexadecimal identifier of byteLen bytes.
func randomHexID(byteLen int) string {
	// ES: Llena el búfer con entropía criptográfica y garantiza al menos un byte distinto de cero.
	// EN: Fill the buffer with cryptographic entropy and ensure at least one non-zero byte.
	buf := make([]byte, byteLen)
	_, _ = rand.Read(buf)
	if buf[0] == 0 {
		buf[0] = 1
	}
	return hex.EncodeToString(buf)
}

// ES: TraceCollector guarda en memoria una ventana circular acotada de los últimos spans recolectados.
// EN: TraceCollector keeps an in-memory bounded sliding window of recently collected spans.
type TraceCollector struct {
	mu       sync.Mutex
	maxSpans int
	spans    []Span
}

// ES: NewTraceCollector crea un recolector en memoria acotado sin variables globales.
// EN: NewTraceCollector creates a bounded in-memory collector without global variables.
func NewTraceCollector(maxSpans int) *TraceCollector {
	if maxSpans <= 0 {
		maxSpans = 128
	}
	return &TraceCollector{
		maxSpans: maxSpans,
		spans:    make([]Span, 0, maxSpans),
	}
}

// ES: ContextWithRemoteParent inyecta un contexto de traza padre extraído de una cabecera HTTP entrante.
// EN: ContextWithRemoteParent injects a parent trace context extracted from an incoming HTTP header.
func ContextWithRemoteParent(ctx context.Context, traceID, parentSpanID string) context.Context {
	return context.WithValue(ctx, spanCtxKey{}, activeSpan{traceID: traceID, spanID: parentSpanID})
}

// ES: StartSpan abre un span hijo respecto al contexto actual y devuelve una clausura para cerrarlo y registrarlo.
// EN: StartSpan opens a child span from the current context and returns a closure to finish and record it.
func (c *TraceCollector) StartSpan(ctx context.Context, operation string) (context.Context, Span, func(statusCode int)) {
	// ES: Hereda el traceID y parentID del contexto si existen o inicia una traza raíz nueva.
	// EN: Inherit traceID and parentID from context when present or start a new root trace.
	var traceID, parentID string
	if parent, ok := ctx.Value(spanCtxKey{}).(activeSpan); ok {
		traceID = parent.traceID
		parentID = parent.spanID
	} else {
		traceID = randomHexID(16)
	}
	spanID := randomHexID(8)
	started := time.Now()

	// ES: Construye los metadatos del span y propaga el nuevo span activo en el contexto derivado.
	// EN: Build span metadata and propagate the new active span in the derived context.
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

// ES: record almacena un span finalizado desplazando el más antiguo si se alcanzó la capacidad máxima.
// EN: record stores a finished span, evicting the oldest entry when maximum capacity is reached.
func (c *TraceCollector) record(span Span) {
	// ES: Protege la ventana acotada con mutex y desplaza elementos cuando está llena.
	// EN: Guard the bounded window with a mutex and shift elements when full.
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.spans) >= c.maxSpans {
		copy(c.spans, c.spans[1:])
		c.spans[len(c.spans)-1] = span
		return
	}
	c.spans = append(c.spans, span)
}

// ES: RecentSpans devuelve una copia segura para lectura concurrente de los spans almacenados.
// EN: RecentSpans returns a concurrency-safe copy of the stored spans.
func (c *TraceCollector) RecentSpans() []Span {
	// ES: Copia la tajada interna bajo exclusión mutua para evitar carreras de datos.
	// EN: Copy the internal slice under mutual exclusion to prevent data races.
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]Span, len(c.spans))
	copy(out, c.spans)
	return out
}

// ES: ServiceTelemetry agrupa contadores atómicos Prometheus y variables expvar aisladas por instancia.
// EN: ServiceTelemetry groups Prometheus atomic counters and per-instance isolated expvar variables.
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

// ES: NewServiceTelemetry inicializa contadores atómicos y objetos expvar sin tocar el registro global.
// EN: NewServiceTelemetry initializes atomic counters and expvar objects without touching the global registry.
func NewServiceTelemetry() *ServiceTelemetry {
	return &ServiceTelemetry{
		ExpRequests:      new(expvar.Int),
		ExpReservations:  new(expvar.Int),
		ExpShedded:       new(expvar.Int),
		ExpResponsesCode: new(expvar.Map).Init(),
	}
}

// ES: recordHTTPResult contabiliza la solicitud completada y acumula errores para códigos >= 400.
// EN: recordHTTPResult records a completed request and increments error totals for status codes >= 400.
func (t *ServiceTelemetry) recordHTTPResult(status int) {
	// ES: Actualiza contadores atómicos y mapas expvar según el código de respuesta HTTP.
	// EN: Update atomic counters and expvar maps according to the HTTP response status.
	t.RequestsTotal.Add(1)
	t.ExpRequests.Add(1)
	t.ExpResponsesCode.Add(strconv.Itoa(status), 1)
	if status >= 400 {
		t.ErrorsTotal.Add(1)
	}
}

// ES: TracedInventoryRepository decora un InventoryRepository emitiendo spans hijos sin acoplar el dominio.
// EN: TracedInventoryRepository decorates an InventoryRepository by emitting child spans without coupling the domain.
type TracedInventoryRepository struct {
	inner     InventoryRepository
	collector *TraceCollector
}

// ES: NewTracedInventoryRepository envuelve un repositorio de inventario con instrumentación de spans locales.
// EN: NewTracedInventoryRepository wraps an inventory repository with local span instrumentation.
func NewTracedInventoryRepository(inner InventoryRepository, collector *TraceCollector) *TracedInventoryRepository {
	return &TracedInventoryRepository{inner: inner, collector: collector}
}

// ES: Reserve abre un span hijo repo.reserve alrededor de la operación de reserva del repositorio.
// EN: Reserve opens a repo.reserve child span around the repository reservation operation.
func (r *TracedInventoryRepository) Reserve(ctx context.Context, reservation Reservation) error {
	// ES: Inicia el span de repositorio, delega la llamada y registra el código resultante.
	// EN: Start the repository span, delegate the call, and record the resulting status code.
	spanCtx, _, finish := r.collector.StartSpan(ctx, "repo.reserve")
	err := r.inner.Reserve(spanCtx, reservation)
	finish(repoErrToStatus(err))
	return err
}

// ES: GetReservation instrumenta la búsqueda de reservas registrando 404 cuando no existe coincidencia.
// EN: GetReservation instruments reservation lookup, recording 404 when no match exists.
func (r *TracedInventoryRepository) GetReservation(ctx context.Context, id string) (Reservation, bool, error) {
	// ES: Ejecuta la consulta dentro de un span hijo y traduce ausencia o error a estado semántico.
	// EN: Execute the lookup inside a child span and translate absence or error into a semantic status.
	spanCtx, _, finish := r.collector.StartSpan(ctx, "repo.get_reservation")
	res, ok, err := r.inner.GetReservation(spanCtx, id)
	code := repoErrToStatus(err)
	if err == nil && !ok {
		code = http.StatusNotFound
	}
	finish(code)
	return res, ok, err
}

// ES: Healthy delega directamente la verificación de salud al repositorio subyacente.
// EN: Healthy delegates the health check directly to the underlying repository.
func (r *TracedInventoryRepository) Healthy(ctx context.Context) bool {
	return r.inner.Healthy(ctx)
}

// ES: repoErrToStatus traduce errores del puerto de inventario a códigos de estado equivalentes para spans.
// EN: repoErrToStatus translates inventory port errors into equivalent status codes for spans.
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
