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

// Span representa un segmento medido dentro de una traza distribuida con jerarquia padre-hijo.
type Span struct {
	TraceID      string
	SpanID       string
	ParentSpanID string
	Operation    string
	Duration     time.Duration
	StatusCode   int
}

// FakeTraceCollector almacena spans en memoria para estudiar e inspeccionar trazado distribuido
// sin exigir un collector OpenTelemetry / Jaeger externo (AUDIT.md Seccion 0.4).
type FakeTraceCollector struct {
	mu    sync.Mutex
	spans []Span
}

func (c *FakeTraceCollector) record(span Span) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.spans = append(c.spans, span)
}

// Spans devuelve una copia de todos los spans recolectados hasta el momento.
func (c *FakeTraceCollector) Spans() []Span {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]Span(nil), c.spans...)
}

type spanContextKey struct{}

type traceContext struct {
	traceID string
	spanID  string
}

// ParseTraceparent decodifica la cabecera estandar W3C Trace Context: `00-<32hex-trace>-<16hex-span>-<2hex-flags>`.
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
	return strings.ToLower(parts[1]), strings.ToLower(parts[2]), true
}

// FormatTraceparent construye una cabecera W3C `traceparent` valida para llamadas HTTP salientes.
func FormatTraceparent(traceID, spanID string) string {
	return "00-" + traceID + "-" + spanID + "-01"
}

func randomHex(byteLen int) string {
	buf := make([]byte, byteLen)
	_, _ = rand.Read(buf)
	if buf[0] == 0 {
		buf[0] = 1 // Garantiza que nunca sea todo ceros (invalido en W3C Trace Context).
	}
	return hex.EncodeToString(buf)
}

// StartSpan inicia un span hijo enlazado al span activo en `ctx` y devuelve una funcion `finish(statusCode)`.
func (c *FakeTraceCollector) StartSpan(ctx context.Context, operation string) (context.Context, Span, func(int)) {
	var traceID, parentID string
	if parent, ok := ctx.Value(spanContextKey{}).(traceContext); ok {
		traceID = parent.traceID
		parentID = parent.spanID
	} else {
		traceID = randomHex(16)
	}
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

// InjectTraceparent propaga el contexto de traza activo hacia una peticion HTTP saliente.
func InjectTraceparent(ctx context.Context, outbound *http.Request) {
	if current, ok := ctx.Value(spanContextKey{}).(traceContext); ok {
		outbound.Header.Set("traceparent", FormatTraceparent(current.traceID, current.spanID))
	}
}

// ExpvarStats agrupa metricas estructuradas con `expvar` de la biblioteca estandar (Let's Go Further Cap. 15).
type ExpvarStats struct {
	Requests        *expvar.Int
	ResponsesByCode *expvar.Map
	Goroutines      expvar.Func
}

// NewExpvarStats crea contadores `expvar` sin registrarlos en el mapa global para evitar colisiones en tests.
func NewExpvarStats() *ExpvarStats {
	return &ExpvarStats{
		Requests:        new(expvar.Int),
		ResponsesByCode: new(expvar.Map).Init(),
		Goroutines:      expvar.Func(func() any { return runtime.NumGoroutine() }),
	}
}

type codeRecorder struct {
	http.ResponseWriter
	code int
}

func (r *codeRecorder) WriteHeader(status int) {
	r.code = status
	r.ResponseWriter.WriteHeader(status)
}

// NewInstrumentedHandler combina metricas `expvar` (`/debug/vars-custom`) con recoleccion de spans padre-hijo.
func NewInstrumentedHandler(collector *FakeTraceCollector, stats *ExpvarStats) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /debug/vars-custom", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprintf(w, `{"total_requests":%s,"responses_by_status":%s,"goroutines":%v}`,
			stats.Requests.String(), stats.ResponsesByCode.String(), stats.Goroutines.Value())
	})

	mux.HandleFunc("GET /checkout", func(w http.ResponseWriter, r *http.Request) {
		// Simula una sub-operacion interna (ej. consulta a almacenamiento) como span hijo del request HTTP!
		_, _, finishDB := collector.StartSpan(r.Context(), "db.load_cart")
		finishDB(http.StatusOK)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"checkout":"ok"}`))
	})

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

func main() {
	collector := &FakeTraceCollector{}
	stats := NewExpvarStats()
	_ = NewInstrumentedHandler(collector, stats)
	ctx, root, finish := collector.StartSpan(context.Background(), "cli.demo")
	_, _, finishChild := collector.StartSpan(ctx, "cli.subtask")
	finishChild(200)
	finish(200)
	fmt.Printf("trace=%s spans=%d\n", root.TraceID, len(collector.Spans()))
}
