package main

import (
	"context"
	"errors"
)

var (
	// ErrInvalidOrder señala reglas invariantes violadas en el nucleo de dominio.
	ErrInvalidOrder = errors.New("customer_id and positive amount_cents are required")
	// ErrPaymentDeclined representa un rechazo de negocio traducido desde el puerto de pagos.
	ErrPaymentDeclined = errors.New("payment declined")
)

// Order es una entidad pura de dominio: CERO etiquetas ni imports de HTTP, SQL o proveedores cloud.
type Order struct {
	ID          string
	CustomerID  string
	AmountCents int64
	ReceiptID   string
}

// OrderRepository es un Puerto Saliente (Outbound Port) definido por el dominio, no por la base de datos.
type OrderRepository interface {
	Save(ctx context.Context, order Order) error
	FindByID(ctx context.Context, id string) (Order, bool, error)
}

// PaymentCharger es un Puerto Saliente (Outbound Port) para cobros externos.
type PaymentCharger interface {
	Charge(ctx context.Context, customerID string, amountCents int64) (receiptID string, err error)
}

// OrderService implementa el caso de uso de aplicacion dependiendo unicamente de puertos del dominio.
type OrderService struct {
	repo    OrderRepository
	charger PaymentCharger
	nextSeq int64
}

// NewOrderService inyecta los adaptadores salientes que satisfacen los puertos del dominio.
func NewOrderService(repo OrderRepository, charger PaymentCharger) *OrderService {
	return &OrderService{repo: repo, charger: charger}
}

// PlaceOrder valida invariantes del dominio, ejecuta el cobro y persiste la orden confirmada.
func (svc *OrderService) PlaceOrder(ctx context.Context, customerID string, amountCents int64) (Order, error) {
	if customerID == "" || amountCents <= 0 {
		return Order{}, ErrInvalidOrder
	}
	receipt, err := svc.charger.Charge(ctx, customerID, amountCents)
	if err != nil {
		return Order{}, err
	}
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

func itoa64(v int64) string {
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
