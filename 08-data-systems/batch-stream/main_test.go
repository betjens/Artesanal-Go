package main

import "testing"

// TestBatchAndStreamMatch comprueba que ambos modos aplican los mismos eventos.
func TestBatchAndStreamMatch(t *testing.T) {
	events := []Event{
		{Key: "orders", Delta: 2},
		{Key: "refunds", Delta: -1},
		{Key: "orders", Delta: 3},
	}
	batch := processBatch(events)
	stream := processStream(streamEvents(events))

	if batch["orders"] != 5 || batch["refunds"] != -1 {
		t.Fatalf("batch result = %v, want orders=5 refunds=-1", batch)
	}
	if stream["orders"] != batch["orders"] || stream["refunds"] != batch["refunds"] {
		t.Fatalf("stream result = %v, batch result = %v", stream, batch)
	}
}
