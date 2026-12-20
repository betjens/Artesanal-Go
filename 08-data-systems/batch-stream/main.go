package main

import "fmt"

// Event es un cambio que se aplica a una clave del estado acumulado.
type Event struct {
	Key   string
	Delta int
}

// processBatch aplica una lista finita de eventos en una sola pasada.
func processBatch(events []Event) map[string]int {
	state := make(map[string]int)
	for _, event := range events {
		state[event.Key] += event.Delta
	}
	return state
}

// processStream consume eventos hasta que el productor cierre el canal.
func processStream(events <-chan Event) map[string]int {
	state := make(map[string]int)
	for event := range events {
		state[event.Key] += event.Delta
	}
	return state
}

// streamEvents envia la lista por un canal no bufferizado y luego lo cierra.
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

// main procesa los mismos datos en modo batch y mediante un flujo de eventos.
func main() {
	events := []Event{{Key: "orders", Delta: 2}, {Key: "orders", Delta: 3}}
	batch := processBatch(events)
	stream := processStream(streamEvents(events))
	fmt.Printf("orders: batch=%d stream=%d\n", batch["orders"], stream["orders"])
}
