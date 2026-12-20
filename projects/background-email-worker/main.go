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

type logSender struct {
	logger *slog.Logger
}

// Send registra la entrega simulada sin enviar correo por la red.
func (sender logSender) Send(_ context.Context, job emailJob) error {
	sender.logger.Info("email delivered (simulated)", "id", job.ID, "to", job.To, "subject", job.Subject)
	return nil
}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	pool := newWorkerPool(2, 16, logSender{logger: logger})
	defer pool.shutdown()
	server := &http.Server{Addr: ":8088", Handler: newHandler(pool), ReadHeaderTimeout: 5 * time.Second}
	serverContext, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	serverErrors := make(chan error, 1)
	go func() {
		serverErrors <- server.ListenAndServe()
	}()
	select {
	case err := <-serverErrors:
		if !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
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
