package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"
)

// ServerConfig agrupa las dependencias necesarias para componer el adaptador HTTP entrante.
type ServerConfig struct {
	Service     *ReservationService
	Collector   *TraceCollector
	Telemetry   *ServiceTelemetry
	Logger      *slog.Logger
	MaxInFlight int
}

type statusCapturingWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusCapturingWriter) WriteHeader(status int) {
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

func (w *statusCapturingWriter) Write(b []byte) (int, error) {
	if w.status == 0 {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(b)
}

type createReservationRequest struct {
	SKU        string `json:"sku"`
	CustomerID string `json:"customer_id"`
	Quantity   int    `json:"quantity"`
}

type reservationResponse struct {
	ID         string `json:"id"`
	SKU        string `json:"sku"`
	CustomerID string `json:"customer_id"`
	Quantity   int    `json:"quantity"`
	CreatedAt  string `json:"created_at"`
}

func toReservationResponse(res Reservation) reservationResponse {
	return reservationResponse{
		ID:         res.ID,
		SKU:        res.SKU,
		CustomerID: res.CustomerID,
		Quantity:   res.Quantity,
		CreatedAt:  res.CreatedAt.Format(time.RFC3339),
	}
}

// NewHTTPHandler construye el arbol de rutas HTTP con Load Shedding, trazas W3C, slog JSON y metricas.
func NewHTTPHandler(cfg ServerConfig) http.Handler {
	collector := cfg.Collector
	if collector == nil {
		collector = NewTraceCollector(128)
	}
	telemetry := cfg.Telemetry
	if telemetry == nil {
		telemetry = NewServiceTelemetry()
	}
	logger := cfg.Logger
	if logger == nil {
		logger = slog.New(slog.NewJSONHandler(io.Discard, nil))
	}
	maxInFlight := cfg.MaxInFlight
	if maxInFlight <= 0 {
		maxInFlight = 32
	}

	sem := make(chan struct{}, maxInFlight)
	withLoadShedding := func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			select {
			case sem <- struct{}{}:
				telemetry.InFlight.Add(1)
				defer func() {
					telemetry.InFlight.Add(-1)
					<-sem
				}()
				next(w, r)
			default:
				telemetry.LoadShedTotal.Add(1)
				telemetry.ExpShedded.Add(1)
				w.Header().Set("Retry-After", "1")
				writeJSON(w, http.StatusServiceUnavailable, map[string]string{
					"error": "server overloaded: load shedding active",
				})
			}
		}
	}

	mux := http.NewServeMux()

	// Liveness probe: siempre 200 OK si el proceso responde, evitando reinicios en cascada ante fallos de BD.
	mux.HandleFunc("GET /livez", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "alive"})
	})

	// Readiness probe: 200 OK solo si el repositorio de inventario esta saludable; 503 en caso contrario.
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		if !cfg.Service.Ready(r.Context()) {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "not_ready"})
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
	})

	mux.HandleFunc("GET /metrics", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
		_, _ = fmt.Fprintf(w,
			"# TYPE microservice_http_requests_total counter\nmicroservice_http_requests_total %d\n"+
				"# TYPE microservice_http_errors_total counter\nmicroservice_http_errors_total %d\n"+
				"# TYPE microservice_load_shed_total counter\nmicroservice_load_shed_total %d\n"+
				"# TYPE microservice_reservations_created_total counter\nmicroservice_reservations_created_total %d\n"+
				"# TYPE microservice_in_flight_requests gauge\nmicroservice_in_flight_requests %d\n",
			telemetry.RequestsTotal.Load(),
			telemetry.ErrorsTotal.Load(),
			telemetry.LoadShedTotal.Load(),
			telemetry.ReservationsCreated.Load(),
			telemetry.InFlight.Load(),
		)
	})

	mux.HandleFunc("GET /debug/vars-custom", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprintf(w,
			`{"requests_total":%s,"reservations_created":%s,"load_shed_total":%s,"in_flight":%d,"responses_by_status":%s}`,
			telemetry.ExpRequests.String(),
			telemetry.ExpReservations.String(),
			telemetry.ExpShedded.String(),
			telemetry.InFlight.Load(),
			telemetry.ExpResponsesCode.String(),
		)
	})

	mux.HandleFunc("GET /traces", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{
			"spans": collector.RecentSpans(),
		})
	})

	mux.HandleFunc("POST /reservations", withLoadShedding(func(w http.ResponseWriter, r *http.Request) {
		var req createReservationRequest
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON payload"})
			return
		}

		res, err := cfg.Service.CreateReservation(r.Context(), req.SKU, req.CustomerID, req.Quantity)
		if err != nil {
			switch {
			case errors.Is(err, ErrInvalidReservation):
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			case errors.Is(err, ErrInsufficientStock):
				writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
			case errors.Is(err, ErrRepositoryUnavailable):
				writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": err.Error()})
			default:
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal server error"})
			}
			return
		}

		telemetry.ReservationsCreated.Add(1)
		telemetry.ExpReservations.Add(1)
		writeJSON(w, http.StatusCreated, toReservationResponse(res))
	}))

	mux.HandleFunc("GET /reservations/{id}", withLoadShedding(func(w http.ResponseWriter, r *http.Request) {
		res, err := cfg.Service.FindReservation(r.Context(), r.PathValue("id"))
		if err != nil {
			switch {
			case errors.Is(err, ErrReservationNotFound):
				writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
			case errors.Is(err, ErrRepositoryUnavailable):
				writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": err.Error()})
			default:
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal server error"})
			}
			return
		}
		writeJSON(w, http.StatusOK, toReservationResponse(res))
	}))

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		if tid, pid, ok := ParseTraceparent(r.Header.Get("traceparent")); ok {
			ctx = ContextWithRemoteParent(ctx, tid, pid)
		}
		spanCtx, rootSpan, finishHTTP := collector.StartSpan(ctx, "HTTP "+r.Method+" "+r.URL.Path)
		w.Header().Set("traceparent", FormatTraceparent(rootSpan.TraceID, rootSpan.SpanID))

		started := time.Now()
		rec := &statusCapturingWriter{ResponseWriter: w}
		mux.ServeHTTP(rec, r.WithContext(spanCtx))
		status := rec.status
		if status == 0 {
			status = http.StatusOK
		}

		finishHTTP(status)
		telemetry.recordHTTPResult(status)
		logger.Info("http_request",
			"method", r.Method,
			"path", r.URL.Path,
			"status", status,
			"duration_us", time.Since(started).Microseconds(),
			"trace_id", rootSpan.TraceID,
			"span_id", rootSpan.SpanID,
		)
	})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
