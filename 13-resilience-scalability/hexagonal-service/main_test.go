// ES: Pruebas unitarias del nucleo hexagonal aislado de HTTP y pruebas de traduccion en el adaptador HTTP entrante.
// EN: Unit tests for the hexagonal domain core isolated from HTTP and translation tests for the inbound HTTP adapter.
package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// ES: TestDomainUseCaseIndependentlyOfHTTP prueba el hexagono central directamente sin levantar transporte HTTP.
// EN: TestDomainUseCaseIndependentlyOfHTTP tests the central hexagon directly without spinning up HTTP transport.
func TestDomainUseCaseIndependentlyOfHTTP(t *testing.T) {
	// ES: Ejecutar PlaceOrder con puertos fake en memoria y verificar que la orden queda persistida.
	// EN: Execute PlaceOrder with in-memory fake ports and verify the order is persisted.
	repo := NewMemoryOrderRepository()
	svc := NewOrderService(repo, FakePaymentCharger{})

	ord, err := svc.PlaceOrder(context.Background(), "ada", 1900)
	if err != nil || ord.ID != "ord-1" || ord.ReceiptID != "rcpt-ada" {
		t.Fatalf("PlaceOrder = (%+v, %v)", ord, err)
	}
	saved, ok, err := repo.FindByID(context.Background(), "ord-1")
	if err != nil || !ok || saved.AmountCents != 1900 {
		t.Fatalf("FindByID = (%+v, %t, %v)", saved, ok, err)
	}

	// ES: Verificar que datos invalidos devuelven ErrInvalidOrder sin tocar el cargador de pagos.
	// EN: Verify that invalid inputs return ErrInvalidOrder without charging payments.
	if _, err := svc.PlaceOrder(context.Background(), "", -5); !errors.Is(err, ErrInvalidOrder) {
		t.Fatalf("invalid order error = %v, want ErrInvalidOrder", err)
	}
}

// ES: TestInboundHTTPAdapterTranslatesDomainErrors verifica que el adaptador HTTP traduzca resultados a 201 y 402.
// EN: TestInboundHTTPAdapterTranslatesDomainErrors verifies that the HTTP adapter translates outcomes to 201 and 402.
func TestInboundHTTPAdapterTranslatesDomainErrors(t *testing.T) {
	// ES: Comprobar flujo aprobado devolviendo 201 Created y el recibo en JSON.
	// EN: Verify approved flow returning 201 Created and the payment receipt in JSON.
	okHandler := NewHTTPOrderAdapter(NewOrderService(NewMemoryOrderRepository(), FakePaymentCharger{}))
	rec := httptest.NewRecorder()
	okHandler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/orders", strings.NewReader(`{"customer_id":"ana","amount_cents":500}`)))
	if rec.Code != http.StatusCreated || !strings.Contains(rec.Body.String(), `"receipt_id":"rcpt-ana"`) {
		t.Fatalf("POST /orders status/body = %d / %s", rec.Code, rec.Body.String())
	}

	// ES: Comprobar que ErrPaymentDeclined se traduce a 402 Payment Required.
	// EN: Verify that ErrPaymentDeclined maps to 402 Payment Required.
	declinedHandler := NewHTTPOrderAdapter(NewOrderService(NewMemoryOrderRepository(), FakePaymentCharger{DeclineAll: true}))
	decRec := httptest.NewRecorder()
	declinedHandler.ServeHTTP(decRec, httptest.NewRequest(http.MethodPost, "/orders", strings.NewReader(`{"customer_id":"ana","amount_cents":500}`)))
	if decRec.Code != http.StatusPaymentRequired {
		t.Fatalf("declined payment HTTP status = %d, want 402 PaymentRequired", decRec.Code)
	}
}
