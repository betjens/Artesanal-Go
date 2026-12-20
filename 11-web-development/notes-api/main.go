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

// run carga configuracion, selecciona el almacenamiento y atiende HTTP.
func run() error {
	if err := envfile.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}

	logger := log.New(os.Stdout, "http ", log.LstdFlags)
	server := &http.Server{
		Addr:              envOr("HTTP_ADDR", ":8080"),
		Handler:           newHandler(newFakeDB(), logger),
		ReadHeaderTimeout: 5 * time.Second,
	}
	serverContext, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	serverErrors := make(chan error, 1)
	go func() {
		serverErrors <- server.ListenAndServe()
	}()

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

// envOr devuelve una variable configurada o el valor local predeterminado.
func envOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

// main informa errores de inicio o cierre del servidor.
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
