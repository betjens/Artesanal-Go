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

func main() {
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
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	walPath := strings.TrimSpace(os.Getenv("KV_WAL_PATH"))
	storage, err := newStoreWithWAL(8, walPath)
	if err != nil {
		log.Fatal(err)
	}
	defer func() {
		_ = storage.close()
	}()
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
