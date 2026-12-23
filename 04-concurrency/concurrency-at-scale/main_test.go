// ES: Pruebas deterministas de TaskGroup, WorkWithHeartbeat, HedgedRequest y TokenBucket.
// EN: Deterministic tests for TaskGroup, WorkWithHeartbeat, HedgedRequest, and TokenBucket.
package main

import (
	"context"
	"errors"
	"testing"
	"time"
)

// ES: TestTaskGroupCancelsSiblingsOnFirstError comprueba la propagación del primer error y la cancelación de tareas hermanas.
// EN: TestTaskGroupCancelsSiblingsOnFirstError verifies first-error propagation and sibling task cancellation.
func TestTaskGroupCancelsSiblingsOnFirstError(t *testing.T) {
	wantErr := errors.New("db query failed")
	group, _ := NewTaskGroup(context.Background())

	// ES: Lanza una tarea que falla de inmediato y otra que bloquea hasta recibir la cancelación del grupo.
	// EN: Launch one task that fails immediately and another that blocks until group cancellation fires.
	siblingCanceled := make(chan struct{})
	group.Go(func(context.Context) error {
		return wantErr
	})
	group.Go(func(ctx context.Context) error {
		<-ctx.Done()
		close(siblingCanceled)
		return ctx.Err()
	})

	// ES: Verifica que Wait devuelva el error original y que la goroutine hermana haya terminado.
	// EN: Verify that Wait returns the original error and that the sibling goroutine exited cleanly.
	err := group.Wait()
	if !errors.Is(err, wantErr) {
		t.Fatalf("group.Wait() = %v, want %v", err, wantErr)
	}
	<-siblingCanceled
}

// ES: TestWorkWithHeartbeatEmitsPulsesAndResults verifica el flujo de latidos y resultados sin usar time.Sleep.
// EN: TestWorkWithHeartbeatEmitsPulsesAndResults verifies heartbeat pulses and results without using time.Sleep.
func TestWorkWithHeartbeatEmitsPulsesAndResults(t *testing.T) {
	heartbeats, results := WorkWithHeartbeat(context.Background(), []int{1, 2, 3})
	pulses := 0
	var got []int

	// ES: Multiplexa lecturas poniendo cada canal a nil al cerrarse hasta agotar ambos flujos.
	// EN: Multiplex reads by nil-ing each channel upon closure until both streams are drained.
	for results != nil || heartbeats != nil {
		select {
		case _, ok := <-heartbeats:
			if !ok {
				heartbeats = nil
				continue
			}
			pulses++
		case val, ok := <-results:
			if !ok {
				results = nil
				continue
			}
			got = append(got, val)
		}
	}

	// ES: Confirma que llegaron los 3 resultados esperados y al menos un pulso de vida.
	// EN: Confirm all 3 expected results arrived along with at least one liveness pulse.
	if len(got) != 3 || pulses == 0 {
		t.Fatalf("results=%v pulses=%d, want 3 results and >=1 heartbeat", got, pulses)
	}
}

// ES: TestHedgedRequestTakesFastestValidReplicaAndCancelsSlowOnes verifica hedging con descarte de fallos y cancelación.
// EN: TestHedgedRequestTakesFastestValidReplicaAndCancelsSlowOnes verifies hedging with error fallback and cancellation.
func TestHedgedRequestTakesFastestValidReplicaAndCancelsSlowOnes(t *testing.T) {
	slowCanceled := make(chan struct{})
	// ES: Combina una réplica fallida, una exitosa inmediata y una lenta que observa ctx.Done().
	// EN: Combine a failing replica, an immediate healthy replica, and a slow one watching ctx.Done().
	got, err := HedgedRequest(
		context.Background(),
		func(context.Context) (string, error) {
			return "", errors.New("replica-1 error")
		},
		func(context.Context) (string, error) {
			return "replica-2-ok", nil
		},
		func(ctx context.Context) (string, error) {
			<-ctx.Done()
			close(slowCanceled)
			return "", ctx.Err()
		},
	)

	// ES: Verifica el valor ganador y espera confirmación de cancelación de la réplica lenta.
	// EN: Assert the winning response and await cancellation confirmation from the slow replica.
	if err != nil || got != "replica-2-ok" {
		t.Fatalf("HedgedRequest = (%q, %v), want (\"replica-2-ok\", nil)", got, err)
	}
	<-slowCanceled
}

// ES: TestTokenBucketBurstAndDeterministicRefill verifica ráfaga inicial y recarga exacta con tiempo sintético.
// EN: TestTokenBucketBurstAndDeterministicRefill verifies initial burst and exact refill using synthetic timestamps.
func TestTokenBucketBurstAndDeterministicRefill(t *testing.T) {
	t0 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	// ES: Configura ráfaga de 2 tokens y recarga de 2 tokens/segundo (1 token cada 500 ms).
	// EN: Configure a burst of 2 tokens and a refill rate of 2 tokens/second (1 token every 500 ms).
	bucket := NewTokenBucket(2, 2, t0)

	if !bucket.AllowAt(t0) || !bucket.AllowAt(t0) {
		t.Fatal("expected initial burst of 2 to be allowed")
	}
	if bucket.AllowAt(t0) {
		t.Fatal("expected 3rd immediate request to be rejected")
	}

	// ES: Verifica rechazo con medio token a los 250 ms y aceptación con 1 token completo a los 500 ms.
	// EN: Verify rejection at 250 ms (0.5 token) and acceptance at 500 ms (1 full token refilled).
	if bucket.AllowAt(t0.Add(250 * time.Millisecond)) {
		t.Fatal("expected 0.5 token after 250ms to still be rejected")
	}
	if !bucket.AllowAt(t0.Add(500 * time.Millisecond)) {
		t.Fatal("expected 1 full token refilled after 500ms to be allowed")
	}
}
