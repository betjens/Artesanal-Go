// ES: Arranque del servicio HTTP y pool de workers en segundo plano para entrega de correo.
// EN: Bootstrap of the HTTP service and background worker pool for email delivery.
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

// ES: logSender implementa emailSender escribiendo entregas simuladas en logs estructurados JSON.
// EN: logSender implements emailSender by writing simulated deliveries to structured JSON logs.
type logSender struct {
	logger *slog.Logger
}

// ES: Send registra la entrega simulada del correo sin realizar tráfico de red externo.
// EN: Send logs the simulated email delivery without performing external network traffic.
func (sender logSender) Send(_ context.Context, job emailJob) error {
	sender.logger.Info("email delivered (simulated)", "id", job.ID, "to", job.To, "subject", job.Subject)
	return nil
}

// ES: main inicializa el pool acotado de workers, expone la API HTTP y drena trabajos al apagar.
// EN: main initializes the bounded worker pool, serves the HTTP API, and drains jobs on shutdown.
func main() {
	// ES: Obtiene la dirección de escucha desde WORKER_ADDR o usa :8088 por defecto.
	// EN: Read the listen address from WORKER_ADDR or default to :8088.
	addr := os.Getenv("WORKER_ADDR")
	if addr == "" {
		addr = ":8088"
	}

	// ES: Inicia el logger JSON, el pool de 2 workers con cola de 16 elementos y el servidor HTTP.
	// EN: Start the JSON logger, the 2-worker pool with a 16-slot queue, and the HTTP server.
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	pool := newWorkerPool(2, 16, logSender{logger: logger})
	defer pool.shutdown()
	server := &http.Server{Addr: addr, Handler: newHandler(pool), ReadHeaderTimeout: 5 * time.Second}
	serverContext, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	serverErrors := make(chan error, 1)
	go func() {
		serverErrors <- server.ListenAndServe()
	}()

	// ES: Coordina el apagado ordenado cerrando HTTP antes de drenar el pool en defer.
	// EN: Coordinate graceful shutdown by closing HTTP before draining the worker pool via defer.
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
