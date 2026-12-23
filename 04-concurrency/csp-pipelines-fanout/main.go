// ES: Pipelines CSP con confinamiento léxico, fan-out/fan-in y futuros respaldados por canales.
// EN: CSP pipelines demonstrating lexical confinement, fan-out/fan-in, and channel-backed futures.
package main

import (
	"context"
	"fmt"
	"sync"
)

// ES: generateConfined aplica confinamiento léxico ocultando el slice propietario y exponiendo solo lectura.
// EN: generateConfined applies lexical confinement by owning a defensive slice copy and exposing a read-only channel.
func generateConfined(ctx context.Context, values ...int) <-chan int {
	out := make(chan int)
	ownedCopy := append([]int(nil), values...)
	// ES: Emite cada valor del slice confinado o aborta limpiamente si el contexto se cancela.
	// EN: Emit each value from the confined slice or exit cleanly when the context is canceled.
	go func() {
		defer close(out)
		for _, v := range ownedCopy {
			select {
			case <-ctx.Done():
				return
			case out <- v:
			}
		}
	}()
	return out
}

// ES: squareStage eleva al cuadrado cada entero del flujo en una etapa componible del pipeline.
// EN: squareStage squares each integer in the stream as a composable pipeline stage.
func squareStage(ctx context.Context, in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for {
			select {
			case <-ctx.Done():
				return
			case v, ok := <-in:
				if !ok {
					return
				}
				select {
				case <-ctx.Done():
					return
				case out <- v * v:
				}
			}
		}
	}()
	return out
}

// ES: fanIn multiplexa múltiples canales de entrada concurrentes en un único canal de salida cerrado al final.
// EN: fanIn multiplexes multiple concurrent input channels into a single output channel closed upon completion.
func fanIn(ctx context.Context, channels ...<-chan int) <-chan int {
	merged := make(chan int)
	var wg sync.WaitGroup
	// ES: Define el reenviador por canal que respeta cancelación tanto al leer como al publicar.
	// EN: Define the per-channel forwarder honoring cancellation on both receive and send.
	forward := func(ch <-chan int) {
		defer wg.Done()
		for {
			select {
			case <-ctx.Done():
				return
			case v, ok := <-ch:
				if !ok {
					return
				}
				select {
				case <-ctx.Done():
					return
				case merged <- v:
				}
			}
		}
	}

	// ES: Lanza una goroutine reenviadora por canal y cierra merged únicamente cuando todas terminan.
	// EN: Spawn one forwarder goroutine per input channel and close merged only after all finish.
	wg.Add(len(channels))
	for _, ch := range channels {
		go forward(ch)
	}
	go func() {
		wg.Wait()
		close(merged)
	}()
	return merged
}

// ES: Future representa un cálculo asíncrono de resultado único integrable con context.Context.
// EN: Future represents a single-result asynchronous computation integrated with context.Context.
type Future[T any] struct {
	resultCh <-chan futureResult[T]
}

// ES: futureResult empaqueta el valor calculado junto con cualquier error producido por la tarea asíncrona.
// EN: futureResult bundles the computed value together with any error produced by the async task.
type futureResult[T any] struct {
	val T
	err error
}

// ES: Async ejecuta fn en segundo plano sobre un canal con buffer 1 para evitar fugas si nadie llama a Await.
// EN: Async runs fn in the background writing to a size-1 buffered channel to prevent leaks if Await is never called.
func Async[T any](ctx context.Context, fn func(context.Context) (T, error)) Future[T] {
	ch := make(chan futureResult[T], 1)
	go func() {
		val, err := fn(ctx)
		ch <- futureResult[T]{val: val, err: err}
		close(ch)
	}()
	return Future[T]{resultCh: ch}
}

// ES: Await espera el resultado del Future o aborta de inmediato si vence el contexto del llamador.
// EN: Await waits for the Future result or aborts immediately if the caller's context expires.
func (f Future[T]) Await(ctx context.Context) (T, error) {
	var zero T
	select {
	case <-ctx.Done():
		return zero, ctx.Err()
	case res := <-f.resultCh:
		return res.val, res.err
	}
}

// ES: main conecta una fuente confinada con dos workers en fan-out, los reúne con fan-in y encadena un Future.
// EN: main wires a confined source into two fan-out workers, merges them via fan-in, and chains a Future.
func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	source := generateConfined(ctx, 1, 2, 3, 4)
	// ES: Fan-out: dos workers consumen de la misma fuente en paralelo.
	// EN: Fan-out: two workers consume from the same source concurrently.
	w1 := squareStage(ctx, source)
	w2 := squareStage(ctx, source)

	sum := 0
	for squared := range fanIn(ctx, w1, w2) {
		sum += squared
	}

	// ES: Calcula un paso final asíncrono mediante Future y espera su resultado.
	// EN: Compute a final asynchronous step via Future and await its outcome.
	fut := Async(ctx, func(context.Context) (int, error) { return sum + 10, nil })
	finalVal, _ := fut.Await(ctx)
	fmt.Printf("squares-sum=%d future=%d\n", sum, finalVal)
}
