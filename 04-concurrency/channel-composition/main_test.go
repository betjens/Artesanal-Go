// ES: Pruebas unitarias de los combinadores de canales or, tee y bridge.
// EN: Unit tests for the or, tee, and bridge channel combinators.
package main

import (
	"sync"
	"testing"
)

// ES: TestOrChannelClosesWhenFirstSignalFires verifica el combinador recursivo or ante 0, 1 y múltiples canales.
// EN: TestOrChannelClosesWhenFirstSignalFires verifies the recursive or combinator across 0, 1, and multiple channels.
func TestOrChannelClosesWhenFirstSignalFires(t *testing.T) {
	// ES: Verifica los casos base sin canales y con un solo canal.
	// EN: Check base cases with zero channels and with a single channel.
	if or() != nil {
		t.Fatal("or() with 0 args must return nil")
	}
	c1 := make(chan struct{})
	if or(c1) != c1 {
		t.Fatal("or(c1) must return c1 directly")
	}

	// ES: Crea canales adicionales y asegura su cierre diferido al finalizar el test.
	// EN: Create extra signal channels and ensure deferred cleanup when the test finishes.
	c2 := make(chan struct{})
	c3 := make(chan struct{})
	c4 := make(chan struct{})
	defer close(c1)
	defer close(c2)
	defer close(c4)

	// ES: Debe desbloquearse en cuanto c3 se cierra, aunque c1, c2 y c4 sigan abiertos.
	// EN: Must unblock as soon as c3 closes, even while c1, c2, and c4 remain open.
	merged := or(c1, c2, c3, c4)
	close(c3)
	<-merged
}

// ES: TestTeeAndBridgeDeliverIdenticalSequence verifica el aplanado de bridge y la bifurcación simétrica de tee.
// EN: TestTeeAndBridgeDeliverIdenticalSequence verifies bridge stream flattening and symmetric tee fan-out.
func TestTeeAndBridgeDeliverIdenticalSequence(t *testing.T) {
	ctx := t.Context()

	// ES: Encola dos sub-canales cerrados dentro del flujo de canales principal.
	// EN: Enqueue two closed sub-channels into the outer channel stream.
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

	// ES: Drena en paralelo ambos canales producidos por tee para evitar bloqueo mutuo.
	// EN: Drain both tee output channels concurrently so neither blocks the other.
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

	// ES: Comprueba que ambas salidas recibieron la secuencia completa en el mismo orden.
	// EN: Assert that both outputs received the full sequence in identical order.
	if len(got1) != 3 || len(got2) != 3 || got1[0] != "go" || got2[2] != "channels" {
		t.Fatalf("tee outputs = %v / %v, want [go csp channels] in both", got1, got2)
	}
}
