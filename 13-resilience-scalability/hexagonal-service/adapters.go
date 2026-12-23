package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"sync"
)

// MemoryOrderRepository es un Adaptador Saliente (Fake en memoria) que implementa OrderRepository.
type MemoryOrderRepository struct {
	mu     sync.RWMutex
	orders map[string]Order
}

func NewMemoryOrderRepository() *MemoryOrderRepository {
	return &MemoryOrderRepository{orders: make(map[string]Order)}
}

func (r *MemoryOrderRepository) Save(ctx context.Context, order Order) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.orders[order.ID] = order
	return nil
}

func (r *MemoryOrderRepository) FindByID(ctx context.Context, id string) (Order, bool, error) {
	if err := ctx.Err(); err != nil {
		return Order{}, false, err
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	ord, ok := r.orders[id]
	return ord, ok, nil
}

// FakePaymentCharger es un Adaptador Saliente determinista para probar cobros aprobados y rechazados.
type FakePaymentCharger struct {
	DeclineAll bool
}

func (f FakePaymentCharger) Charge(ctx context.Context, customerID string, amountCents int64) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if f.DeclineAll {
		return "", ErrPaymentDeclined
	}
	return "rcpt-" + customerID, nil
}

// NewHTTPOrderAdapter es un Adaptador Entrante (Inbound Driving Adapter): traduce HTTP/JSON <-> OrderService.
func NewHTTPOrderAdapter(svc *OrderService) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /orders", func(w http.ResponseWriter, r *http.Request) {
		var dto struct {
			CustomerID  string `json:"customer_id"`
			AmountCents int64  `json:"amount_cents"`
		}
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&dto); err != nil {
			http.Error(w, "invalid JSON", http.StatusBadRequest)
			return
		}

		order, err := svc.PlaceOrder(r.Context(), dto.CustomerID, dto.AmountCents)
		if err != nil {
			switch {
			case errors.Is(err, ErrInvalidOrder):
				http.Error(w, err.Error(), http.StatusBadRequest)
			case errors.Is(err, ErrPaymentDeclined):
				http.Error(w, err.Error(), http.StatusPaymentRequired)
			default:
				http.Error(w, "internal error", http.StatusInternalServerError)
			}
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id":           order.ID,
			"customer_id":  order.CustomerID,
			"amount_cents": order.AmountCents,
			"receipt_id":   order.ReceiptID,
		})
	})
	return mux
}

func main() {
	svc := NewOrderService(NewMemoryOrderRepository(), FakePaymentCharger{})
	ord, _ := svc.PlaceOrder(context.Background(), "cust-1", 2500)
	println("order:", ord.ID, "receipt:", ord.ReceiptID)
}
