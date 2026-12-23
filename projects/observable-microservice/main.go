// ES: Paquete main ensambla e inicia el microservicio observable de reservas con apagado ordenado.
// EN: Package main wires and starts the observable reservation microservice with graceful shutdown.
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

// ES: envOrDefault devuelve el valor de una variable de entorno o el respaldo indicado si está vacía.
// EN: envOrDefault returns an environment variable value or the given fallback when empty.
func envOrDefault(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}

// ES: main compone los puertos, decoradores de observabilidad y servidor HTTP del microservicio.
// EN: main composes the ports, observability decorators, and HTTP server for the microservice.
func main() {
	// ES: Inicializa configuración de red, logger JSON estructurado, recolector de spans y telemetría.
	// EN: Initialize network configuration, structured JSON logger, span collector, and telemetry.
	addr := envOrDefault("MICROSERVICE_ADDR", ":8092")
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	collector := NewTraceCollector(256)
	telemetry := NewServiceTelemetry()

	// ES: Construye el repositorio en memoria decorado con trazas y el servicio de dominio.
	// EN: Build the trace-decorated in-memory repository and the domain service.
	rawRepo := NewMemoryInventoryRepository(map[string]int{
		"SKU-GO-BOOK":     50,
		"SKU-MECH-KEYBRD": 20,
		"SKU-USB-DOCK":    15,
	})
	tracedRepo := NewTracedInventoryRepository(rawRepo, collector)
	service := NewReservationService(tracedRepo, time.Now)

	// ES: Configura el manejador HTTP y los tiempos límite defensivos del servidor.
	// EN: Configure the HTTP handler and defensive server timeouts.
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

	// ES: Arranca la escucha en segundo plano y espera señal de parada para drenar tráfico activo.
	// EN: Start background listener and wait for shutdown signal to drain active traffic.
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
