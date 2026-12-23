// ES: Paquete main que compara la agregacion de estado por lotes (batch) frente al procesamiento continuo por flujo (stream).
// EN: Package main comparing bounded batch state aggregation against continuous channel-based stream processing.
package main

import "fmt"

// ES: Event representa un incremento o decremento que se aplica a una clave del estado acumulado.
// EN: Event represents an increment or decrement applied to a key in the accumulated state.
type Event struct {
	Key   string
	Delta int
}

// ES: processBatch aplica una coleccion finita de eventos en memoria en una sola pasada.
// EN: processBatch applies a finite in-memory collection of events in a single pass.
func processBatch(events []Event) map[string]int {
	state := make(map[string]int)
	for _, event := range events {
		state[event.Key] += event.Delta
	}
	return state
}

// ES: processStream consume eventos incrementalmente desde un canal hasta que el productor lo cierra.
// EN: processStream consumes events incrementally from a channel until the producer closes it.
func processStream(events <-chan Event) map[string]int {
	state := make(map[string]int)
	for event := range events {
		state[event.Key] += event.Delta
	}
	return state
}

// ES: streamEvents emite la secuencia de eventos por un canal no bufferizado y lo cierra al terminar.
// EN: streamEvents emits the event sequence over an unbuffered channel and closes it upon completion.
func streamEvents(events []Event) <-chan Event {
	stream := make(chan Event)
	go func() {
		defer close(stream)
		for _, event := range events {
			stream <- event
		}
	}()
	return stream
}

// ES: main procesa exactamente los mismos eventos en modo batch y en modo stream para verificar equivalencia.
// EN: main processes the exact same events in batch mode and stream mode to verify equivalence.
func main() {
	// ES: Ejecutamos ambos motores sobre el mismo conjunto de entradas y mostramos los totales resultantes.
	// EN: Run both engines over the same input set and print the resulting totals.
	events := []Event{{Key: "orders", Delta: 2}, {Key: "orders", Delta: 3}}
	batch := processBatch(events)
	stream := processStream(streamEvents(events))
	fmt.Printf("orders: batch=%d stream=%d\n", batch["orders"], stream["orders"])
}
