package main

import (
	"context"
	"sync"
	"testing"
)

// TestOrChannelClosesWhenFirstSignalFires verifica el combinador recursivo `or`.
func TestOrChannelClosesWhenFirstSignalFires(t *testing.T) {
	if or() != nil {
		t.Fatal("or() with 0 args must return nil")
	}
	c1 := make(chan struct{})
	if or(c1) != c1 {
		t.Fatal("or(c1) must return c1 directly")
	}
	c2 := make(chan struct{})
	c3 := make(chan struct{})
	c4 := make(chan struct{})
	defer close(c1)
	defer close(c2)
	defer close(c4)

	merged := or(c1, c2, c3, c4)
	close(c3)
	<-merged // Debe desbloquearse en cuanto c3 se cierra, aunque c1, c2 y c4 sigan abiertos.
}

// TestTeeAndBridgeDeliverIdenticalSequence verifica bridge de sub-streams y tee con nil-channels.
func TestTeeAndBridgeDeliverIdenticalSequence(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	chanStream := make(chan (<-chan string), 2)
	for _, words := range [][]string{{"go", "csp"}, {"channels"}} {
		sub := make(chan string, len(words))
		for _, w := range words {
			sub <- w
		}
		close(sub)
		chanStream <- sub
	}
	close(chanStream)

	out1, out2 := tee(ctx, bridge(ctx, chanStream))
	var got1, got2 []string
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for w := range out1 {
			got1 = append(got1, w)
		}
	}()
	go func() {
		defer wg.Done()
		for w := range out2 {
			got2 = append(got2, w)
		}
	}()
	wg.Wait()

	if len(got1) != 3 || len(got2) != 3 || got1[0] != "go" || got2[2] != "channels" {
		t.Fatalf("tee outputs = %v / %v, want [go csp channels] in both", got1, got2)
	}
}
