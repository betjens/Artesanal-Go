// ES: Pruebas unitarias de compatibilidad hacia atras y hacia adelante entre esquemas V1 y V2.
// EN: Unit tests for backward and forward schema compatibility between V1 and V2.
package main

import "testing"

// ES: TestBackwardAndForwardCompatibilityRoundtrip verifica la coexistencia segura de nodos V1 y V2 en un rolling upgrade.
// EN: TestBackwardAndForwardCompatibilityRoundtrip verifies safe coexistence of V1 and V2 nodes during a rolling upgrade.
func TestBackwardAndForwardCompatibilityRoundtrip(t *testing.T) {
	// ES: 1. Compatibilidad hacia atras: un consumidor nuevo V2 lee un evento historico V1 y aplica USD por defecto.
	// EN: 1. Backward compatibility: a new V2 consumer reads a historical V1 event and applies the USD default.
	oldPayload := []byte(`{"order_id":"ord-10","amount_cents":900}`)
	v2FromOld, err := DecodeAsV2(oldPayload)
	if err != nil {
		t.Fatalf("DecodeAsV2(V1) error: %v", err)
	}
	if v2FromOld.Currency != "USD" || v2FromOld.AmountCents != 900 {
		t.Fatalf("v2FromOld = %+v, want Currency=USD AmountCents=900", v2FromOld)
	}

	// ES: 2. Compatibilidad hacia adelante: un nodo V1 antiguo lee un evento V2 con currency MXN, modifica el monto y reescribe.
	// EN: 2. Forward compatibility: an old V1 node reads a V2 event with currency MXN, updates the amount, and rewrites it.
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

	// ES: Un nodo V2 posterior debe observar tanto el nuevo monto (1300) como la moneda MXN preservada.
	// EN: A downstream V2 node must observe both the updated amount (1300) and the preserved MXN currency.
	finalV2, err := DecodeAsV2(rewritten)
	if err != nil {
		t.Fatalf("DecodeAsV2(rewritten) error: %v", err)
	}
	if finalV2.AmountCents != 1300 || finalV2.Currency != "MXN" {
		t.Fatalf("lost unknown field during V1 roundtrip: %+v", finalV2)
	}
}
