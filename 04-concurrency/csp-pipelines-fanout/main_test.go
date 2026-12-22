package main

import (
	"context"
	"errors"
	"testing"
)

// TestPipelineFanOutAndFanInSumsAllElements verifica composicion de etapas y multiplexado.
func TestPipelineFanOutAndFanInSumsAllElements(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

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
	// 1 + 4 + 9 + 16 + 25 = 55
	if count != 5 || sum != 55 {
		t.Fatalf("count=%d sum=%d, want count=5 sum=55", count, sum)
	}
}

// TestPipelineEarlyCancellationStopsProducers comprueba que cancelar tras el primer dato no filtra ni bloquea.
func TestPipelineEarlyCancellationStopsProducers(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	in := generateConfined(ctx, 10, 20, 30, 40, 50)
	merged := fanIn(ctx, squareStage(ctx, in), squareStage(ctx, in))

	first, ok := <-merged
	if !ok || first <= 0 {
		t.Fatalf("expected at least one positive squared item, got (%d, %t)", first, ok)
	}
	cancel()
	// Al cancelar, `merged` debe cerrarse limpiamente cuando los forwarders terminen.
	for range merged {
	}
}

// TestFutureSuccessAndContextCancellation verifica el patron Future con canal bufferizado 1.
func TestFutureSuccessAndContextCancellation(t *testing.T) {
	fut := Async(context.Background(), func(context.Context) (string, error) {
		return "ready", nil
	})
	got, err := fut.Await(context.Background())
	if err != nil || got != "ready" {
		t.Fatalf("Future.Await = (%q, %v), want (\"ready\", nil)", got, err)
	}

	release := make(chan struct{})
	defer close(release)
	slowFuture := Async(context.Background(), func(context.Context) (int, error) {
		<-release
		return 42, nil
	})

	canceledCtx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := slowFuture.Await(canceledCtx); !errors.Is(err, context.Canceled) {
		t.Fatalf("Await on canceled context error = %v, want context.Canceled", err)
	}
}
