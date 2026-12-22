package main

import (
	"context"
	"fmt"
	"sync"
)

// generateconfined aplica confinamiento lexico: el slice y el canal de escritura solo existen
// dentro de esta funcion, exponiendo al exterior unicamente un canal de solo lectura `<-chan int`.
func generateConfined(ctx context.Context, values ...int) <-chan int {
	out := make(chan int)
	ownedCopy := append([]int(nil), values...)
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

// squareStage transforma un stream de enteros en otra etapa composable del pipeline.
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

// fanIn multiplexa N canales de entrada independientes (fan-out) en un unico canal de salida.
func fanIn(ctx context.Context, channels ...<-chan int) <-chan int {
	merged := make(chan int)
	var wg sync.WaitGroup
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

// Future representa un calculo asincrono de resultado unico integrable con context.Context.
type Future[T any] struct {
	resultCh <-chan futureResult[T]
}

type futureResult[T any] struct {
	val T
	err error
}

// Async lanza fn en segundo plano con canal bufferizado de tamano 1 para evitar fugas aunque nadie llame Await.
func Async[T any](ctx context.Context, fn func(context.Context) (T, error)) Future[T] {
	ch := make(chan futureResult[T], 1)
	go func() {
		val, err := fn(ctx)
		ch <- futureResult[T]{val: val, err: err}
		close(ch)
	}()
	return Future[T]{resultCh: ch}
}

// Await espera el resultado del Future o aborta inmediatamente si el contexto del llamador vence.
func (f Future[T]) Await(ctx context.Context) (T, error) {
	var zero T
	select {
	case <-ctx.Done():
		return zero, ctx.Err()
	case res := <-f.resultCh:
		return res.val, res.err
	}
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	source := generateConfined(ctx, 1, 2, 3, 4)
	// Fan-out: dos workers consumen de la misma fuente en paralelo.
	w1 := squareStage(ctx, source)
	w2 := squareStage(ctx, source)

	sum := 0
	for squared := range fanIn(ctx, w1, w2) {
		sum += squared
	}

	fut := Async(ctx, func(context.Context) (int, error) { return sum + 10, nil })
	finalVal, _ := fut.Await(ctx)
	fmt.Printf("squares-sum=%d future=%d\n", sum, finalVal)
}
