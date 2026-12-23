// ES: Paquete main inicia el servidor HTTP de movies-api con apagado ordenado por señales.
// EN: Package main starts the movies-api HTTP server with signal-driven graceful shutdown.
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
)

// ES: main configura la dirección de escucha, arranca el servidor HTTP y gestiona su cierre limpio.
// EN: main configures the listen address, starts the HTTP server, and handles graceful shutdown.
func main() {
	// ES: Resuelve la dirección desde MOVIES_ADDR o usa el puerto predeterminado :8086.
	// EN: Resolve the listen address from MOVIES_ADDR or fall back to default port :8086.
	addr := os.Getenv("MOVIES_ADDR")
	if addr == "" {
		addr = ":8086"
	}

	// ES: Construye el servidor HTTP y registra la escucha de señales del sistema operativo.
	// EN: Build the HTTP server and register operating system signal notifications.
	server := &http.Server{Addr: addr, Handler: newHandler(newMemoryStore()), ReadHeaderTimeout: 5 * time.Second}
	serverContext, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	serverErrors := make(chan error, 1)
	go func() {
		serverErrors <- server.ListenAndServe()
	}()

	// ES: Espera un fallo inesperado de arranque o una señal para drenar conexiones activas.
	// EN: Wait for an unexpected startup failure or a termination signal to drain active connections.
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
