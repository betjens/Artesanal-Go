// ES: Demuestra propagacion W3C Trace Context (traceparent), recoleccion jerarquica de spans en memoria y metricas expvar.
// EN: Demonstrates W3C Trace Context (traceparent) propagation, hierarchical in-memory span collection, and expvar metrics.
package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"expvar"
	"fmt"
	"net/http"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

// ES: Span representa un segmento medido dentro de una traza distribuida con jerarquia padre-hijo.
// EN: Span represents a timed operation segment within a distributed trace carrying parent-child hierarchy.
type Span struct {
	TraceID      string
	SpanID       string
	ParentSpanID string
	Operation    string
	Duration     time.Duration
	StatusCode   int
}

// ES: FakeTraceCollector almacena spans en memoria para inspeccionar trazado distribuido sin requerir un colector externo.
// EN: FakeTraceCollector stores spans in memory to inspect distributed tracing without requiring an external collector.
type FakeTraceCollector struct {
	mu    sync.Mutex
	spans []Span
}

// ES: record agrega un span finalizado a la coleccion protegida por mutex.
// EN: record appends a completed span to the mutex-protected collection.
func (c *FakeTraceCollector) record(span Span) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.spans = append(c.spans, span)
}

// ES: Spans devuelve una copia segura de todos los spans recolectados hasta el momento.
// EN: Spans returns a thread-safe copy of all spans collected so far.
func (c *FakeTraceCollector) Spans() []Span {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]Span(nil), c.spans...)
}

// ES: spanContextKey es la clave privada usada para guardar traceContext dentro de context.Context.
// EN: spanContextKey is the unexported key used to store traceContext values inside context.Context.
type spanContextKey struct{}

// ES: traceContext conserva los identificadores de traza y span activos en una cadena de llamadas.
// EN: traceContext holds the active trace and span identifiers across a call chain.
type traceContext struct {
	traceID string
	spanID  string
}

// ES: ParseTraceparent decodifica y valida una cabecera W3C Trace Context con formato 00-<32hex>-<16hex>-<2hex>.
// EN: ParseTraceparent parses and validates a W3C Trace Context header formatted as 00-<32hex>-<16hex>-<2hex>.
func ParseTraceparent(header string) (traceID, parentSpanID string, ok bool) {
	// ES: Verificar version 00, longitudes exactas de cada segmento y ausencia de identificadores completamente en cero.
	// EN: Verify version 00, exact segment lengths, valid hex encoding, and non-zero trace and span identifiers.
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
	return strings.ToLower(parts[1]), strings.ToLower(parts[2]), true
}

// ES: FormatTraceparent construye una cabecera W3C traceparent valida para peticiones HTTP salientes.
// EN: FormatTraceparent builds a valid W3C traceparent header for outbound HTTP requests.
func FormatTraceparent(traceID, spanID string) string {
	return "00-" + traceID + "-" + spanID + "-01"
}

// ES: randomHex genera una cadena hexadecimal aleatoria no nula de byteLen bytes.
// EN: randomHex generates a non-zero random hexadecimal string of byteLen bytes.
func randomHex(byteLen int) string {
	// ES: Llenar el buffer aleatorio y forzar el primer byte distinto de cero para cumplir W3C Trace Context.
	// EN: Fill the random buffer and ensure a non-zero leading byte to satisfy W3C Trace Context rules.
	buf := make([]byte, byteLen)
	_, _ = rand.Read(buf)
	if buf[0] == 0 {
		buf[0] = 1
	}
	return hex.EncodeToString(buf)
}

// ES: StartSpan inicia un span enlazado al contexto padre activo y devuelve el nuevo contexto junto a su funcion de cierre.
// EN: StartSpan starts a span linked to any active parent in ctx and returns the child context, metadata, and finish callback.
func (c *FakeTraceCollector) StartSpan(ctx context.Context, operation string) (context.Context, Span, func(int)) {
	// ES: Reutilizar el TraceID existente si hay un span padre en el contexto o iniciar una nueva traza raiz.
	// EN: Reuse the existing TraceID when a parent span is present in ctx or start a new root trace.
	var traceID, parentID string
	if parent, ok := ctx.Value(spanContextKey{}).(traceContext); ok {
		traceID = parent.traceID
		parentID = parent.spanID
	} else {
		traceID = randomHex(16)
	}

	// ES: Crear el identificador del span actual, inyectarlo en el contexto hijo y preparar el callback de medicion.
	// EN: Create the current span identifier, store it in the child context, and prepare the completion callback.
	spanID := randomHex(8)
	started := time.Now()
	childCtx := context.WithValue(ctx, spanContextKey{}, traceContext{traceID: traceID, spanID: spanID})
	meta := Span{TraceID: traceID, SpanID: spanID, ParentSpanID: parentID, Operation: operation}

	finish := func(status int) {
		meta.Duration = time.Since(started)
		meta.StatusCode = status
		c.record(meta)
	}
	return childCtx, meta, finish
}

// ES: InjectTraceparent propaga el contexto de traza activo hacia la cabecera traceparent de una peticion HTTP saliente.
// EN: InjectTraceparent propagates the active trace context into the traceparent header of an outbound HTTP request.
func InjectTraceparent(ctx context.Context, outbound *http.Request) {
	if current, ok := ctx.Value(spanContextKey{}).(traceContext); ok {
		outbound.Header.Set("traceparent", FormatTraceparent(current.traceID, current.spanID))
	}
}

// ES: ExpvarStats agrupa contadores estructurados con expvar de la biblioteca estandar e inspeccion del runtime.
// EN: ExpvarStats groups structured metrics using standard library expvar counters and runtime inspection.
type ExpvarStats struct {
	Requests        *expvar.Int
	ResponsesByCode *expvar.Map
	Goroutines      expvar.Func
}

// ES: NewExpvarStats crea instancias aisladas de contadores expvar para evitar colisiones de registro global en pruebas.
// EN: NewExpvarStats creates isolated expvar metric instances to avoid global registry collisions across tests.
func NewExpvarStats() *ExpvarStats {
	return &ExpvarStats{
		Requests:        new(expvar.Int),
		ResponsesByCode: new(expvar.Map).Init(),
		Goroutines:      expvar.Func(func() any { return runtime.NumGoroutine() }),
	}
}

// ES: codeRecorder intercepta WriteHeader para registrar el codigo de estado HTTP final de una respuesta.
// EN: codeRecorder intercepts WriteHeader to capture the final HTTP status code of a response.
type codeRecorder struct {
	http.ResponseWriter
	code int
}

// ES: WriteHeader almacena el codigo HTTP antes de delegar al ResponseWriter subyacente.
// EN: WriteHeader stores the HTTP status code before delegating to the underlying ResponseWriter.
func (r *codeRecorder) WriteHeader(status int) {
	r.code = status
	r.ResponseWriter.WriteHeader(status)
}

// ES: NewInstrumentedHandler combina exposicion de metricas expvar con trazado padre-hijo compatible con W3C.
// EN: NewInstrumentedHandler combines expvar metrics exposure with W3C-compatible parent-child request tracing.
func NewInstrumentedHandler(collector *FakeTraceCollector, stats *ExpvarStats) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /debug/vars-custom", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprintf(w, `{"total_requests":%s,"responses_by_status":%s,"goroutines":%v}`,
			stats.Requests.String(), stats.ResponsesByCode.String(), stats.Goroutines.Value())
	})

	mux.HandleFunc("GET /checkout", func(w http.ResponseWriter, r *http.Request) {
		// ES: Simular una sub-operacion interna como span hijo e inyectar traceparent hacia un servicio aguas abajo.
		// EN: Simulate an internal sub-operation as a child span and inject traceparent into a downstream request.
		dbCtx, _, finishDB := collector.StartSpan(r.Context(), "db.load_cart")
		outboundReq, err := http.NewRequestWithContext(dbCtx, http.MethodPost, "http://inventory.internal/reserve", nil)
		if err == nil {
			InjectTraceparent(dbCtx, outboundReq)
			w.Header().Set("X-Downstream-Traceparent", outboundReq.Header.Get("traceparent"))
		}
		finishDB(http.StatusOK)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"checkout":"ok"}`))
	})

	// ES: Extraer traceparent entrante, abrir el span raiz de la peticion HTTP y actualizar estadisticas expvar al terminar.
	// EN: Extract incoming traceparent, start the HTTP request span, and update expvar statistics upon completion.
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		if tid, pid, ok := ParseTraceparent(r.Header.Get("traceparent")); ok {
			ctx = context.WithValue(ctx, spanContextKey{}, traceContext{traceID: tid, spanID: pid})
		}
		spanCtx, spanMeta, finishHTTP := collector.StartSpan(ctx, r.Method+" "+r.URL.Path)
		w.Header().Set("traceparent", FormatTraceparent(spanMeta.TraceID, spanMeta.SpanID))

		rec := &codeRecorder{ResponseWriter: w, code: http.StatusOK}
		mux.ServeHTTP(rec, r.WithContext(spanCtx))

		finishHTTP(rec.code)
		stats.Requests.Add(1)
		stats.ResponsesByCode.Add(strconv.Itoa(rec.code), 1)
	})
}

// ES: main registra una traza padre-hijo de demostracion por consola e imprime el total de spans recolectados.
// EN: main records a sample parent-child CLI trace and prints the trace ID and collected span count.
func main() {
	// ES: Inicializar el colector en memoria, ejecutar un span raiz con una subtarea hija y mostrar el resumen.
	// EN: Initialize the in-memory collector, run a root span with a child subtask, and display the summary.
	collector := &FakeTraceCollector{}
	stats := NewExpvarStats()
	_ = NewInstrumentedHandler(collector, stats)
	ctx, root, finish := collector.StartSpan(context.Background(), "cli.demo")
	_, _, finishChild := collector.StartSpan(ctx, "cli.subtask")
	finishChild(200)
	finish(200)
	fmt.Printf("trace=%s spans=%d\n", root.TraceID, len(collector.Spans()))
}
