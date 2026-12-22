package main

import "testing"

// TestBackwardAndForwardCompatibilityRoundtrip verifica coexistencia de nodos V1 y V2 durante rolling upgrades.
func TestBackwardAndForwardCompatibilityRoundtrip(t *testing.T) {
	// 1. Backward compatibility: consumidor nuevo V2 lee evento historico V1.
	oldPayload := []byte(`{"order_id":"ord-10","amount_cents":900}`)
	v2FromOld, err := DecodeAsV2(oldPayload)
	if err != nil {
		t.Fatalf("DecodeAsV2(V1) error: %v", err)
	}
	if v2FromOld.Currency != "USD" || v2FromOld.AmountCents != 900 {
		t.Fatalf("v2FromOld = %+v, want Currency=USD AmountCents=900", v2FromOld)
	}

	// 2. Forward compatibility + preservacion en read-modify-write:
	// un nodo V1 antiguo lee un evento V2 con `currency:"MXN"`, actualiza el monto y lo vuelve a guardar.
	newPayload := []byte(`{"order_id":"ord-20","amount_cents":1200,"currency":"MXN"}`)
	v1Node, err := DecodeAsV1PreservingUnknown(newPayload)
	if err != nil {
		t.Fatalf("DecodeAsV1PreservingUnknown(V2) error: %v", err)
	}
	v1Node.AmountCents = 1300
	rewritten, err := EncodeV1PreservingUnknown(v1Node)
	if err != nil {
		t.Fatalf("EncodeV1PreservingUnknown error: %v", err)
	}

	// Un nodo V2 posterior debe ver tanto el nuevo monto (1300) como la moneda `MXN` preservada!
	finalV2, err := DecodeAsV2(rewritten)
	if err != nil {
		t.Fatalf("DecodeAsV2(rewritten) error: %v", err)
	}
	if finalV2.AmountCents != 1300 || finalV2.Currency != "MXN" {
		t.Fatalf("lost unknown field during V1 roundtrip: %+v", finalV2)
	}
}
