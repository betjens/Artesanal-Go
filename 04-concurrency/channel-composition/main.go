// ES: Composición declarativa de canales con los combinadores or, orDone, tee y bridge.
// EN: Declarative channel composition using the or, orDone, tee, and bridge combinators.
package main

import (
	"context"
	"fmt"
	"sync"
)

// ES: or combina N canales de señalización y se cierra en cuanto cualquiera de ellos se cierra.
// EN: or combines N signal channels and closes as soon as any one of them closes.
func or(channels ...<-chan struct{}) <-chan struct{} {
	// ES: Casos base de la recursión cuando hay cero o un único canal de entrada.
	// EN: Base cases of recursion when zero or a single input channel is provided.
	switch len(channels) {
	case 0:
		return nil
	case 1:
		return channels[0]
	}

	orDone := make(chan struct{})
	// ES: Lanza una goroutine que espera la primera señal y cierra orDone para propagar la cancelación al árbol.
	// EN: Launch a goroutine that awaits the first signal and closes orDone to propagate cancellation across the tree.
	go func() {
		defer close(orDone)
		switch len(channels) {
		case 2:
			select {
			case <-channels[0]:
			case <-channels[1]:
			}
		default:
			select {
			case <-channels[0]:
			case <-channels[1]:
			case <-channels[2]:
			case <-or(append(channels[3:], orDone)...):
			}
		}
	}()
	return orDone
}

// ES: orDone encapsula la verificación de ctx.Done() para que los consumidores iteren con un simple for-range.
// EN: orDone encapsulates ctx.Done() checks so consumers can iterate using a plain for-range loop.
func orDone[T any](ctx context.Context, in <-chan T) <-chan T {
	out := make(chan T)
	go func() {
		defer close(out)
		for {
			select {
			case <-ctx.Done():
				return
			case val, ok := <-in:
				if !ok {
					return
				}
				select {
				case <-ctx.Done():
				case out <- val:
				}
			}
		}
	}()
	return out
}

// ES: tee bifurca cada elemento de entrada hacia dos canales de salida independientes usando canales nil en select.
// EN: tee splits each input item into two independent output channels using nil channels inside select.
func tee[T any](ctx context.Context, in <-chan T) (<-chan T, <-chan T) {
	out1 := make(chan T)
	out2 := make(chan T)
	// ES: Copia cada valor leído hacia ambas salidas, anulando cada copia local tras su envío para no repetirlo.
	// EN: Copy each read value to both outputs, nil-ing each local channel variable after send so it does not fire twice.
	go func() {
		defer close(out1)
		defer close(out2)
		for val := range orDone(ctx, in) {
			ch1, ch2 := out1, out2
			for range 2 {
				select {
				case <-ctx.Done():
					return
				case ch1 <- val:
					// ES: Un canal nil en select queda deshabilitado en la segunda iteración.
					// EN: A nil channel in select is disabled on the second iteration.
					ch1 = nil
				case ch2 <- val:
					ch2 = nil
				}
			}
		}
	}()
	return out1, out2
}

// ES: bridge aplana secuencialmente un canal de canales en un único flujo continuo de valores.
// EN: bridge sequentially flattens a channel of channels into a single continuous stream of values.
func bridge[T any](ctx context.Context, chanStream <-chan (<-chan T)) <-chan T {
	out := make(chan T)
	go func() {
		defer close(out)
		for {
			var stream <-chan T
			select {
			case <-ctx.Done():
				return
			case maybeStream, ok := <-chanStream:
				if !ok {
					return
				}
				stream = maybeStream
			}
			for val := range orDone(ctx, stream) {
				select {
				case <-ctx.Done():
					return
				case out <- val:
				}
			}
		}
	}()
	return out
}

// ES: main demuestra la composición de bridge y tee drenando dos sub-flujos en paralelo.
// EN: main demonstrates composing bridge and tee by draining two substreams in parallel.
func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// ES: Construye y cierra una secuencia de dos sub-canales con enteros de prueba.
	// EN: Build and close a sequence of two sub-channels seeded with sample integers.
	streams := make(chan (<-chan int), 2)
	s1 := make(chan int, 2)
	s1 <- 1
	s1 <- 2
	close(s1)
	s2 := make(chan int, 1)
	s2 <- 3
	close(s2)
	streams <- s1
	streams <- s2
	close(streams)

	// ES: Conecta bridge con tee y consume ambas ramas concurrentemente con WaitGroup.
	// EN: Pipe bridge into tee and consume both branches concurrently using a WaitGroup.
	left, right := tee(ctx, bridge(ctx, streams))
	var sumLeft, sumRight int
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for v := range left {
			sumLeft += v
		}
	}()
	go func() {
		defer wg.Done()
		for v := range right {
			sumRight += v
		}
	}()
	wg.Wait()
	fmt.Printf("tee+bridge sums=(%d,%d)\n", sumLeft, sumRight)
}
