// ES: Punto de entrada de la API de notas con carga de entorno y apagado ordenado ante senales del sistema.
// EN: Entry point for the notes API featuring environment loading and graceful shutdown on OS signals.
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"artesanal-go/internal/envfile"
)

// ES: run carga configuracion, inicializa el servidor HTTP y coordina el cierre limpio (graceful shutdown).
// EN: run loads configuration, initializes the HTTP server, and coordinates graceful shutdown.
func run() error {
	// ES: Cargar archivo .env opcional y construir el servidor HTTP con ReadHeaderTimeout.
	// EN: Load optional .env file and build the HTTP server with ReadHeaderTimeout.
	if err := envfile.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}

	logger := log.New(os.Stdout, "http ", log.LstdFlags)
	server := &http.Server{
		Addr:              envOr("HTTP_ADDR", ":8080"),
		Handler:           newHandler(newFakeDB(), logger),
		ReadHeaderTimeout: 5 * time.Second,
	}

	// ES: Escuchar senales SIGINT/SIGTERM y arrancar ListenAndServe en una goroutine dedicada.
	// EN: Listen for SIGINT/SIGTERM signals and start ListenAndServe in a dedicated goroutine.
	serverContext, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	serverErrors := make(chan error, 1)
	go func() {
		serverErrors <- server.ListenAndServe()
	}()

	// ES: Esperar un fallo inmediato o drenar conexiones activas con timeout al recibir senal de parada.
	// EN: Await an immediate server error or drain active connections with a timeout on shutdown signal.
	select {
	case err := <-serverErrors:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-serverContext.Done():
		shutdownContext, cancelShutdown := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancelShutdown()
		if err := server.Shutdown(shutdownContext); err != nil {
			return err
		}
		err := <-serverErrors
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	}
}

// ES: envOr devuelve una variable configurada o el valor local predeterminado.
// EN: envOr returns a configured environment variable or the local fallback default.
func envOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

// ES: main informa errores fatales de inicio o cierre del servidor.
// EN: main logs fatal server startup or shutdown errors.
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
