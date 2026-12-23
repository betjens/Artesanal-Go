package main

import (
	"context"
	"errors"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func envOrDefault(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}

func main() {
	addr := envOrDefault("MICROSERVICE_ADDR", ":8092")
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	collector := NewTraceCollector(256)
	telemetry := NewServiceTelemetry()

	rawRepo := NewMemoryInventoryRepository(map[string]int{
		"SKU-GO-BOOK":     50,
		"SKU-MECH-KEYBRD": 20,
		"SKU-USB-DOCK":    15,
	})
	tracedRepo := NewTracedInventoryRepository(rawRepo, collector)
	service := NewReservationService(tracedRepo, time.Now)

	handler := NewHTTPHandler(ServerConfig{
		Service:     service,
		Collector:   collector,
		Telemetry:   telemetry,
		Logger:      logger,
		MaxInFlight: 32,
	})

	server := &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	serverCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	serverErrs := make(chan error, 1)
	go func() {
		logger.Info("observable microservice listening", "addr", addr)
		serverErrs <- server.ListenAndServe()
	}()

	select {
	case err := <-serverErrs:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	case <-serverCtx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			log.Fatal(err)
		}
		if err := <-serverErrs; err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	}
}
