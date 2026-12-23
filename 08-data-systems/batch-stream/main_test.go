// ES: Pruebas unitarias que verifican equivalencia determinista entre agregacion batch y stream.
// EN: Unit tests verifying deterministic equivalence between batch and stream aggregation.
package main

import "testing"

// ES: TestBatchAndStreamMatch comprueba que ambos modos de procesamiento producen identico estado acumulado.
// EN: TestBatchAndStreamMatch verifies that both processing modes yield identical accumulated state.
func TestBatchAndStreamMatch(t *testing.T) {
	// ES: Procesamos pedidos y reembolsos tanto en lote como a traves de un canal de streaming.
	// EN: Process orders and refunds both in batch and over a streaming channel.
	events := []Event{
		{Key: "orders", Delta: 2},
		{Key: "refunds", Delta: -1},
		{Key: "orders", Delta: 3},
	}
	batch := processBatch(events)
	stream := processStream(streamEvents(events))

	// ES: Comprobamos totales exactos y coincidencia entre ambos paradigmas.
	// EN: Verify exact totals and full agreement across both paradigms.
	if batch["orders"] != 5 || batch["refunds"] != -1 {
		t.Fatalf("batch result = %v, want orders=5 refunds=-1", batch)
	}
	if stream["orders"] != batch["orders"] || stream["refunds"] != batch["refunds"] {
		t.Fatalf("stream result = %v, batch result = %v", stream, batch)
	}
}
