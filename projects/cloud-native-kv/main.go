// ES: Punto de entrada del almacén clave-valor cloud-native con WAL opcional y cierre limpio.
// EN: Entrypoint for the cloud-native key-value store with optional WAL and graceful shutdown.
package main

import (
	"context"
	"errors"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"artesanal-go/internal/envfile"
)

// ES: main carga variables de entorno, valida KV_API_KEY, inicializa el almacén con WAL y sirve HTTP.
// EN: main loads environment config, validates KV_API_KEY, initializes the WAL-backed store, and serves HTTP.
func main() {
	// ES: Carga archivo .env opcional y exige una clave de API de al menos 32 caracteres.
	// EN: Load optional .env file and enforce an API key length of at least 32 characters.
	if err := envfile.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Fatal(err)
	}
	apiKey := os.Getenv("KV_API_KEY")
	if len(apiKey) < 32 {
		log.Fatal("KV_API_KEY must contain at least 32 characters")
	}
	address := os.Getenv("KV_ADDR")
	if address == "" {
		address = ":8085"
	}

	// ES: Inicializa logger JSON y abre el almacén particionado reproduciendo KV_WAL_PATH si existe.
	// EN: Initialize JSON logger and open the partitioned store, replaying KV_WAL_PATH when configured.
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	walPath := strings.TrimSpace(os.Getenv("KV_WAL_PATH"))
	storage, err := newStoreWithWAL(8, walPath)
	if err != nil {
		log.Fatal(err)
	}
	defer func() {
		_ = storage.close()
	}()

	// ES: Arranca el servidor HTTP y escucha señales SIGINT/SIGTERM para apagado ordenado.
	// EN: Start the HTTP server and listen for SIGINT/SIGTERM signals for graceful shutdown.
	server := &http.Server{
		Addr:              address,
		Handler:           newHandler(apiKey, storage, logger),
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
			return
		}
		log.Fatal(err)
	case <-serverContext.Done():
		shutdownContext, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownContext); err != nil {
			log.Fatal(err)
		}
		if err := <-serverErrors; !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	}
}
