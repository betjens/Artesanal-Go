package main

import (
	"context"
	"fmt"
	"sync"
)

// or combina N canales de señalizacion y se cierra en cuanto CUALQUIERA de ellos se cierra.
func or(channels ...<-chan struct{}) <-chan struct{} {
	switch len(channels) {
	case 0:
		return nil
	case 1:
		return channels[0]
	}

	orDone := make(chan struct{})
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

// orDone encapsula la verificacion de ctx.Done() para que los consumidores iteren con un simple `for v := range`.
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

// tee bifurca cada elemento de `in` hacia dos canales de salida independientes.
// Usa variables locales puestas a `nil` dentro de `select` para deshabilitar el brazo ya entregado.
func tee[T any](ctx context.Context, in <-chan T) (<-chan T, <-chan T) {
	out1 := make(chan T)
	out2 := make(chan T)
	go func() {
		defer close(out1)
		defer close(out2)
		for val := range orDone(ctx, in) {
			ch1, ch2 := out1, out2
			for i := 0; i < 2; i++ {
				select {
				case <-ctx.Done():
					return
				case ch1 <- val:
					ch1 = nil // Un canal nil en select queda deshabilitado en la segunda vuelta.
				case ch2 <- val:
					ch2 = nil
				}
			}
		}
	}()
	return out1, out2
}

// bridge aplana secuencialmente un canal de canales `<-chan (<-chan T)` en un unico flujo continuo `<-chan T`.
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

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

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
