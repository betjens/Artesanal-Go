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

var (
	// ErrCircuitOpen indica que el disyuntor rechaza llamadas temporalmente para proteger al destino degradado.
	ErrCircuitOpen = errors.New("circuit breaker is open")
	// ErrInvalidConfig indica parametros invalidos al construir el cliente resiliente.
	ErrInvalidConfig = errors.New("maxAttempts and failureThreshold must be >= 1 and durations >= 0")
)

type traceContextKey struct{}

// WithTraceparent asocia un encabezado W3C traceparent entrante al contexto para propagarlo aguas abajo.
func WithTraceparent(ctx context.Context, traceparent string) context.Context {
	return context.WithValue(ctx, traceContextKey{}, traceparent)
}

// ParseTraceparent valida y extrae traceID (32 hex) y spanID (16 hex) segun W3C Trace Context nivel 1.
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

// FormatTraceparent serializa un encabezado W3C traceparent con sampled flag 01.
func FormatTraceparent(traceID, spanID string) string {
	return "00-" + traceID + "-" + spanID + "-01"
}

func randomHexNonZero(byteLen int) string {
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

// ClientMetrics encapsula contadores atomicos de observabilidad sin estado global mutable.
type ClientMetrics struct {
	AttemptsTotal      atomic.Uint64
	RetriesTotal       atomic.Uint64
	SuccessTotal       atomic.Uint64
	CircuitShortTotal  atomic.Uint64
	TransientFailTotal atomic.Uint64
}

// MetricsSnapshot captura una vista inmutable de los contadores del cliente.
type MetricsSnapshot struct {
	AttemptsTotal      uint64
	RetriesTotal       uint64
	SuccessTotal       uint64
	CircuitShortTotal  uint64
	TransientFailTotal uint64
}

// ClientConfig configura reintentos, backoff, circuit breaker y reloj inyectable de ResilientClient.
type ClientConfig struct {
	HTTPClient       *http.Client
	MaxAttempts      int
	BaseDelay        time.Duration
	FailureThreshold int
	OpenDuration     time.Duration
	Now              func() time.Time
}

type circuitBreaker struct {
	mu               sync.Mutex
	failures         int
	failureThreshold int
	openDuration     time.Duration
	openUntil        time.Time
}

func (cb *circuitBreaker) allow(now time.Time) bool {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	if !cb.openUntil.IsZero() {
		if now.Before(cb.openUntil) {
			return false
		}
		// Ventana de enfriamiento cumplida: permite sonda half-open.
		cb.openUntil = time.Time{}
		cb.failures = cb.failureThreshold - 1
	}
	return true
}

func (cb *circuitBreaker) recordSuccess() {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	cb.failures = 0
	cb.openUntil = time.Time{}
}

func (cb *circuitBreaker) recordFailure(now time.Time) {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	cb.failures++
	if cb.failures >= cb.failureThreshold {
		cb.openUntil = now.Add(cb.openDuration)
	}
}

// ResilientClient envuelve *http.Client con backoff cancelable, circuit breaker y propagacion de cabeceras.
type ResilientClient struct {
	httpClient  *http.Client
	maxAttempts int
	baseDelay   time.Duration
	now         func() time.Time
	breaker     circuitBreaker
	metrics     ClientMetrics
}

// NewResilientClient valida la configuracion y construye un ResilientClient aislado.
func NewResilientClient(cfg ClientConfig) (*ResilientClient, error) {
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

// Snapshot devuelve las metricas acumuladas por esta instancia de cliente.
func (c *ResilientClient) Snapshot() MetricsSnapshot {
	return MetricsSnapshot{
		AttemptsTotal:      c.metrics.AttemptsTotal.Load(),
		RetriesTotal:       c.metrics.RetriesTotal.Load(),
		SuccessTotal:       c.metrics.SuccessTotal.Load(),
		CircuitShortTotal:  c.metrics.CircuitShortTotal.Load(),
		TransientFailTotal: c.metrics.TransientFailTotal.Load(),
	}
}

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

func bufferBody(req *http.Request) ([]byte, error) {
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

// Do ejecuta la solicitud HTTP con propagacion de Idempotency-Key y traceparent, circuit breaker y reintentos.
func (c *ResilientClient) Do(req *http.Request) (*http.Response, error) {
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
			// Respuestas 2xx/3xx y errores de cliente no reintentables (400/401/404) no abren el disyuntor.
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
		// Si la ultima falla abrio el circuit breaker, cortamos inmediatamente sin esperar backoff inutil.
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
