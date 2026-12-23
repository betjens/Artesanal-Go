// ES: Paquete main que demuestra evolucion de esquemas con compatibilidad hacia atras y hacia adelante durante despliegues graduales.
// EN: Package main demonstrating schema evolution with backward and forward compatibility during rolling upgrades.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
)

// ES: OrderEventV1 representa el esquema inicial en nodos antiguos y preserva unknownFields para no perder campos futuros.
// EN: OrderEventV1 represents the initial schema on older nodes and preserves unknownFields so future fields are not lost.
type OrderEventV1 struct {
	OrderID       string                     `json:"order_id"`
	AmountCents   int64                      `json:"amount_cents"`
	unknownFields map[string]json.RawMessage `json:"-"`
}

// ES: OrderEventV2 evoluciona el esquema manteniendo intactos los campos V1 y agregando Currency opcional con valor por defecto.
// EN: OrderEventV2 evolves the schema by keeping V1 fields intact and adding an optional Currency with a safe default.
type OrderEventV2 struct {
	OrderID     string `json:"order_id"`
	AmountCents int64  `json:"amount_cents"`
	Currency    string `json:"currency,omitempty"`
}

// ES: DecodeAsV2 implementa compatibilidad hacia atras permitiendo que codigo nuevo V2 lea payloads V1 o V2.
// EN: DecodeAsV2 implements backward compatibility allowing new V2 code to read either V1 or V2 payloads.
func DecodeAsV2(payload []byte) (OrderEventV2, error) {
	// ES: Decodificamos el JSON y validamos invariantes de dominio basicas.
	// EN: Unmarshal the JSON payload and validate basic domain invariants.
	var event OrderEventV2
	if err := json.Unmarshal(payload, &event); err != nil {
		return OrderEventV2{}, err
	}
	if event.OrderID == "" || event.AmountCents < 0 {
		return OrderEventV2{}, errors.New("invalid order event")
	}
	// ES: Asignamos USD como valor determinista por defecto al leer registros historicos V1 sin moneda.
	// EN: Assign USD as a deterministic default when reading historical V1 records lacking currency.
	if event.Currency == "" {
		event.Currency = "USD"
	}
	return event, nil
}

// ES: DecodeAsV1PreservingUnknown implementa compatibilidad hacia adelante capturando campos futuros desconocidos por V1.
// EN: DecodeAsV1PreservingUnknown implements forward compatibility by capturing future fields unknown to V1.
func DecodeAsV1PreservingUnknown(payload []byte) (OrderEventV1, error) {
	// ES: Extraemos primero el mapa crudo de atributos JSON y luego los campos tipados de V1.
	// EN: Extract the raw JSON attribute map first and then unmarshal V1's typed fields.
	var rawFields map[string]json.RawMessage
	if err := json.Unmarshal(payload, &rawFields); err != nil {
		return OrderEventV1{}, err
	}
	var event OrderEventV1
	if err := json.Unmarshal(payload, &event); err != nil {
		return OrderEventV1{}, err
	}
	if event.OrderID == "" {
		return OrderEventV1{}, errors.New("order_id is required")
	}
	// ES: Retiramos las claves conocidas por V1 para conservar solo los atributos de esquemas posteriores.
	// EN: Remove keys known to V1 so only attributes from newer schemas remain stored.
	delete(rawFields, "order_id")
	delete(rawFields, "amount_cents")
	if len(rawFields) > 0 {
		event.unknownFields = rawFields
	}
	return event, nil
}

// ES: EncodeV1PreservingUnknown re-serializa un evento V1 reinyectando intactos los campos desconocidos de V2.
// EN: EncodeV1PreservingUnknown re-serializes a V1 event while reinjecting unknown V2 fields intact.
func EncodeV1PreservingUnknown(event OrderEventV1) ([]byte, error) {
	// ES: Combinamos los campos desconocidos preservados con los valores actualizados por V1.
	// EN: Merge preserved unknown fields with the values updated by V1.
	merged := make(map[string]any, len(event.unknownFields)+2)
	for k, raw := range event.unknownFields {
		merged[k] = raw
	}
	merged["order_id"] = event.OrderID
	merged["amount_cents"] = event.AmountCents
	return json.Marshal(merged)
}

// ES: main verifica tanto la lectura V2 de datos V1 como la preservacion de campos V2 al pasar por un nodo V1.
// EN: main verifies both V2 reading V1 data and preservation of V2 fields when passing through a V1 node.
func main() {
	// ES: Probamos compatibilidad hacia atras decodificando un evento V1 desde codigo V2.
	// EN: Test backward compatibility by decoding a V1 event from V2 code.
	v1Bytes := []byte(`{"order_id":"ord-1","amount_cents":1500}`)
	upcasted, _ := DecodeAsV2(v1Bytes)

	// ES: Probamos compatibilidad hacia adelante haciendo roundtrip de un evento V2 a traves de V1.
	// EN: Test forward compatibility by roundtripping a V2 event through V1.
	v2Bytes := []byte(`{"order_id":"ord-2","amount_cents":2500,"currency":"EUR"}`)
	v1View, _ := DecodeAsV1PreservingUnknown(v2Bytes)
	roundtrip, _ := EncodeV1PreservingUnknown(v1View)
	afterV1Touch, _ := DecodeAsV2(roundtrip)

	fmt.Printf("backward-currency=%s forward-preserved-currency=%s\n", upcasted.Currency, afterV1Touch.Currency)
}
