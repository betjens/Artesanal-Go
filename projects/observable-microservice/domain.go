// ES: Paquete main define el núcleo de dominio de reservas de inventario y su repositorio en memoria.
// EN: Package main defines the inventory reservation domain core and its in-memory repository.
package main

import (
	"context"
	"errors"
	"maps"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// ES: Errores centinela del dominio de reservas de inventario.
// EN: Sentinel errors for the inventory reservation domain.
var (
	// ES: ErrInvalidReservation indica datos de entrada fuera de las invariantes del dominio.
	// EN: ErrInvalidReservation indicates input data violating domain invariants.
	ErrInvalidReservation = errors.New("sku, customer_id and positive quantity are required")
	// ES: ErrInsufficientStock indica que el catálogo no dispone de unidades suficientes para el SKU solicitado.
	// EN: ErrInsufficientStock indicates that the catalog lacks enough units for the requested SKU.
	ErrInsufficientStock = errors.New("insufficient inventory stock for requested sku")
	// ES: ErrReservationNotFound indica que el identificador consultado no existe.
	// EN: ErrReservationNotFound indicates that the queried identifier does not exist.
	ErrReservationNotFound = errors.New("reservation not found")
	// ES: ErrRepositoryUnavailable traduce fallos de conectividad o degradación del almacenamiento subyacente.
	// EN: ErrRepositoryUnavailable translates connectivity failures or degradation of the underlying storage.
	ErrRepositoryUnavailable = errors.New("inventory repository temporarily unavailable")
)

// ES: Reservation es una entidad pura del núcleo de dominio sin acoplamiento a HTTP ni almacenamiento concreto.
// EN: Reservation is a pure domain core entity decoupled from HTTP and concrete storage.
type Reservation struct {
	ID         string
	SKU        string
	CustomerID string
	Quantity   int
	CreatedAt  time.Time
}

// ES: InventoryRepository define el puerto saliente requerido por el dominio de reservas.
// EN: InventoryRepository defines the outbound port required by the reservation domain.
type InventoryRepository interface {
	Reserve(ctx context.Context, reservation Reservation) error
	GetReservation(ctx context.Context, id string) (Reservation, bool, error)
	Healthy(ctx context.Context) bool
}

// ES: ReservationService orquesta los casos de uso del dominio apoyándose exclusivamente en puertos.
// EN: ReservationService orchestrates domain use cases relying exclusively on ports.
type ReservationService struct {
	repo    InventoryRepository
	now     func() time.Time
	nextSeq atomic.Uint64
}

// ES: NewReservationService construye el servicio de aplicación con reloj inyectable.
// EN: NewReservationService constructs the application service with an injectable clock.
func NewReservationService(repo InventoryRepository, now func() time.Time) *ReservationService {
	if now == nil {
		now = time.Now
	}
	return &ReservationService{
		repo: repo,
		now:  now,
	}
}

// ES: CreateReservation valida las invariantes de negocio y persiste una nueva reserva de inventario.
// EN: CreateReservation validates business invariants and persists a new inventory reservation.
func (s *ReservationService) CreateReservation(ctx context.Context, sku, customerID string, quantity int) (Reservation, error) {
	// ES: Normaliza entradas textuales y verifica las precondiciones del dominio.
	// EN: Normalize string inputs and check domain preconditions.
	sku = strings.TrimSpace(sku)
	customerID = strings.TrimSpace(customerID)
	if sku == "" || customerID == "" || quantity <= 0 {
		return Reservation{}, ErrInvalidReservation
	}

	// ES: Genera un identificador secuencial atómico y delega la reserva al repositorio.
	// EN: Generate an atomic sequential identifier and delegate the reservation to the repository.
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

// ES: FindReservation recupera una reserva existente por su identificador.
// EN: FindReservation retrieves an existing reservation by its identifier.
func (s *ReservationService) FindReservation(ctx context.Context, id string) (Reservation, error) {
	// ES: Rechaza identificadores vacíos antes de consultar el puerto de almacenamiento.
	// EN: Reject empty identifiers before querying the storage port.
	id = strings.TrimSpace(id)
	if id == "" {
		return Reservation{}, ErrReservationNotFound
	}

	// ES: Consulta el repositorio y traduce ausencias a ErrReservationNotFound.
	// EN: Query the repository and translate misses into ErrReservationNotFound.
	res, ok, err := s.repo.GetReservation(ctx, id)
	if err != nil {
		return Reservation{}, err
	}
	if !ok {
		return Reservation{}, ErrReservationNotFound
	}
	return res, nil
}

// ES: Ready informa si las dependencias del servicio permiten aceptar tráfico externo.
// EN: Ready reports whether service dependencies allow accepting external traffic.
func (s *ReservationService) Ready(ctx context.Context) bool {
	return s.repo.Healthy(ctx)
}

// ES: MemoryInventoryRepository implementa InventoryRepository en memoria con control de concurrencia y salud simulada.
// EN: MemoryInventoryRepository implements InventoryRepository in memory with concurrency control and simulated health.
type MemoryInventoryRepository struct {
	mu           sync.RWMutex
	stock        map[string]int
	reservations map[string]Reservation
	healthy      atomic.Bool
	reserveHook  func()
}

// ES: NewMemoryInventoryRepository inicializa el repositorio en memoria con stock base copiado y estado saludable.
// EN: NewMemoryInventoryRepository initializes the in-memory repository with copied base stock and healthy state.
func NewMemoryInventoryRepository(initialStock map[string]int) *MemoryInventoryRepository {
	// ES: Clona el mapa de inventario inicial para evitar mutaciones externas accidentales.
	// EN: Clone the initial inventory map to prevent accidental external mutations.
	copied := make(map[string]int, len(initialStock))
	maps.Copy(copied, initialStock)
	repo := &MemoryInventoryRepository{
		stock:        copied,
		reservations: make(map[string]Reservation),
	}
	repo.healthy.Store(true)
	return repo
}

// ES: setHealthy permite simular en pruebas la caída o recuperación del almacenamiento.
// EN: setHealthy allows tests to simulate storage outage or recovery.
func (r *MemoryInventoryRepository) setHealthy(ok bool) {
	r.healthy.Store(ok)
}

// ES: SetHealthy expone el conmutador de salud para composición externa.
// EN: SetHealthy exposes the health toggle for external composition.
func (r *MemoryInventoryRepository) SetHealthy(ok bool) {
	r.setHealthy(ok)
}

// ES: Healthy reporta de inmediato el estado operativo simulado del repositorio respetando el contexto.
// EN: Healthy immediately reports the simulated operational state of the repository while respecting context.
func (r *MemoryInventoryRepository) Healthy(ctx context.Context) bool {
	if ctx.Err() != nil {
		return false
	}
	return r.healthy.Load()
}

// ES: Reserve descuenta unidades disponibles de forma atómica si el repositorio se encuentra saludable.
// EN: Reserve atomically deducts available units if the repository is healthy.
func (r *MemoryInventoryRepository) Reserve(ctx context.Context, reservation Reservation) error {
	// ES: Comprueba cancelación de contexto, gancho de prueba opcional y estado de salud.
	// EN: Check context cancellation, optional test hook, and repository health state.
	if err := ctx.Err(); err != nil {
		return err
	}
	if r.reserveHook != nil {
		r.reserveHook()
	}
	if !r.healthy.Load() {
		return ErrRepositoryUnavailable
	}

	// ES: Adquiere bloqueo exclusivo para verificar stock y registrar la reserva atómicamente.
	// EN: Acquire exclusive lock to verify stock and record the reservation atomically.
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

// ES: GetReservation consulta una reserva guardada cuando el repositorio está operativo.
// EN: GetReservation looks up a stored reservation when the repository is operational.
func (r *MemoryInventoryRepository) GetReservation(ctx context.Context, id string) (Reservation, bool, error) {
	// ES: Verifica contexto y disponibilidad antes de adquirir bloqueo de lectura.
	// EN: Check context and availability before acquiring the read lock.
	if err := ctx.Err(); err != nil {
		return Reservation{}, false, err
	}
	if !r.healthy.Load() {
		return Reservation{}, false, ErrRepositoryUnavailable
	}

	// ES: Lee la reserva de forma segura desde el mapa en memoria.
	// EN: Safely read the reservation from the in-memory map.
	r.mu.RLock()
	defer r.mu.RUnlock()
	res, ok := r.reservations[id]
	return res, ok, nil
}
