// ES: Provee un almacenamiento en memoria thread-safe con control de versiones optimista e inyeccion de fallos para pruebas.
// EN: Provides a thread-safe in-memory store with optimistic version control and fault injection for tests.
package main

import (
	"context"
	"sort"
	"strings"
	"sync"
	"time"
)

// ES: fakeDB guarda notas en memoria con soporte de Version para OCC, cancelacion de context e inyeccion de fallos.
// EN: fakeDB stores notes in memory supporting Version for OCC, context cancellation, and fault injection.
type fakeDB struct {
	mu      sync.RWMutex
	notes   map[int64]Note
	nextID  int64
	failErr error
}

// ES: newFakeDB crea una base falsa vacia con secuencia inicial en 1.
// EN: newFakeDB creates an empty fake database starting sequence IDs at 1.
func newFakeDB() *fakeDB {
	return &fakeDB{notes: make(map[int64]Note), nextID: 1}
}

// ES: setFailure configura un error simulado para verificar el manejo de fallos del consumidor.
// EN: setFailure configures a simulated error to verify caller failure handling.
func (db *fakeDB) setFailure(err error) {
	db.mu.Lock()
	defer db.mu.Unlock()
	db.failErr = err
}

// ES: checkOperational comprueba si el contexto fue cancelado o si se inyecto un fallo simulado.
// EN: checkOperational checks whether the context was canceled or a simulated failure was injected.
func (db *fakeDB) checkOperational(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if db.failErr != nil {
		return db.failErr
	}
	return nil
}

// ES: List filtra, ordena y pagina las notas en memoria devolviendo tambien el total de coincidencias.
// EN: List filters, sorts, and paginates in-memory notes while also returning the total match count.
func (db *fakeDB) List(ctx context.Context, filter listFilter) ([]Note, int, error) {
	db.mu.RLock()
	defer db.mu.RUnlock()
	if err := db.checkOperational(ctx); err != nil {
		return nil, 0, err
	}

	// ES: Filtrar notas cuyo titulo contenga la busqueda sin distinguir mayusculas/minusculas.
	// EN: Filter notes whose title matches the query substring case-insensitively.
	needle := strings.ToLower(filter.query)
	items := make([]Note, 0, len(db.notes))
	for _, note := range db.notes {
		if strings.Contains(strings.ToLower(note.Title), needle) {
			items = append(items, note)
		}
	}
	totalMatches := len(items)

	// ES: Ordenar de forma determinista usando ID como criterio de desempate.
	// EN: Sort deterministically using ID as a tie-breaker.
	sort.Slice(items, func(i, j int) bool {
		comparison := 0
		if filter.sort == "title" {
			comparison = strings.Compare(strings.ToLower(items[i].Title), strings.ToLower(items[j].Title))
		} else if items[i].CreatedAt.Before(items[j].CreatedAt) {
			comparison = -1
		} else if items[i].CreatedAt.After(items[j].CreatedAt) {
			comparison = 1
		}
		if comparison == 0 {
			if items[i].ID < items[j].ID {
				comparison = -1
			} else if items[i].ID > items[j].ID {
				comparison = 1
			}
		}
		if filter.order == "desc" {
			return comparison > 0
		}
		return comparison < 0
	})

	// ES: Aplicar ventana de paginacion (offset y limit) sobre el resultado ordenado.
	// EN: Apply pagination window (offset and limit) over the sorted result slice.
	if filter.offset >= len(items) {
		return []Note{}, totalMatches, nil
	}
	items = items[filter.offset:]
	if len(items) > filter.limit {
		items = items[:filter.limit]
	}
	return items, totalMatches, nil
}

// ES: Get devuelve una nota por ID o informa errNotFound si no existe.
// EN: Get returns a note by ID or reports errNotFound when missing.
func (db *fakeDB) Get(ctx context.Context, id int64) (Note, error) {
	// ES: Adquirir bloqueo de lectura, verificar estado operativo y buscar por clave.
	// EN: Acquire read lock, check operational health, and look up by key.
	db.mu.RLock()
	defer db.mu.RUnlock()
	if err := db.checkOperational(ctx); err != nil {
		return Note{}, err
	}
	note, found := db.notes[id]
	if !found {
		return Note{}, errNotFound
	}
	return note, nil
}

// ES: Create agrega una nota nueva asignando ID incremental y Version inicial 1.
// EN: Create adds a new note assigning an incremental ID and initial Version 1.
func (db *fakeDB) Create(ctx context.Context, input NoteInput) (Note, error) {
	// ES: Bloquear escritura, validar estado operativo y construir el registro con marcas de tiempo.
	// EN: Lock for writing, validate operational state, and build the timestamped record.
	db.mu.Lock()
	defer db.mu.Unlock()
	if err := db.checkOperational(ctx); err != nil {
		return Note{}, err
	}
	now := time.Now()
	note := Note{
		ID:        db.nextID,
		Title:     input.Title,
		Body:      input.Body,
		Version:   1,
		CreatedAt: now,
		UpdatedAt: now,
	}
	db.nextID++
	db.notes[note.ID] = note
	return note, nil
}

// ES: Update reemplaza los campos editables de una nota existente e incrementa Version.
// EN: Update replaces the editable fields of an existing note and increments Version.
func (db *fakeDB) Update(ctx context.Context, id int64, input NoteInput) (Note, error) {
	// ES: Verificar existencia bajo mutex de escritura y actualizar Version y UpdatedAt.
	// EN: Verify existence under write mutex and update Version and UpdatedAt.
	db.mu.Lock()
	defer db.mu.Unlock()
	if err := db.checkOperational(ctx); err != nil {
		return Note{}, err
	}
	note, found := db.notes[id]
	if !found {
		return Note{}, errNotFound
	}
	note.Title = input.Title
	note.Body = input.Body
	note.Version++
	note.UpdatedAt = time.Now()
	db.notes[id] = note
	return note, nil
}

// ES: Patch aplica cambios parciales y verifica Optimistic Concurrency Control (`WHERE id = $1 AND version = $2`).
// EN: Patch applies partial changes and enforces Optimistic Concurrency Control (`WHERE id = $1 AND version = $2`).
func (db *fakeDB) Patch(ctx context.Context, id int64, patch NotePatchInput) (Note, error) {
	db.mu.Lock()
	defer db.mu.Unlock()
	if err := db.checkOperational(ctx); err != nil {
		return Note{}, err
	}

	// ES: Comprobar existencia y coincidencia exacta de ExpectedVersion cuando se especifica.
	// EN: Check existence and exact ExpectedVersion match when specified.
	note, found := db.notes[id]
	if !found {
		return Note{}, errNotFound
	}
	if patch.ExpectedVersion != nil && note.Version != *patch.ExpectedVersion {
		return Note{}, errEditConflict
	}

	// ES: Mutar solo los campos provistos e incrementar la version del registro.
	// EN: Mutate only provided fields and increment the record version.
	if patch.Title != nil {
		note.Title = *patch.Title
	}
	if patch.Body != nil {
		note.Body = *patch.Body
	}
	note.Version++
	note.UpdatedAt = time.Now()
	db.notes[id] = note
	return note, nil
}

// ES: Delete elimina una nota existente del mapa en memoria.
// EN: Delete removes an existing note from the in-memory map.
func (db *fakeDB) Delete(ctx context.Context, id int64) error {
	// ES: Validar estado operativo y existencia antes de borrar la entrada.
	// EN: Validate operational state and record existence before deleting the entry.
	db.mu.Lock()
	defer db.mu.Unlock()
	if err := db.checkOperational(ctx); err != nil {
		return err
	}
	if _, found := db.notes[id]; !found {
		return errNotFound
	}
	delete(db.notes, id)
	return nil
}
