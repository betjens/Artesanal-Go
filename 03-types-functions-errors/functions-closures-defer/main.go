// ES: Patrones de funciones en Go: Functional Options, closures, evaluacion de defer, alcance en bucles y recover.
// EN: Go function patterns: Functional Options, closures, defer evaluation, loop-scoped defer, and recover.
package main

import (
	"errors"
	"fmt"
	"time"
)

// ES: ClientConfig modela parametros con valores predeterminados seguros y Functional Options validadas.
// EN: ClientConfig models parameters with safe default values and validated Functional Options.
type ClientConfig struct {
	// ES: Timeout define el tiempo maximo permitido por operacion.
	// EN: Timeout defines the maximum duration allowed per operation.
	Timeout time.Duration
	// ES: MaxRetries define cuantos reintentos adicionales se permiten ante fallos transitorios.
	// EN: MaxRetries defines how many extra retries are permitted on transient failures.
	MaxRetries int
}

// ES: Option modifica y valida la configuracion de un cliente al construirlo.
// EN: Option modifies and validates a client configuration during construction.
type Option func(*ClientConfig) error

// ES: WithTimeout fija un timeout estrictamente positivo.
// EN: WithTimeout sets a strictly positive timeout.
func WithTimeout(timeout time.Duration) Option {
	return func(cfg *ClientConfig) error {
		if timeout <= 0 {
			return errors.New("timeout must be positive")
		}
		cfg.Timeout = timeout
		return nil
	}
}

// ES: WithMaxRetries fija un limite no negativo de reintentos.
// EN: WithMaxRetries sets a non-negative retry limit.
func WithMaxRetries(retries int) Option {
	return func(cfg *ClientConfig) error {
		if retries < 0 {
			return errors.New("max retries cannot be negative")
		}
		cfg.MaxRetries = retries
		return nil
	}
}

// ES: NewClientConfig aplica valores predeterminados sensatos seguidos de opciones variadicas.
// EN: NewClientConfig applies sensible defaults followed by variadic options.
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

// ES: traceStatusBad evalua status inmediatamente al registrar defer, capturando "started" en vez del estado final.
// EN: traceStatusBad evaluates status immediately when registering defer, capturing "started" instead of the final state.
func traceStatusBad(logSink *[]string) {
	status := "started"
	// ES: El argumento status se evalua en este instante ("started") y no al salir de la funcion.
	// EN: The status argument is evaluated right here ("started") rather than when leaving the function.
	defer func(captured string) {
		*logSink = append(*logSink, captured)
	}(status)
	status = "completed"
}

// ES: traceStatus usa un closure sin argumentos en defer para leer el valor final de status al salir.
// EN: traceStatus uses a zero-argument closure in defer to read the final value of status upon return.
func traceStatus(logSink *[]string) {
	status := "started"
	defer func() {
		*logSink = append(*logSink, status)
	}()
	status = "completed"
}

// ES: processBatchWithScopedDefer evita acumular defers en un bucle aislando el alcance de cada elemento.
// EN: processBatchWithScopedDefer avoids accumulating defers in a loop by isolating each item's scope.
func processBatchWithScopedDefer(items []string, releaseHook func(string)) int {
	processed := 0
	// ES: Encapsulamos cada iteracion en una funcion auxiliar para que defer se ejecute al terminar cada item.
	// EN: Wrap each iteration in a helper closure so defer runs right after each item finishes.
	processOne := func(item string) {
		defer releaseHook(item)
		processed++
	}
	for _, item := range items {
		processOne(item)
	}
	return processed
}

// ES: runSafely confina un panic inesperado de un callback externo y lo convierte en un error ordinario.
// EN: runSafely confines an unexpected panic from an external callback and converts it into a regular error.
func runSafely(task func() error) (err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("recovered panic: %v", recovered)
		}
	}()
	return task()
}

// ES: main construye una configuracion validada con Functional Options y registra la traza diferida.
// EN: main builds a validated configuration with Functional Options and records the deferred status trace.
func main() {
	// ES: Aplicamos opciones funcionales personalizadas y verificamos que no haya error de validacion.
	// EN: Apply custom functional options and verify that no validation error occurs.
	cfg, err := NewClientConfig(WithTimeout(2*time.Second), WithMaxRetries(3))
	if err != nil {
		fmt.Println("config error:", err)
		return
	}

	// ES: Ejecutamos traceStatus para demostrar la captura por referencia en un closure diferido.
	// EN: Run traceStatus to demonstrate capture-by-reference inside a deferred closure.
	var events []string
	traceStatus(&events)
	fmt.Printf("timeout=%s retries=%d final-status=%s\n", cfg.Timeout, cfg.MaxRetries, events[0])
}
