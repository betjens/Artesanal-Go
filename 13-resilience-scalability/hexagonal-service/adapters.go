// ES: Implementa los adaptadores entrantes (HTTP/JSON) y salientes (repositorio en memoria y pasarela fake) de la arquitectura hexagonal.
// EN: Implements the inbound (HTTP/JSON) and outbound (in-memory repository and fake gateway) adapters of the hexagonal architecture.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"sync"
)

// ES: MemoryOrderRepository es un Adaptador Saliente (Fake en memoria) que implementa OrderRepository.
// EN: MemoryOrderRepository is an Outbound Adapter (in-memory fake) that implements OrderRepository.
type MemoryOrderRepository struct {
	mu     sync.RWMutex
	orders map[string]Order
}

// ES: NewMemoryOrderRepository crea un repositorio de ordenes en memoria listo para concurrencia.
// EN: NewMemoryOrderRepository creates a concurrency-safe in-memory order repository.
func NewMemoryOrderRepository() *MemoryOrderRepository {
	return &MemoryOrderRepository{orders: make(map[string]Order)}
}

// ES: Save persiste o reemplaza una orden en memoria respetando la cancelacion del contexto.
// EN: Save persists or replaces an order in memory while honoring context cancellation.
func (r *MemoryOrderRepository) Save(ctx context.Context, order Order) error {
	// ES: Abortar si el contexto expiro antes de adquirir el candado de escritura.
	// EN: Abort if the context expired before acquiring the write lock.
	if err := ctx.Err(); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.orders[order.ID] = order
	return nil
}

// ES: FindByID busca una orden por su identificador en el mapa protegido por RWMutex.
// EN: FindByID looks up an order by its identifier in the RWMutex-protected map.
func (r *MemoryOrderRepository) FindByID(ctx context.Context, id string) (Order, bool, error) {
	// ES: Verificar cancelacion del contexto y devolver la orden si se encuentra registrada.
	// EN: Check context cancellation and return the order if present in storage.
	if err := ctx.Err(); err != nil {
		return Order{}, false, err
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	ord, ok := r.orders[id]
	return ord, ok, nil
}

// ES: FakePaymentCharger es un Adaptador Saliente determinista para probar cobros aprobados y rechazados.
// EN: FakePaymentCharger is a deterministic Outbound Adapter for testing approved and declined charges.
type FakePaymentCharger struct {
	DeclineAll bool
}

// ES: Charge simula un cargo externo devolviendo un recibo determinista o ErrPaymentDeclined.
// EN: Charge simulates an external payment returning a deterministic receipt or ErrPaymentDeclined.
func (f FakePaymentCharger) Charge(ctx context.Context, customerID string, amountCents int64) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if f.DeclineAll {
		return "", ErrPaymentDeclined
	}
	return "rcpt-" + customerID, nil
}

// ES: NewHTTPOrderAdapter es un Adaptador Entrante (Inbound Driving Adapter): traduce HTTP/JSON <-> OrderService.
// EN: NewHTTPOrderAdapter is an Inbound Driving Adapter that translates HTTP/JSON <-> OrderService.
func NewHTTPOrderAdapter(svc *OrderService) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /orders", func(w http.ResponseWriter, r *http.Request) {
		// ES: Decodificar el DTO de transporte HTTP sin acoplar etiquetas JSON a la entidad de dominio.
		// EN: Decode the HTTP transport DTO without coupling JSON tags onto the pure domain entity.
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

		// ES: Invocar el caso de uso del dominio y traducir errores del negocio a codigos de estado HTTP.
		// EN: Invoke the domain use case and translate domain errors into HTTP status codes.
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

		// ES: Serializar la respuesta exitosa con codigo 201 Created.
		// EN: Serialize the successful response with 201 Created status.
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

// ES: main ensambla el servicio hexagonal con adaptadores en memoria y ejecuta una compra de ejemplo.
// EN: main wires the hexagonal service with in-memory adapters and executes a sample order placement.
func main() {
	svc := NewOrderService(NewMemoryOrderRepository(), FakePaymentCharger{})
	ord, _ := svc.PlaceOrder(context.Background(), "cust-1", 2500)
	println("order:", ord.ID, "receipt:", ord.ReceiptID)
}
