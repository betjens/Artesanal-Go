package main

import (
	"encoding/json"
	"errors"
	"fmt"
)

// OrderEventV1 representa el esquema inicial desplegado en consumidores antiguos.
// Conserva `unknownFields` para no destruir datos de versiones futuras durante un ciclo read-modify-write.
type OrderEventV1 struct {
	OrderID       string                     `json:"order_id"`
	AmountCents   int64                      `json:"amount_cents"`
	unknownFields map[string]json.RawMessage `json:"-"`
}

// OrderEventV2 evoluciona el esquema de forma compatible:
// mantiene los campos V1 intactos y agrega `Currency` opcional con default seguro `"USD"`.
type OrderEventV2 struct {
	OrderID     string `json:"order_id"`
	AmountCents int64  `json:"amount_cents"`
	Currency    string `json:"currency,omitempty"`
}

// DecodeAsV2 (Backward Compatibility: codigo nuevo leyendo datos viejos V1 o nuevos V2).
func DecodeAsV2(payload []byte) (OrderEventV2, error) {
	var event OrderEventV2
	if err := json.Unmarshal(payload, &event); err != nil {
		return OrderEventV2{}, err
	}
	if event.OrderID == "" || event.AmountCents < 0 {
		return OrderEventV2{}, errors.New("invalid order event")
	}
	if event.Currency == "" {
		event.Currency = "USD" // Default determinista cuando lee registros V1 historicos.
	}
	return event, nil
}

// DecodeAsV1PreservingUnknown (Forward Compatibility: codigo viejo V1 leyendo datos nuevos V2
// y preservando campos desconocidos si necesita volver a guardar o reenviar el registro).
func DecodeAsV1PreservingUnknown(payload []byte) (OrderEventV1, error) {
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
	delete(rawFields, "order_id")
	delete(rawFields, "amount_cents")
	if len(rawFields) > 0 {
		event.unknownFields = rawFields
	}
	return event, nil
}

// EncodeV1PreservingUnknown re-serializa V1 reinyectando intactos los campos V2 que V1 aun no comprende.
func EncodeV1PreservingUnknown(event OrderEventV1) ([]byte, error) {
	merged := make(map[string]any, len(event.unknownFields)+2)
	for k, raw := range event.unknownFields {
		merged[k] = raw
	}
	merged["order_id"] = event.OrderID
	merged["amount_cents"] = event.AmountCents
	return json.Marshal(merged)
}

func main() {
	v1Bytes := []byte(`{"order_id":"ord-1","amount_cents":1500}`)
	upcasted, _ := DecodeAsV2(v1Bytes)

	v2Bytes := []byte(`{"order_id":"ord-2","amount_cents":2500,"currency":"EUR"}`)
	v1View, _ := DecodeAsV1PreservingUnknown(v2Bytes)
	roundtrip, _ := EncodeV1PreservingUnknown(v1View)
	afterV1Touch, _ := DecodeAsV2(roundtrip)

	fmt.Printf("backward-currency=%s forward-preserved-currency=%s\n", upcasted.Currency, afterV1Touch.Currency)
}
