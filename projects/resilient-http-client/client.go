// ES: Paquete main implementa un cliente HTTP resiliente con reintentos, circuit breaker, idempotencia y trazas W3C.
// EN: Package main implements a resilient HTTP client with retries, circuit breaker, idempotency, and W3C tracing.
package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// ES: Errores centinela devueltos por la construcción y ejecución del cliente HTTP resiliente.
// EN: Sentinel errors returned when constructing and executing the resilient HTTP client.
var (
	// ES: ErrCircuitOpen indica que el disyuntor rechaza llamadas temporalmente para proteger al destino degradado.
	// EN: ErrCircuitOpen indicates that the circuit breaker temporarily rejects calls to protect a degraded upstream.
	ErrCircuitOpen = errors.New("circuit breaker is open")
	// ES: ErrInvalidConfig indica parámetros inválidos al construir el cliente resiliente.
	// EN: ErrInvalidConfig indicates invalid parameters when building the resilient client.
	ErrInvalidConfig = errors.New("maxAttempts and failureThreshold must be >= 1 and durations >= 0")
)

// ES: traceContextKey es la clave privada para almacenar un encabezado traceparent en context.Context.
// EN: traceContextKey is the private key used to store a traceparent header in context.Context.
type traceContextKey struct{}

// ES: WithTraceparent asocia un encabezado W3C traceparent entrante al contexto para propagarlo aguas abajo.
// EN: WithTraceparent attaches an incoming W3C traceparent header to the context for downstream propagation.
func WithTraceparent(ctx context.Context, traceparent string) context.Context {
	return context.WithValue(ctx, traceContextKey{}, traceparent)
}

// ES: ParseTraceparent valida y extrae traceID (32 hex) y spanID (16 hex) según W3C Trace Context nivel 1.
// EN: ParseTraceparent validates and extracts traceID (32 hex) and spanID (16 hex) per W3C Trace Context level 1.
func ParseTraceparent(header string) (traceID, parentSpanID string, ok bool) {
	// ES: Comprueba estructura de cuatro segmentos separados por guion y versión 00.
	// EN: Check four hyphen-separated segments and version 00 structure.
	parts := strings.Split(strings.TrimSpace(header), "-")
	if len(parts) != 4 || parts[0] != "00" || len(parts[1]) != 32 || len(parts[2]) != 16 || len(parts[3]) != 2 {
		return "", "", false
	}

	// ES: Valida que traceID, spanID y flags sean hexadecimales válidos y no completamente ceros.
	// EN: Validate that traceID, spanID, and flags are valid hex and not all zeros.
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

// ES: FormatTraceparent serializa un encabezado W3C traceparent con bandera sampled 01.
// EN: FormatTraceparent serializes a W3C traceparent header with sampled flag 01.
func FormatTraceparent(traceID, spanID string) string {
	return "00-" + traceID + "-" + spanID + "-01"
}

// ES: randomHexNonZero genera una cadena hexadecimal aleatoria de byteLen bytes que nunca es todo ceros.
// EN: randomHexNonZero generates a random hex string of byteLen bytes guaranteed not to be all zeros.
func randomHexNonZero(byteLen int) string {
	// ES: Obtiene bytes aleatorios criptográficos y corrige el caso degenerado de todos los bytes en cero.
	// EN: Read cryptographic random bytes and fix the degenerate all-zero byte case.
	buf := make([]byte, byteLen)
	_, _ = rand.Read(buf)
	allZero := true
	for _, b := range buf {
		if b != 0 {
			allZero = false
			break
		}
	}
	if allZero {
		buf[0] = 1
	}
	return hex.EncodeToString(buf)
}

// ES: ClientMetrics encapsula contadores atómicos de observabilidad sin estado global mutable.
// EN: ClientMetrics encapsulates atomic observability counters without mutable global state.
type ClientMetrics struct {
	AttemptsTotal      atomic.Uint64
	RetriesTotal       atomic.Uint64
	SuccessTotal       atomic.Uint64
	CircuitShortTotal  atomic.Uint64
	TransientFailTotal atomic.Uint64
}

// ES: MetricsSnapshot captura una vista inmutable de los contadores acumulados del cliente.
// EN: MetricsSnapshot captures an immutable view of the client's accumulated counters.
type MetricsSnapshot struct {
	AttemptsTotal      uint64
	RetriesTotal       uint64
	SuccessTotal       uint64
	CircuitShortTotal  uint64
	TransientFailTotal uint64
}

// ES: ClientConfig configura reintentos, backoff, circuit breaker y reloj inyectable de ResilientClient.
// EN: ClientConfig configures retries, backoff, circuit breaker, and injectable clock for ResilientClient.
type ClientConfig struct {
	HTTPClient       *http.Client
	MaxAttempts      int
	BaseDelay        time.Duration
	FailureThreshold int
	OpenDuration     time.Duration
	Now              func() time.Time
}

// ES: circuitBreaker mantiene el conteo de fallos consecutivos y la ventana temporal de circuito abierto.
// EN: circuitBreaker tracks consecutive failures and the open-circuit cooldown window.
type circuitBreaker struct {
	mu               sync.Mutex
	failures         int
	failureThreshold int
	openDuration     time.Duration
	openUntil        time.Time
}

// ES: allow indica si una llamada puede ejecutarse o si debe rechazarse por circuito abierto.
// EN: allow reports whether a call may proceed or must be rejected due to an open circuit.
func (cb *circuitBreaker) allow(now time.Time) bool {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	if !cb.openUntil.IsZero() {
		if now.Before(cb.openUntil) {
			return false
		}
		// ES: Ventana de enfriamiento cumplida: permite una sonda half-open.
		// EN: Cooldown window elapsed: allow a half-open probe request.
		cb.openUntil = time.Time{}
		cb.failures = cb.failureThreshold - 1
	}
	return true
}

// ES: recordSuccess restablece el contador de fallos y cierra completamente el disyuntor.
// EN: recordSuccess resets the failure counter and fully closes the circuit breaker.
func (cb *circuitBreaker) recordSuccess() {
	// ES: Limpia fallos acumulados y marca de apertura bajo exclusión mutua.
	// EN: Clear accumulated failures and open timestamp under mutual exclusion.
	cb.mu.Lock()
	defer cb.mu.Unlock()
	cb.failures = 0
	cb.openUntil = time.Time{}
}

// ES: recordFailure incrementa los fallos consecutivos y abre el disyuntor al alcanzar el umbral configurado.
// EN: recordFailure increments consecutive failures and opens the breaker once the configured threshold is reached.
func (cb *circuitBreaker) recordFailure(now time.Time) {
	// ES: Incrementa el conteo bajo cerrojo y agenda openUntil si llega a failureThreshold.
	// EN: Increment count under lock and schedule openUntil when failureThreshold is reached.
	cb.mu.Lock()
	defer cb.mu.Unlock()
	cb.failures++
	if cb.failures >= cb.failureThreshold {
		cb.openUntil = now.Add(cb.openDuration)
	}
}

// ES: ResilientClient envuelve *http.Client con backoff cancelable, circuit breaker y propagación de cabeceras.
// EN: ResilientClient wraps *http.Client with cancelable backoff, circuit breaker, and header propagation.
type ResilientClient struct {
	httpClient  *http.Client
	maxAttempts int
	baseDelay   time.Duration
	now         func() time.Time
	breaker     circuitBreaker
	metrics     ClientMetrics
}

// ES: NewResilientClient valida la configuración y construye un ResilientClient aislado.
// EN: NewResilientClient validates configuration and constructs an isolated ResilientClient.
func NewResilientClient(cfg ClientConfig) (*ResilientClient, error) {
	// ES: Verifica invariantes numéricas y asigna cliente HTTP y reloj por defecto si son nulos.
	// EN: Check numeric invariants and assign default HTTP client and clock when nil.
	if cfg.MaxAttempts < 1 || cfg.FailureThreshold < 1 || cfg.BaseDelay < 0 || cfg.OpenDuration < 0 {
		return nil, ErrInvalidConfig
	}
	hc := cfg.HTTPClient
	if hc == nil {
		hc = &http.Client{Timeout: 5 * time.Second}
	}
	nowFn := cfg.Now
	if nowFn == nil {
		nowFn = time.Now
	}
	return &ResilientClient{
		httpClient:  hc,
		maxAttempts: cfg.MaxAttempts,
		baseDelay:   cfg.BaseDelay,
		now:         nowFn,
		breaker: circuitBreaker{
			failureThreshold: cfg.FailureThreshold,
			openDuration:     cfg.OpenDuration,
		},
	}, nil
}

// ES: Snapshot devuelve las métricas acumuladas por esta instancia de cliente.
// EN: Snapshot returns the metrics accumulated by this client instance.
func (c *ResilientClient) Snapshot() MetricsSnapshot {
	return MetricsSnapshot{
		AttemptsTotal:      c.metrics.AttemptsTotal.Load(),
		RetriesTotal:       c.metrics.RetriesTotal.Load(),
		SuccessTotal:       c.metrics.SuccessTotal.Load(),
		CircuitShortTotal:  c.metrics.CircuitShortTotal.Load(),
		TransientFailTotal: c.metrics.TransientFailTotal.Load(),
	}
}

// ES: isRetryableStatus identifica códigos HTTP transitorios aptos para reintento (429, 502, 503 y 504).
// EN: isRetryableStatus identifies transient HTTP status codes eligible for retry (429, 502, 503, and 504).
func isRetryableStatus(statusCode int) bool {
	switch statusCode {
	case http.StatusTooManyRequests,
		http.StatusBadGateway,
		http.StatusServiceUnavailable,
		http.StatusGatewayTimeout:
		return true
	default:
		return false
	}
}

// ES: resolveTraceID extrae el traceID desde la solicitud o su contexto, o genera uno nuevo si no existe.
// EN: resolveTraceID extracts the traceID from the request or its context, or generates a new one if absent.
func (c *ResilientClient) resolveTraceID(req *http.Request) string {
	if tid, _, ok := ParseTraceparent(req.Header.Get("traceparent")); ok {
		return tid
	}
	if fromCtx, ok := req.Context().Value(traceContextKey{}).(string); ok {
		if tid, _, valid := ParseTraceparent(fromCtx); valid {
			return tid
		}
	}
	return randomHexNonZero(16)
}

// ES: bufferBody captura en memoria los bytes del cuerpo HTTP para poder reproducirlo en cada reintento.
// EN: bufferBody buffers the HTTP request body bytes in memory so they can be replayed across retries.
func bufferBody(req *http.Request) ([]byte, error) {
	// ES: Omite lectura si no hay cuerpo; usa GetBody si está definido o consume req.Body una sola vez.
	// EN: Skip reading when body is empty; use GetBody if available or read req.Body once.
	if req.Body == nil || req.Body == http.NoBody {
		return nil, nil
	}
	if req.GetBody != nil {
		rc, err := req.GetBody()
		if err != nil {
			return nil, err
		}
		defer rc.Close()
		return io.ReadAll(rc)
	}
	defer req.Body.Close()
	return io.ReadAll(req.Body)
}

// ES: Do ejecuta la solicitud HTTP con propagación de Idempotency-Key y traceparent, circuit breaker y reintentos.
// EN: Do executes the HTTP request with Idempotency-Key and traceparent propagation, circuit breaker, and retries.
func (c *ResilientClient) Do(req *http.Request) (*http.Response, error) {
	// ES: Verifica el contexto inicial, almacena el cuerpo para reintentos y fija claves de correlación.
	// EN: Check initial context, buffer the body for retries, and establish correlation keys.
	ctx := req.Context()
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	bodyBytes, err := bufferBody(req)
	if err != nil {
		return nil, err
	}

	idempotencyKey := strings.TrimSpace(req.Header.Get("Idempotency-Key"))
	if idempotencyKey == "" {
		idempotencyKey = "idem-" + randomHexNonZero(16)
	}
	traceID := c.resolveTraceID(req)

	var lastResp *http.Response
	var lastErr error

	// ES: Ejecuta hasta maxAttempts intentos consultando el circuit breaker antes de cada envío.
	// EN: Execute up to maxAttempts attempts while checking the circuit breaker before each dispatch.
	for attempt := 0; attempt < c.maxAttempts; attempt++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if !c.breaker.allow(c.now()) {
			c.metrics.CircuitShortTotal.Add(1)
			return nil, ErrCircuitOpen
		}
		if attempt > 0 {
			c.metrics.RetriesTotal.Add(1)
		}
		c.metrics.AttemptsTotal.Add(1)

		attemptReq := req.Clone(ctx)
		if bodyBytes != nil {
			attemptReq.Body = io.NopCloser(bytes.NewReader(bodyBytes))
			attemptReq.ContentLength = int64(len(bodyBytes))
		}
		attemptReq.Header.Set("Idempotency-Key", idempotencyKey)
		attemptReq.Header.Set("traceparent", FormatTraceparent(traceID, randomHexNonZero(8)))

		resp, doErr := c.httpClient.Do(attemptReq)
		if doErr != nil {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			c.metrics.TransientFailTotal.Add(1)
			c.breaker.recordFailure(c.now())
			lastErr = doErr
		} else if isRetryableStatus(resp.StatusCode) {
			c.metrics.TransientFailTotal.Add(1)
			c.breaker.recordFailure(c.now())
			lastResp = resp
			lastErr = nil
		} else {
			// ES: Respuestas 2xx/3xx y errores 4xx no reintentables no abren el disyuntor.
			// EN: 2xx/3xx responses and non-retryable 4xx client errors do not trip the circuit breaker.
			if resp.StatusCode < 500 {
				c.breaker.recordSuccess()
			}
			if resp.StatusCode >= 200 && resp.StatusCode < 400 {
				c.metrics.SuccessTotal.Add(1)
			}
			return resp, nil
		}

		if attempt+1 == c.maxAttempts {
			break
		}
		// ES: Si la última falla abrió el circuit breaker, corta de inmediato sin esperar backoff inútil.
		// EN: If the latest failure tripped the circuit breaker, short-circuit immediately without waiting backoff.
		if !c.breaker.allow(c.now()) {
			if lastResp != nil {
				_, _ = io.Copy(io.Discard, lastResp.Body)
				_ = lastResp.Body.Close()
			}
			c.metrics.CircuitShortTotal.Add(1)
			return nil, ErrCircuitOpen
		}

		if lastResp != nil {
			_, _ = io.Copy(io.Discard, lastResp.Body)
			_ = lastResp.Body.Close()
			lastResp = nil
		}

		wait := c.baseDelay << attempt
		if err := waitWithContext(ctx, wait); err != nil {
			return nil, err
		}
	}

	if lastErr != nil {
		return nil, lastErr
	}
	return lastResp, nil
}

// ES: waitWithContext espera la duración de backoff indicada o aborta de inmediato si el contexto se cancela.
// EN: waitWithContext waits for the given backoff duration or aborts immediately if the context is canceled.
func waitWithContext(ctx context.Context, delay time.Duration) error {
	if delay <= 0 {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
			return nil
		}
	}
	timer := time.NewTimer(delay)
	select {
	case <-ctx.Done():
		if !timer.Stop() {
			select {
			case <-timer.C:
			default:
			}
		}
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
