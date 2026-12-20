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

var errNotFound = errors.New("note not found")

// Note representa una nota devuelta por el almacenamiento.
type Note struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// NoteInput contiene los campos que un cliente puede crear o reemplazar.
type NoteInput struct {
	Title string `json:"title"`
	Body  string `json:"body"`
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
	List(context.Context, listFilter) ([]Note, error)
	Get(context.Context, int64) (Note, error)
	Create(context.Context, NoteInput) (Note, error)
	Update(context.Context, int64, NoteInput) (Note, error)
	Delete(context.Context, int64) error
}

// api combina el almacenamiento con handlers HTTP.
type api struct {
	store  noteStore
	logger *log.Logger
}

// newHandler registra rutas CRUD y aplica logging a cada peticion.
func newHandler(store noteStore, logger *log.Logger) http.Handler {
	service := &api{store: store, logger: logger}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /notes", service.list)
	mux.HandleFunc("POST /notes", service.create)
	mux.HandleFunc("GET /notes/{id}", service.get)
	mux.HandleFunc("PUT /notes/{id}", service.update)
	mux.HandleFunc("DELETE /notes/{id}", service.delete)
	return requestLogger(logger, mux)
}

// list valida filtros y devuelve una pagina de notas.
func (service *api) list(w http.ResponseWriter, r *http.Request) {
	filter, err := parseListFilter(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	notes, err := service.store.List(r.Context(), filter)
	if err != nil {
		writeStoreError(w, err)
		return
	}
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

// create valida el JSON y crea una nota persistida.
func (service *api) create(w http.ResponseWriter, r *http.Request) {
	input, err := decodeNoteInput(w, r)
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
	input, err := decodeNoteInput(w, r)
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

// decodeNoteInput limita el cuerpo y rechaza campos desconocidos o JSON adicional.
func decodeNoteInput(w http.ResponseWriter, r *http.Request) (NoteInput, error) {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	decoder.DisallowUnknownFields()
	var input NoteInput
	if err := decoder.Decode(&input); err != nil {
		return NoteInput{}, fmt.Errorf("invalid JSON: %w", err)
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return NoteInput{}, errors.New("request must contain one JSON object")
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

// writeStoreError oculta detalles internos y distingue solo ausencia de filas.
func writeStoreError(w http.ResponseWriter, err error) {
	if errors.Is(err, errNotFound) {
		writeError(w, http.StatusNotFound, "note not found")
		return
	}
	writeError(w, http.StatusInternalServerError, "internal server error")
}
