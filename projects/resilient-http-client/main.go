package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"sync/atomic"
	"syscall"
	"time"
)

type demoServerState struct {
	hits atomic.Int32
}

func (s *demoServerState) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /charges", func(w http.ResponseWriter, r *http.Request) {
		attempt := s.hits.Add(1)
		idemKey := r.Header.Get("Idempotency-Key")
		traceparent := r.Header.Get("traceparent")
		if idemKey == "" || traceparent == "" {
			http.Error(w, "missing correlation headers", http.StatusBadRequest)
			return
		}
		if attempt == 1 {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusServiceUnavailable)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"error":   "temporary upstream overload",
				"attempt": attempt,
			})
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"status":          "confirmed",
			"attempt":         attempt,
			"idempotency_key": idemKey,
			"traceparent":     traceparent,
		})
	})
	return mux
}

func runDemo(ctx context.Context, out io.Writer) error {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}

	state := &demoServerState{}
	server := &http.Server{
		Handler:           state.handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	serverErrs := make(chan error, 1)
	go func() {
		serverErrs <- server.Serve(listener)
	}()

	client, err := NewResilientClient(ClientConfig{
		HTTPClient:       &http.Client{Timeout: 3 * time.Second},
		MaxAttempts:      3,
		BaseDelay:        5 * time.Millisecond,
		FailureThreshold: 4,
		OpenDuration:     5 * time.Second,
	})
	if err != nil {
		_ = server.Close()
		return err
	}

	reqBody := []byte(`{"amount_cents":4900,"currency":"EUR"}`)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "http://"+listener.Addr().String()+"/charges", bytes.NewReader(reqBody))
	if err != nil {
		_ = server.Close()
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		_ = server.Close()
		return err
	}
	payload, err := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if err != nil {
		_ = server.Close()
		return err
	}

	snap := client.Snapshot()
	_, _ = fmt.Fprintf(out, "status=%d attempts=%d retries=%d body=%s",
		resp.StatusCode, snap.AttemptsTotal, snap.RetriesTotal, string(payload))

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		return err
	}
	if serveErr := <-serverErrs; serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
		return serveErr
	}
	return nil
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := runDemo(ctx, os.Stdout); err != nil {
		log.Fatal(err)
	}
}
