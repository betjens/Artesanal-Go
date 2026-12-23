// ES: Punto de entrada del servidor HTTP de autenticación con apagado ordenado por señales.
// EN: Entrypoint of the authentication HTTP server with signal-driven graceful shutdown.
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

// ES: main configura la dirección de escucha, arranca el servidor HTTP y gestiona el cierre limpio.
// EN: main configures the listen address, starts the HTTP server, and coordinates graceful shutdown.
func main() {
	// ES: Resuelve la dirección del servidor desde AUTH_ADDR o usa el puerto por defecto :8087.
	// EN: Resolve the server address from AUTH_ADDR or fall back to default port :8087.
	addr := os.Getenv("AUTH_ADDR")
	if addr == "" {
		addr = ":8087"
	}

	// ES: Construye el servidor HTTP con timeout de cabeceras y suscripción a señales del sistema.
	// EN: Build the HTTP server with header read timeout and OS signal subscription.
	server := &http.Server{Addr: addr, Handler: newHandler(newAuthStore()), ReadHeaderTimeout: 5 * time.Second}
	serverContext, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	serverErrors := make(chan error, 1)
	go func() {
		serverErrors <- server.ListenAndServe()
	}()

	// ES: Espera un fallo inesperado o drena conexiones en curso durante hasta 5 segundos al apagar.
	// EN: Await an unexpected failure or drain in-flight connections for up to 5 seconds on shutdown.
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
