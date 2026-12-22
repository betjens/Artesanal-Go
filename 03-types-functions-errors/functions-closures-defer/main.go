package main

import (
	"errors"
	"fmt"
	"time"
)

// ClientConfig modela parametros con valores predeterminados seguros y Functional Options validadas.
type ClientConfig struct {
	Timeout    time.Duration
	MaxRetries int
}

// Option modifica y valida la configuracion de un cliente al construirlo.
type Option func(*ClientConfig) error

// WithTimeout fija un timeout estrictamente positivo.
func WithTimeout(timeout time.Duration) Option {
	return func(cfg *ClientConfig) error {
		if timeout <= 0 {
			return errors.New("timeout must be positive")
		}
		cfg.Timeout = timeout
		return nil
	}
}

// WithMaxRetries fija un limite no negativo de reintentos.
func WithMaxRetries(retries int) Option {
	return func(cfg *ClientConfig) error {
		if retries < 0 {
			return errors.New("max retries cannot be negative")
		}
		cfg.MaxRetries = retries
		return nil
	}
}

// NewClientConfig aplica defaults sensatos seguidos de cualquier numero variadico de opciones.
func NewClientConfig(opts ...Option) (ClientConfig, error) {
	cfg := ClientConfig{
		Timeout:    5 * time.Second,
		MaxRetries: 2,
	}
	for _, opt := range opts {
		if opt == nil {
			continue
		}
		if err := opt(&cfg); err != nil {
			return ClientConfig{}, err
		}
	}
	return cfg, nil
}

// traceStatusBad evalua `status` inmediatamente al registrar `defer`, imprimiendo "started" en vez del estado final.
func traceStatusBad(logSink *[]string) {
	status := "started"
	defer func(captured string) {
		*logSink = append(*logSink, captured)
	}(status) // `status` se evalua AQUI ("started"), no al salir de la funcion.
	status = "completed"
}

// traceStatus usa un closure sin argumentos en `defer` para leer el valor final de `status` al salir.
func traceStatus(logSink *[]string) {
	status := "started"
	defer func() {
		*logSink = append(*logSink, status)
	}()
	status = "completed"
}

// processBatchWithScopedDefer evita acumular defers en un bucle extrayendo el alcance de cada item.
func processBatchWithScopedDefer(items []string, releaseHook func(string)) int {
	processed := 0
	processOne := func(item string) {
		defer releaseHook(item) // Se ejecuta al terminar CADA item, no al final de todo el lote.
		processed++
	}
	for _, item := range items {
		processOne(item)
	}
	return processed
}

// runSafely confina un panic inesperado de un callback externo y lo convierte en un error ordinario.
func runSafely(task func() error) (err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("recovered panic: %v", recovered)
		}
	}()
	return task()
}

func main() {
	cfg, err := NewClientConfig(WithTimeout(2*time.Second), WithMaxRetries(3))
	if err != nil {
		fmt.Println("config error:", err)
		return
	}
	var events []string
	traceStatus(&events)
	fmt.Printf("timeout=%s retries=%d final-status=%s\n", cfg.Timeout, cfg.MaxRetries, events[0])
}
