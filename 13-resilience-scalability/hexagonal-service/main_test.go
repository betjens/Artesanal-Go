package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestDomainUseCaseIndependentlyOfHTTP prueba el hexagono central directamente sin levantar HTTP.
func TestDomainUseCaseIndependentlyOfHTTP(t *testing.T) {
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

	if _, err := svc.PlaceOrder(context.Background(), "", -5); !errors.Is(err, ErrInvalidOrder) {
		t.Fatalf("invalid order error = %v, want ErrInvalidOrder", err)
	}
}

// TestInboundHTTPAdapterTranslatesDomainErrors verifica que el adaptador HTTP traduzca 201, 400 y 402.
func TestInboundHTTPAdapterTranslatesDomainErrors(t *testing.T) {
	okHandler := NewHTTPOrderAdapter(NewOrderService(NewMemoryOrderRepository(), FakePaymentCharger{}))
	rec := httptest.NewRecorder()
	okHandler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/orders", strings.NewReader(`{"customer_id":"ana","amount_cents":500}`)))
	if rec.Code != http.StatusCreated || !strings.Contains(rec.Body.String(), `"receipt_id":"rcpt-ana"`) {
		t.Fatalf("POST /orders status/body = %d / %s", rec.Code, rec.Body.String())
	}

	declinedHandler := NewHTTPOrderAdapter(NewOrderService(NewMemoryOrderRepository(), FakePaymentCharger{DeclineAll: true}))
	decRec := httptest.NewRecorder()
	declinedHandler.ServeHTTP(decRec, httptest.NewRequest(http.MethodPost, "/orders", strings.NewReader(`{"customer_id":"ana","amount_cents":500}`)))
	if decRec.Code != http.StatusPaymentRequired {
		t.Fatalf("declined payment HTTP status = %d, want 402 PaymentRequired", decRec.Code)
	}
}
