// ES: Pruebas de pipelines CSP con fan-out/fan-in, cancelación temprana y futuros asíncronos.
// EN: Tests for CSP fan-out/fan-in pipelines, early cancellation, and asynchronous futures.
package main

import (
	"context"
	"errors"
	"testing"
)

// ES: TestPipelineFanOutAndFanInSumsAllElements verifica que todos los elementos crucen las etapas sin pérdidas.
// EN: TestPipelineFanOutAndFanInSumsAllElements verifies that every element traverses all stages without loss.
func TestPipelineFanOutAndFanInSumsAllElements(t *testing.T) {
	ctx := t.Context()

	// ES: Distribuye 5 enteros entre 3 instancias concurrentes de squareStage.
	// EN: Distribute 5 integers across 3 concurrent squareStage worker instances.
	in := generateConfined(ctx, 1, 2, 3, 4, 5)
	workers := []<-chan int{
		squareStage(ctx, in),
		squareStage(ctx, in),
		squareStage(ctx, in),
	}

	sum := 0
	count := 0
	for val := range fanIn(ctx, workers...) {
		sum += val
		count++
	}

	// ES: Verifica que la suma de cuadrados 1 + 4 + 9 + 16 + 25 sea exactamente 55.
	// EN: Verify that the sum of squares 1 + 4 + 9 + 16 + 25 equals 55 across 5 items.
	if count != 5 || sum != 55 {
		t.Fatalf("count=%d sum=%d, want count=5 sum=55", count, sum)
	}
}

// ES: TestPipelineEarlyCancellationStopsProducers comprueba que cancelar tras el primer dato cierre el pipeline sin bloqueos.
// EN: TestPipelineEarlyCancellationStopsProducers verifies that canceling after the first item closes the pipeline cleanly.
func TestPipelineEarlyCancellationStopsProducers(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	in := generateConfined(ctx, 10, 20, 30, 40, 50)
	merged := fanIn(ctx, squareStage(ctx, in), squareStage(ctx, in))

	// ES: Consume un único elemento válido antes de disparar la cancelación del contexto.
	// EN: Consume a single valid item before triggering context cancellation.
	first, ok := <-merged
	if !ok || first <= 0 {
		t.Fatalf("expected at least one positive squared item, got (%d, %t)", first, ok)
	}
	cancel()

	// ES: Al cancelar, merged debe cerrarse limpiamente cuando todos los reenviadores terminen.
	// EN: Upon cancellation, merged must close cleanly once all forwarders exit.
	for range merged {
	}
}

// ES: TestFutureSuccessAndContextCancellation verifica tanto la entrega exitosa como el desbloqueo por contexto cancelado.
// EN: TestFutureSuccessAndContextCancellation verifies both successful resolution and unblocking via context cancellation.
func TestFutureSuccessAndContextCancellation(t *testing.T) {
	// ES: Comprueba el camino feliz de un Future que resuelve inmediatamente.
	// EN: Check the happy path of a Future that resolves immediately.
	fut := Async(context.Background(), func(context.Context) (string, error) {
		return "ready", nil
	})
	got, err := fut.Await(context.Background())
	if err != nil || got != "ready" {
		t.Fatalf("Future.Await = (%q, %v), want (\"ready\", nil)", got, err)
	}

	// ES: Bloquea un Future lento mediante un canal de sincronización liberado con defer al salir.
	// EN: Hold a slow Future on a synchronization channel released via defer when the test finishes.
	release := make(chan struct{})
	defer close(release)
	slowFuture := Async(context.Background(), func(context.Context) (int, error) {
		<-release
		return 42, nil
	})

	// ES: Verifica que Await devuelva context.Canceled de inmediato aunque la tarea siga en curso.
	// EN: Assert that Await returns context.Canceled immediately even while the background task is still blocked.
	canceledCtx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := slowFuture.Await(canceledCtx); !errors.Is(err, context.Canceled) {
		t.Fatalf("Await on canceled context error = %v, want context.Canceled", err)
	}
}
