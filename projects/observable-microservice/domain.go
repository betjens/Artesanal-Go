package main

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

var (
	// ErrInvalidReservation indica datos de entrada fuera de las invariantes del dominio.
	ErrInvalidReservation = errors.New("sku, customer_id and positive quantity are required")
	// ErrInsufficientStock indica que el catalogo no dispone de unidades suficientes para el SKU solicitado.
	ErrInsufficientStock = errors.New("insufficient inventory stock for requested sku")
	// ErrReservationNotFound indica que el identificador consultado no existe.
	ErrReservationNotFound = errors.New("reservation not found")
	// ErrRepositoryUnavailable traduce fallos de conectividad o degradacion del almacenamiento subyacente.
	ErrRepositoryUnavailable = errors.New("inventory repository temporarily unavailable")
)

// Reservation es una entidad pura del nucleo de dominio sin acoplamiento a HTTP ni almacenamiento concreto.
type Reservation struct {
	ID         string
	SKU        string
	CustomerID string
	Quantity   int
	CreatedAt  time.Time
}

// InventoryRepository define el puerto saliente (Outbound Port) requerido por el dominio de reservas.
type InventoryRepository interface {
	Reserve(ctx context.Context, reservation Reservation) error
	GetReservation(ctx context.Context, id string) (Reservation, bool, error)
	Healthy(ctx context.Context) bool
}

// ReservationService orquesta los casos de uso del dominio apoyandose exclusivamente en puertos.
type ReservationService struct {
	repo    InventoryRepository
	now     func() time.Time
	nextSeq atomic.Uint64
}

// NewReservationService construye el servicio de aplicacion con reloj inyectable.
func NewReservationService(repo InventoryRepository, now func() time.Time) *ReservationService {
	if now == nil {
		now = time.Now
	}
	return &ReservationService{
		repo: repo,
		now:  now,
	}
}

// CreateReservation valida las invariantes de negocio y persiste una nueva reserva de inventario.
func (s *ReservationService) CreateReservation(ctx context.Context, sku, customerID string, quantity int) (Reservation, error) {
	sku = strings.TrimSpace(sku)
	customerID = strings.TrimSpace(customerID)
	if sku == "" || customerID == "" || quantity <= 0 {
		return Reservation{}, ErrInvalidReservation
	}
	seq := s.nextSeq.Add(1)
	res := Reservation{
		ID:         "res-" + strconv.FormatUint(seq, 10),
		SKU:        sku,
		CustomerID: customerID,
		Quantity:   quantity,
		CreatedAt:  s.now().UTC(),
	}
	if err := s.repo.Reserve(ctx, res); err != nil {
		return Reservation{}, err
	}
	return res, nil
}

// FindReservation recupera una reserva existente por su identificador.
func (s *ReservationService) FindReservation(ctx context.Context, id string) (Reservation, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return Reservation{}, ErrReservationNotFound
	}
	res, ok, err := s.repo.GetReservation(ctx, id)
	if err != nil {
		return Reservation{}, err
	}
	if !ok {
		return Reservation{}, ErrReservationNotFound
	}
	return res, nil
}

// Ready informa si las dependencias del servicio permiten aceptar trafico externo.
func (s *ReservationService) Ready(ctx context.Context) bool {
	return s.repo.Healthy(ctx)
}

// MemoryInventoryRepository implementa InventoryRepository en memoria con control de concurrencia y salud simulada.
type MemoryInventoryRepository struct {
	mu           sync.RWMutex
	stock        map[string]int
	reservations map[string]Reservation
	healthy      atomic.Bool
	reserveHook  func()
}

// NewMemoryInventoryRepository inicializa el fake en memoria con stock base determinista y estado saludable.
func NewMemoryInventoryRepository(initialStock map[string]int) *MemoryInventoryRepository {
	copied := make(map[string]int, len(initialStock))
	for k, v := range initialStock {
		copied[k] = v
	}
	repo := &MemoryInventoryRepository{
		stock:        copied,
		reservations: make(map[string]Reservation),
	}
	repo.healthy.Store(true)
	return repo
}

// setHealthy permite simular en pruebas la caida o recuperacion de la base de datos.
func (r *MemoryInventoryRepository) setHealthy(ok bool) {
	r.healthy.Store(ok)
}

// SetHealthy expone el mismo conmutador de salud para composicion externa.
func (r *MemoryInventoryRepository) SetHealthy(ok bool) {
	r.setHealthy(ok)
}

// Healthy reporta de inmediato el estado operativo simulado del repositorio.
func (r *MemoryInventoryRepository) Healthy(ctx context.Context) bool {
	if ctx.Err() != nil {
		return false
	}
	return r.healthy.Load()
}

// Reserve descuenta unidades disponibles de forma atomica si el repositorio esta sano.
func (r *MemoryInventoryRepository) Reserve(ctx context.Context, reservation Reservation) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if r.reserveHook != nil {
		r.reserveHook()
	}
	if !r.healthy.Load() {
		return ErrRepositoryUnavailable
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	available, exists := r.stock[reservation.SKU]
	if !exists || available < reservation.Quantity {
		return ErrInsufficientStock
	}
	r.stock[reservation.SKU] = available - reservation.Quantity
	r.reservations[reservation.ID] = reservation
	return nil
}

// GetReservation consulta una reserva guardada si el repositorio se encuentra operativo.
func (r *MemoryInventoryRepository) GetReservation(ctx context.Context, id string) (Reservation, bool, error) {
	if err := ctx.Err(); err != nil {
		return Reservation{}, false, err
	}
	if !r.healthy.Load() {
		return Reservation{}, false, ErrRepositoryUnavailable
	}

	r.mu.RLock()
	defer r.mu.RUnlock()
	res, ok := r.reservations[id]
	return res, ok, nil
}
