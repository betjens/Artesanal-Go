package main

import (
	"context"
	"sort"
	"strings"
	"sync"
	"time"
)

// fakeDB guarda notas en memoria para ejecutar y probar la demo sin PostgreSQL.
// Soporta Version para Optimistic Concurrency Control, cancelacion de context e inyeccion de fallos.
type fakeDB struct {
	mu      sync.RWMutex
	notes   map[int64]Note
	nextID  int64
	failErr error
}

// newFakeDB crea una base falsa vacia.
func newFakeDB() *fakeDB {
	return &fakeDB{notes: make(map[int64]Note), nextID: 1}
}

// setFailure configura un error simulado para verificar el manejo de fallos del consumidor.
func (db *fakeDB) setFailure(err error) {
	db.mu.Lock()
	defer db.mu.Unlock()
	db.failErr = err
}

func (db *fakeDB) checkOperational(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if db.failErr != nil {
		return db.failErr
	}
	return nil
}

// List filtra, ordena y pagina las notas en memoria devolviendo tambien el total de coincidencias.
func (db *fakeDB) List(ctx context.Context, filter listFilter) ([]Note, int, error) {
	db.mu.RLock()
	defer db.mu.RUnlock()
	if err := db.checkOperational(ctx); err != nil {
		return nil, 0, err
	}

	needle := strings.ToLower(filter.query)
	items := make([]Note, 0, len(db.notes))
	for _, note := range db.notes {
		if strings.Contains(strings.ToLower(note.Title), needle) {
			items = append(items, note)
		}
	}
	totalMatches := len(items)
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
	if filter.offset >= len(items) {
		return []Note{}, totalMatches, nil
	}
	items = items[filter.offset:]
	if len(items) > filter.limit {
		items = items[:filter.limit]
	}
	return items, totalMatches, nil
}

// Get devuelve una nota o informa que no existe.
func (db *fakeDB) Get(ctx context.Context, id int64) (Note, error) {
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

// Create agrega una nota con Version inicial 1.
func (db *fakeDB) Create(ctx context.Context, input NoteInput) (Note, error) {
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

// Update reemplaza los campos editables e incrementa Version.
func (db *fakeDB) Update(ctx context.Context, id int64, input NoteInput) (Note, error) {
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

// Patch aplica cambios parciales y verifica Optimistic Concurrency Control (`WHERE id = $1 AND version = $2`).
func (db *fakeDB) Patch(ctx context.Context, id int64, patch NotePatchInput) (Note, error) {
	db.mu.Lock()
	defer db.mu.Unlock()
	if err := db.checkOperational(ctx); err != nil {
		return Note{}, err
	}
	note, found := db.notes[id]
	if !found {
		return Note{}, errNotFound
	}
	if patch.ExpectedVersion != nil && note.Version != *patch.ExpectedVersion {
		return Note{}, errEditConflict
	}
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

// Delete elimina una nota existente.
func (db *fakeDB) Delete(ctx context.Context, id int64) error {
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
