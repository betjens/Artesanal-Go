package main

import (
	"context"
	"errors"
	"testing"
	"time"
)

// TestTaskGroupCancelsSiblingsOnFirstError comprueba propagacion de errores y cancelacion inmediata.
func TestTaskGroupCancelsSiblingsOnFirstError(t *testing.T) {
	wantErr := errors.New("db query failed")
	group, _ := NewTaskGroup(context.Background())

	siblingCanceled := make(chan struct{})
	group.Go(func(context.Context) error {
		return wantErr
	})
	group.Go(func(ctx context.Context) error {
		<-ctx.Done()
		close(siblingCanceled)
		return ctx.Err()
	})

	err := group.Wait()
	if !errors.Is(err, wantErr) {
		t.Fatalf("group.Wait() = %v, want %v", err, wantErr)
	}
	<-siblingCanceled
}

// TestWorkWithHeartbeatEmitsPulsesAndResults verifica latidos por unidad de trabajo sin sleeps.
func TestWorkWithHeartbeatEmitsPulsesAndResults(t *testing.T) {
	heartbeats, results := WorkWithHeartbeat(context.Background(), []int{1, 2, 3})
	pulses := 0
	var got []int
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
	if len(got) != 3 || pulses == 0 {
		t.Fatalf("results=%v pulses=%d, want 3 results and >=1 heartbeat", got, pulses)
	}
}

// TestHedgedRequestTakesFastestValidReplicaAndCancelsSlowOnes verifica hedging sin fugas.
func TestHedgedRequestTakesFastestValidReplicaAndCancelsSlowOnes(t *testing.T) {
	slowCanceled := make(chan struct{})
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
	if err != nil || got != "replica-2-ok" {
		t.Fatalf("HedgedRequest = (%q, %v), want (\"replica-2-ok\", nil)", got, err)
	}
	<-slowCanceled
}

// TestTokenBucketBurstAndDeterministicRefill verifica el limitador con reloj controlado.
func TestTokenBucketBurstAndDeterministicRefill(t *testing.T) {
	t0 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	bucket := NewTokenBucket(2, 2, t0) // Burst 2, recarga 2 tokens/seg (1 cada 500ms).

	if !bucket.AllowAt(t0) || !bucket.AllowAt(t0) {
		t.Fatal("expected initial burst of 2 to be allowed")
	}
	if bucket.AllowAt(t0) {
		t.Fatal("expected 3rd immediate request to be rejected")
	}
	if bucket.AllowAt(t0.Add(250 * time.Millisecond)) {
		t.Fatal("expected 0.5 token after 250ms to still be rejected")
	}
	if !bucket.AllowAt(t0.Add(500 * time.Millisecond)) {
		t.Fatal("expected 1 full token refilled after 500ms to be allowed")
	}
}
