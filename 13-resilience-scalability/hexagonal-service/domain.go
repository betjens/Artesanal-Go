// ES: Define las entidades puras, puertos salientes y casos de uso del nucleo de dominio sin dependencias de transporte ni almacenamiento.
// EN: Defines pure entities, outbound ports, and use cases of the domain core free of transport or storage dependencies.
package main

import (
	"context"
	"errors"
)

// ES: Errores de negocio del dominio traducidos por los adaptadores entrantes.
// EN: Domain business errors translated by inbound driving adapters.
var (
	// ES: ErrInvalidOrder senala reglas invariantes violadas en el nucleo de dominio.
	// EN: ErrInvalidOrder signals violated invariant rules in the domain core.
	ErrInvalidOrder = errors.New("customer_id and positive amount_cents are required")
	// ES: ErrPaymentDeclined representa un rechazo de negocio traducido desde el puerto de pagos.
	// EN: ErrPaymentDeclined represents a business decline translated from the payment port.
	ErrPaymentDeclined = errors.New("payment declined")
)

// ES: Order es una entidad pura de dominio: CERO etiquetas ni imports de HTTP, SQL o proveedores cloud.
// EN: Order is a pure domain entity: ZERO tags or imports from HTTP, SQL, or cloud providers.
type Order struct {
	ID          string
	CustomerID  string
	AmountCents int64
	ReceiptID   string
}

// ES: OrderRepository es un Puerto Saliente (Outbound Port) definido por el dominio, no por la base de datos.
// EN: OrderRepository is an Outbound Port defined by the domain rather than by the database layer.
type OrderRepository interface {
	Save(ctx context.Context, order Order) error
	FindByID(ctx context.Context, id string) (Order, bool, error)
}

// ES: PaymentCharger es un Puerto Saliente (Outbound Port) para cobros externos.
// EN: PaymentCharger is an Outbound Port for external payment processing.
type PaymentCharger interface {
	Charge(ctx context.Context, customerID string, amountCents int64) (receiptID string, err error)
}

// ES: OrderService implementa el caso de uso de aplicacion dependiendo unicamente de puertos del dominio.
// EN: OrderService implements the application use case depending solely on domain ports.
type OrderService struct {
	repo    OrderRepository
	charger PaymentCharger
	nextSeq int64
}

// ES: NewOrderService inyecta los adaptadores salientes que satisfacen los puertos del dominio.
// EN: NewOrderService injects the outbound adapters that satisfy the domain ports.
func NewOrderService(repo OrderRepository, charger PaymentCharger) *OrderService {
	return &OrderService{repo: repo, charger: charger}
}

// ES: PlaceOrder valida invariantes del dominio, ejecuta el cobro y persiste la orden confirmada.
// EN: PlaceOrder validates domain invariants, executes the payment charge, and persists the confirmed order.
func (svc *OrderService) PlaceOrder(ctx context.Context, customerID string, amountCents int64) (Order, error) {
	// ES: Validar invariantes de entrada antes de interactuar con puertos externos.
	// EN: Validate input invariants before interacting with external ports.
	if customerID == "" || amountCents <= 0 {
		return Order{}, ErrInvalidOrder
	}
	receipt, err := svc.charger.Charge(ctx, customerID, amountCents)
	if err != nil {
		return Order{}, err
	}

	// ES: Construir la entidad confirmada con su recibo y guardarla a traves del repositorio.
	// EN: Construct the confirmed entity with its receipt and save it through the repository port.
	svc.nextSeq++
	order := Order{
		ID:          "ord-" + itoa64(svc.nextSeq),
		CustomerID:  customerID,
		AmountCents: amountCents,
		ReceiptID:   receipt,
	}
	if err := svc.repo.Save(ctx, order); err != nil {
		return Order{}, err
	}
	return order, nil
}

// ES: itoa64 convierte un entero no negativo a base 10 sin depender de paquetes de formato externos.
// EN: itoa64 converts a non-negative integer to base 10 without relying on external formatting packages.
func itoa64(v int64) string {
	// ES: Manejar el caso cero y extraer digitos decimales de derecha a izquierda en un buffer fijo.
	// EN: Handle the zero case and extract decimal digits right-to-left into a fixed buffer.
	if v == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for v > 0 {
		i--
		buf[i] = byte('0' + v%10)
		v /= 10
	}
	return string(buf[i:])
}
