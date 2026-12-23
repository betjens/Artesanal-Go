package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

var (
	errNotFound     = errors.New("note not found")
	errEditConflict = errors.New("edit conflict: stale note version")
)

// Note representa una nota devuelta por el almacenamiento incluyendo `Version` para control optimista.
type Note struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	Version   int       `json:"version"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// NoteInput contiene los campos para crear o reemplazar por completo una nota (POST / PUT).
type NoteInput struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

// NotePatchInput usa punteros para distinguir "campo omitido" (`nil`) de "cadena vacia intencional" (`""`),
// y `ExpectedVersion` opcional para Optimistic Concurrency Control (Let's Go Further Cap. 5).
type NotePatchInput struct {
	Title           *string `json:"title"`
	Body            *string `json:"body"`
	ExpectedVersion *int    `json:"expected_version"`
}

// listFilter contiene parametros ya validados para una consulta de lista.
type listFilter struct {
	query  string
	sort   string
	order  string
	limit  int
	offset int
}

// noteStore separa el handler HTTP de la implementacion de almacenamiento.
type noteStore interface {
	List(context.Context, listFilter) ([]Note, int, error)
	Get(context.Context, int64) (Note, error)
	Create(context.Context, NoteInput) (Note, error)
	Update(context.Context, int64, NoteInput) (Note, error)
	Patch(context.Context, int64, NotePatchInput) (Note, error)
	Delete(context.Context, int64) error
}

// api combina el almacenamiento con handlers HTTP.
type api struct {
	store  noteStore
	logger *log.Logger
}

// newHandler registra rutas CRUD + PATCH parcial y aplica logging a cada peticion.
func newHandler(store noteStore, logger *log.Logger) http.Handler {
	service := &api{store: store, logger: logger}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /notes", service.list)
	mux.HandleFunc("POST /notes", service.create)
	mux.HandleFunc("GET /notes/{id}", service.get)
	mux.HandleFunc("PUT /notes/{id}", service.update)
	mux.HandleFunc("PATCH /notes/{id}", service.patch)
	mux.HandleFunc("DELETE /notes/{id}", service.delete)
	return requestLogger(logger, mux)
}

// list valida filtros, adjunta X-Total-Count y devuelve una pagina de notas.
func (service *api) list(w http.ResponseWriter, r *http.Request) {
	filter, err := parseListFilter(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	notes, total, err := service.store.List(r.Context(), filter)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	w.Header().Set("X-Total-Count", strconv.Itoa(total))
	writeJSON(w, http.StatusOK, notes)
}

// get recupera una nota por su identificador numerico.
func (service *api) get(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	note, err := service.store.Get(r.Context(), id)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, note)
}

// create valida el JSON y crea una nota persistida con Version inicial 1.
func (service *api) create(w http.ResponseWriter, r *http.Request) {
	input, err := decodeStrictJSON[NoteInput](w, r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := validateNoteInput(input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	input.Title = strings.TrimSpace(input.Title)
	note, err := service.store.Create(r.Context(), input)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	w.Header().Set("Location", "/notes/"+strconv.FormatInt(note.ID, 10))
	writeJSON(w, http.StatusCreated, note)
}

// update reemplaza el titulo y el cuerpo de una nota existente.
func (service *api) update(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	input, err := decodeStrictJSON[NoteInput](w, r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := validateNoteInput(input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	input.Title = strings.TrimSpace(input.Title)
	note, err := service.store.Update(r.Context(), id, input)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, note)
}

// patch aplica una actualizacion parcial verificando Version si el cliente solicita control optimista.
func (service *api) patch(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	patchInput, err := decodeStrictJSON[NotePatchInput](w, r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if patchInput.Title == nil && patchInput.Body == nil {
		writeError(w, http.StatusBadRequest, "at least one field (title or body) must be provided")
		return
	}
	if patchInput.Title != nil {
		trimmed := strings.TrimSpace(*patchInput.Title)
		if trimmed == "" || utf8.RuneCountInString(trimmed) > 200 {
			writeError(w, http.StatusBadRequest, "title must be non-empty and at most 200 characters")
			return
		}
		patchInput.Title = &trimmed
	}
	if patchInput.Body != nil && utf8.RuneCountInString(*patchInput.Body) > 10000 {
		writeError(w, http.StatusBadRequest, "body must be at most 10000 characters")
		return
	}

	note, err := service.store.Patch(r.Context(), id, patchInput)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, note)
}

// delete elimina una nota existente y responde sin cuerpo.
func (service *api) delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := service.store.Delete(r.Context(), id); err != nil {
		writeStoreError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// parseListFilter aplica defaults y limita los valores usados en SQL.
func parseListFilter(r *http.Request) (listFilter, error) {
	filter := listFilter{query: strings.TrimSpace(r.URL.Query().Get("q")), sort: "created_at", order: "desc", limit: 20}
	if value := r.URL.Query().Get("sort"); value != "" {
		if value != "title" && value != "created_at" {
			return listFilter{}, errors.New("sort must be title or created_at")
		}
		filter.sort = value
	}
	if value := r.URL.Query().Get("order"); value != "" {
		value = strings.ToLower(value)
		if value != "asc" && value != "desc" {
			return listFilter{}, errors.New("order must be asc or desc")
		}
		filter.order = value
	}
	if value := r.URL.Query().Get("limit"); value != "" {
		limit, err := strconv.Atoi(value)
		if err != nil || limit < 1 || limit > 100 {
			return listFilter{}, errors.New("limit must be between 1 and 100")
		}
		filter.limit = limit
	}
	if value := r.URL.Query().Get("offset"); value != "" {
		offset, err := strconv.Atoi(value)
		if err != nil || offset < 0 {
			return listFilter{}, errors.New("offset must be zero or greater")
		}
		filter.offset = offset
	}
	return filter, nil
}

// parseID acepta solo identificadores enteros positivos.
func parseID(value string) (int64, error) {
	id, err := strconv.ParseInt(value, 10, 64)
	if err != nil || id < 1 {
		return 0, errors.New("id must be a positive integer")
	}
	return id, nil
}

// decodeStrictJSON limita el cuerpo a 1 MiB y rechaza campos desconocidos o JSON adicional.
func decodeStrictJSON[T any](w http.ResponseWriter, r *http.Request) (T, error) {
	var zero T
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	decoder.DisallowUnknownFields()
	var input T
	if err := decoder.Decode(&input); err != nil {
		return zero, fmt.Errorf("invalid JSON: %w", err)
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return zero, errors.New("request must contain one JSON object")
	}
	return input, nil
}

// validateNoteInput impone limites simples antes de acceder al almacenamiento.
func validateNoteInput(input NoteInput) error {
	if strings.TrimSpace(input.Title) == "" {
		return errors.New("title is required")
	}
	if utf8.RuneCountInString(input.Title) > 200 {
		return errors.New("title must be at most 200 characters")
	}
	if utf8.RuneCountInString(input.Body) > 10000 {
		return errors.New("body must be at most 10000 characters")
	}
	return nil
}

// requestLogger registra metodo, ruta y duracion sin leer el cuerpo.
func requestLogger(logger *log.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		next.ServeHTTP(w, r)
		logger.Printf("method=%s path=%s duration=%s", r.Method, r.URL.Path, time.Since(started))
	})
}

// writeJSON serializa la respuesta y establece el status y Content-Type.
func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

// writeError aplica un formato JSON comun a errores de entrada.
func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

// writeStoreError oculta detalles internos y traduce ausencias (404) y conflictos de version (409).
func writeStoreError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, errNotFound):
		writeError(w, http.StatusNotFound, "note not found")
	case errors.Is(err, errEditConflict):
		writeError(w, http.StatusConflict, "unable to update note due to an edit conflict, please try again")
	default:
		writeError(w, http.StatusInternalServerError, "internal server error")
	}
}
