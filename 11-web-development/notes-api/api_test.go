package main

import (
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// Reemplazar por una conexión para probarlo en PostgreSQL.
// fakeNoteStore conserva notas en memoria para probar handlers sin PostgreSQL.
type fakeNoteStore struct {
	notes      map[int64]Note
	nextID     int64
	lastFilter listFilter
}

// newFakeNoteStore crea un repositorio falso vacio.
func newFakeNoteStore() *fakeNoteStore {
	return &fakeNoteStore{notes: make(map[int64]Note), nextID: 1}
}

// List registra los filtros y devuelve una lista vacia para el test HTTP.
func (store *fakeNoteStore) List(_ context.Context, filter listFilter) ([]Note, error) {
	store.lastFilter = filter
	return []Note{}, nil
}

// Get devuelve la nota guardada o el error publico para una nota inexistente.
func (store *fakeNoteStore) Get(_ context.Context, id int64) (Note, error) {
	note, found := store.notes[id]
	if !found {
		return Note{}, errNotFound
	}
	return note, nil
}

// Create agrega una nota al estado falso y asigna sus campos generados.
func (store *fakeNoteStore) Create(_ context.Context, input NoteInput) (Note, error) {
	now := time.Now()
	note := Note{ID: store.nextID, Title: input.Title, Body: input.Body, CreatedAt: now, UpdatedAt: now}
	store.nextID++
	store.notes[note.ID] = note
	return note, nil
}

// Update cambia los campos editables de una nota existente.
func (store *fakeNoteStore) Update(_ context.Context, id int64, input NoteInput) (Note, error) {
	note, found := store.notes[id]
	if !found {
		return Note{}, errNotFound
	}
	note.Title = input.Title
	note.Body = input.Body
	note.UpdatedAt = time.Now()
	store.notes[id] = note
	return note, nil
}

// Delete elimina la nota o devuelve errNotFound.
func (store *fakeNoteStore) Delete(_ context.Context, id int64) error {
	if _, found := store.notes[id]; !found {
		return errNotFound
	}
	delete(store.notes, id)
	return nil
}

// testHandler crea un handler con logging descartado para una prueba aislada.
func testHandler(store *fakeNoteStore) http.Handler {
	return newHandler(store, log.New(io.Discard, "", 0))
}

// TestCreateGetUpdateDelete verifica las cuatro operaciones basicas de la API.
func TestCreateGetUpdateDelete(t *testing.T) {
	store := newFakeNoteStore()
	handler := testHandler(store)

	create := httptest.NewRequest(http.MethodPost, "/notes", strings.NewReader(`{"title":"  First note  ","body":"body"}`))
	createResponse := httptest.NewRecorder()
	handler.ServeHTTP(createResponse, create)
	if createResponse.Code != http.StatusCreated || createResponse.Header().Get("Location") != "/notes/1" {
		t.Fatalf("create status/location = %d/%q", createResponse.Code, createResponse.Header().Get("Location"))
	}

	get := httptest.NewRequest(http.MethodGet, "/notes/1", nil)
	getResponse := httptest.NewRecorder()
	handler.ServeHTTP(getResponse, get)
	var note Note
	if err := json.Unmarshal(getResponse.Body.Bytes(), &note); err != nil {
		t.Fatalf("decode get response: %v", err)
	}
	if note.Title != "First note" || note.Body != "body" {
		t.Fatalf("created note = %+v", note)
	}

	update := httptest.NewRequest(http.MethodPut, "/notes/1", strings.NewReader(`{"title":"Updated","body":"new body"}`))
	updateResponse := httptest.NewRecorder()
	handler.ServeHTTP(updateResponse, update)
	if updateResponse.Code != http.StatusOK {
		t.Fatalf("update status = %d, want %d", updateResponse.Code, http.StatusOK)
	}

	deleteRequest := httptest.NewRequest(http.MethodDelete, "/notes/1", nil)
	deleteResponse := httptest.NewRecorder()
	handler.ServeHTTP(deleteResponse, deleteRequest)
	if deleteResponse.Code != http.StatusNoContent {
		t.Fatalf("delete status = %d, want %d", deleteResponse.Code, http.StatusNoContent)
	}
}

// TestListPassesValidatedFilters comprueba busqueda, orden y paginacion.
func TestListPassesValidatedFilters(t *testing.T) {
	store := newFakeNoteStore()
	request := httptest.NewRequest(http.MethodGet, "/notes?q=Go&sort=title&order=asc&limit=5&offset=2", nil)
	response := httptest.NewRecorder()
	testHandler(store).ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	want := listFilter{query: "Go", sort: "title", order: "asc", limit: 5, offset: 2}
	if store.lastFilter != want {
		t.Fatalf("filter = %+v, want %+v", store.lastFilter, want)
	}
}

// TestListRejectsInvalidFilters comprueba que parametros fuera de rango no llegan al store.
func TestListRejectsInvalidFilters(t *testing.T) {
	for _, query := range []string{"?sort=other", "?limit=101", "?offset=-1", "?order=sideways"} {
		store := newFakeNoteStore()
		request := httptest.NewRequest(http.MethodGet, "/notes"+query, nil)
		response := httptest.NewRecorder()
		testHandler(store).ServeHTTP(response, request)
		if response.Code != http.StatusBadRequest {
			t.Errorf("GET /notes%s status = %d, want %d", query, response.Code, http.StatusBadRequest)
		}
	}
}

// TestCreateRejectsInvalidJSONAndTitle comprueba parseo y validacion antes de persistir.
func TestCreateRejectsInvalidJSONAndTitle(t *testing.T) {
	for _, body := range []string{`{"title":"  "}`, `{"title":"valid","extra":true}`, `not-json`} {
		request := httptest.NewRequest(http.MethodPost, "/notes", strings.NewReader(body))
		response := httptest.NewRecorder()
		testHandler(newFakeNoteStore()).ServeHTTP(response, request)
		if response.Code != http.StatusBadRequest {
			t.Errorf("POST body %q status = %d, want %d", body, response.Code, http.StatusBadRequest)
		}
	}
}

// TestMissingNoteReturns404 comprueba que un id desconocido no se expone como error interno.
func TestMissingNoteReturns404(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/notes/99", nil)
	response := httptest.NewRecorder()
	testHandler(newFakeNoteStore()).ServeHTTP(response, request)
	if response.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusNotFound)
	}
}

// TestParseListFilterDefaults verifica el filtro predeterminado sin query string.
func TestParseListFilterDefaults(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/notes", nil)
	filter, err := parseListFilter(request)
	if err != nil {
		t.Fatalf("parseListFilter returned error: %v", err)
	}
	want := listFilter{sort: "created_at", order: "desc", limit: 20}
	if filter != want {
		t.Fatalf("filter = %+v, want %+v", filter, want)
	}
}
