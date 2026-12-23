// ES: Paquete main ejecuta una demostración autónoma de extremo a extremo del cliente HTTP resiliente.
// EN: Package main runs a self-contained end-to-end demonstration of the resilient HTTP client.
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

// ES: demoServerState contabiliza los intentos recibidos por el servidor local de demostración.
// EN: demoServerState counts the attempts received by the local demonstration server.
type demoServerState struct {
	hits atomic.Int32
}

// ES: handler simula un servicio de cobros que falla transitoriamente con 503 en el primer intento y confirma en el segundo.
// EN: handler simulates a billing service that transiently fails with 503 on the first attempt and confirms on the second.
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

// ES: runDemo levanta un servidor efímero en localhost, ejecuta un cobro resiliente e imprime las métricas resultantes.
// EN: runDemo starts an ephemeral localhost server, executes a resilient charge request, and prints resulting metrics.
func runDemo(ctx context.Context, out io.Writer) error {
	// ES: Abre un puerto efímero local e inicia el servidor HTTP simulado en segundo plano.
	// EN: Open a local ephemeral port and start the simulated HTTP server in the background.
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

	// ES: Configura el cliente resiliente y envía una petición POST /charges con cuerpo JSON.
	// EN: Configure the resilient client and send a POST /charges request with a JSON body.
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

	// ES: Imprime el resumen de intentos/reintentos y apaga ordenadamente el servidor local.
	// EN: Print the attempts/retries summary and gracefully shut down the local server.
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

// ES: main gestiona señales del sistema operativo y lanza la demostración sobre la salida estándar.
// EN: main handles operating system signals and runs the demonstration to standard output.
func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := runDemo(ctx, os.Stdout); err != nil {
		log.Fatal(err)
	}
}
