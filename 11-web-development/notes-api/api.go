// ES: Implementa los endpoints HTTP JSON, validacion estricta y control de concurrencia optimista de la API de notas.
// EN: Implements the JSON HTTP endpoints, strict validation, and optimistic concurrency control for the notes API.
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

// ES: Errores centinela del almacenamiento traducidos a respuestas HTTP 404 y 409.
// EN: Storage sentinel errors translated into HTTP 404 and 409 responses.
var (
	errNotFound     = errors.New("note not found")
	errEditConflict = errors.New("edit conflict: stale note version")
)

// ES: Note representa una nota devuelta por el almacenamiento incluyendo `Version` para control optimista.
// EN: Note represents a note returned by storage including `Version` for optimistic concurrency control.
type Note struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	Version   int       `json:"version"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ES: NoteInput contiene los campos para crear o reemplazar por completo una nota (POST / PUT).
// EN: NoteInput holds the fields used to create or completely replace a note (POST / PUT).
type NoteInput struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

// ES: NotePatchInput usa punteros para distinguir campo omitido (`nil`) de cadena vacia (`""`), y `ExpectedVersion` opcional para OCC.
// EN: NotePatchInput uses pointers to distinguish omitted fields (`nil`) from empty strings (`""`), plus optional `ExpectedVersion` for OCC.
type NotePatchInput struct {
	Title           *string `json:"title"`
	Body            *string `json:"body"`
	ExpectedVersion *int    `json:"expected_version"`
}

// ES: listFilter contiene parametros ya validados para una consulta de lista filtrada y paginada.
// EN: listFilter holds validated parameters for a filtered and paginated list query.
type listFilter struct {
	query  string
	sort   string
	order  string
	limit  int
	offset int
}

// ES: noteStore separa el handler HTTP de la implementacion concreta de almacenamiento.
// EN: noteStore decouples the HTTP handler from the concrete storage implementation.
type noteStore interface {
	List(context.Context, listFilter) ([]Note, int, error)
	Get(context.Context, int64) (Note, error)
	Create(context.Context, NoteInput) (Note, error)
	Update(context.Context, int64, NoteInput) (Note, error)
	Patch(context.Context, int64, NotePatchInput) (Note, error)
	Delete(context.Context, int64) error
}

// ES: api combina el almacenamiento de notas con el logger para atender peticiones HTTP.
// EN: api combines note storage with a logger to serve HTTP requests.
type api struct {
	store  noteStore
	logger *log.Logger
}

// ES: newHandler registra rutas CRUD + PATCH parcial y aplica logging a cada peticion.
// EN: newHandler registers CRUD + partial PATCH routes and wraps every request with logging.
func newHandler(store noteStore, logger *log.Logger) http.Handler {
	// ES: Inicializar el servicio y registrar cada metodo y patron REST en ServeMux.
	// EN: Initialize the service and register each REST method and pattern on ServeMux.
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

// ES: list valida filtros, adjunta X-Total-Count y devuelve una pagina de notas.
// EN: list validates query filters, sets X-Total-Count, and returns a page of notes.
func (service *api) list(w http.ResponseWriter, r *http.Request) {
	// ES: Parsear parametros de busqueda, orden y paginacion antes de consultar el store.
	// EN: Parse search, sort, and pagination parameters before querying the store.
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

	// ES: Exponer el total de coincidencias en X-Total-Count y serializar la pagina JSON.
	// EN: Expose total matching records in X-Total-Count and serialize the JSON page.
	w.Header().Set("X-Total-Count", strconv.Itoa(total))
	writeJSON(w, http.StatusOK, notes)
}

// ES: get recupera una nota por su identificador numerico.
// EN: get retrieves a single note by its numeric identifier.
func (service *api) get(w http.ResponseWriter, r *http.Request) {
	// ES: Validar que el parametro de ruta id sea un entero positivo y buscar en el store.
	// EN: Validate that the path parameter id is a positive integer and query the store.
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

// ES: create valida el JSON y crea una nota persistida con Version inicial 1.
// EN: create validates the JSON payload and creates a persisted note with initial Version 1.
func (service *api) create(w http.ResponseWriter, r *http.Request) {
	// ES: Decodificar JSON estricto y validar restricciones de longitud de titulo y cuerpo.
	// EN: Decode strict JSON and validate title and body length constraints.
	input, err := decodeStrictJSON[NoteInput](w, r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := validateNoteInput(input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	// ES: Normalizar el titulo, persistir la nota y devolver 201 Created con cabecera Location.
	// EN: Normalize the title, persist the note, and return 201 Created with Location header.
	input.Title = strings.TrimSpace(input.Title)
	note, err := service.store.Create(r.Context(), input)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	w.Header().Set("Location", "/notes/"+strconv.FormatInt(note.ID, 10))
	writeJSON(w, http.StatusCreated, note)
}

// ES: update reemplaza el titulo y el cuerpo de una nota existente.
// EN: update replaces both title and body of an existing note.
func (service *api) update(w http.ResponseWriter, r *http.Request) {
	// ES: Validar identificador, decodificar JSON estricto y comprobar reglas de negocio.
	// EN: Validate identifier, decode strict JSON, and check domain constraints.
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

	// ES: Guardar el reemplazo completo en el almacenamiento y responder 200 OK.
	// EN: Save the full replacement in storage and respond with 200 OK.
	input.Title = strings.TrimSpace(input.Title)
	note, err := service.store.Update(r.Context(), id, input)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, note)
}

// ES: patch aplica una actualizacion parcial verificando Version si el cliente solicita control optimista.
// EN: patch applies a partial update while checking Version when optimistic concurrency control is requested.
func (service *api) patch(w http.ResponseWriter, r *http.Request) {
	// ES: Parsear ID y cuerpo JSON exigiendo que al menos un campo editable este presente.
	// EN: Parse ID and JSON payload requiring at least one editable field to be present.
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

	// ES: Validar individualmente los campos presentes antes de aplicar el parche en el store.
	// EN: Individually validate provided fields before applying the patch in the store.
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

// ES: delete elimina una nota existente y responde sin cuerpo.
// EN: delete removes an existing note and responds with no content.
func (service *api) delete(w http.ResponseWriter, r *http.Request) {
	// ES: Validar el identificador de ruta y delegar el borrado al repositorio.
	// EN: Validate the path identifier and delegate deletion to the repository.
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

// ES: parseListFilter aplica defaults y limita los valores permitidos para busqueda, orden y paginacion.
// EN: parseListFilter applies defaults and constrains allowed values for search, sorting, and pagination.
func parseListFilter(r *http.Request) (listFilter, error) {
	// ES: Inicializar valores por defecto seguros y validar lista blanca de columnas y direccion de orden.
	// EN: Initialize safe defaults and validate allowlist of sort columns and sort direction.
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

	// ES: Acotar limit entre 1 y 100 y asegurar que offset no sea negativo.
	// EN: Bound limit between 1 and 100 and ensure offset is non-negative.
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

// ES: parseID acepta solo identificadores enteros positivos.
// EN: parseID accepts only positive integer identifiers.
func parseID(value string) (int64, error) {
	id, err := strconv.ParseInt(value, 10, 64)
	if err != nil || id < 1 {
		return 0, errors.New("id must be a positive integer")
	}
	return id, nil
}

// ES: decodeStrictJSON limita el cuerpo a 1 MiB y rechaza campos desconocidos o JSON adicional.
// EN: decodeStrictJSON limits request bodies to 1 MiB and rejects unknown fields or trailing JSON data.
func decodeStrictJSON[T any](w http.ResponseWriter, r *http.Request) (T, error) {
	// ES: Configurar MaxBytesReader y DisallowUnknownFields para rechazar cargas malformadas.
	// EN: Configure MaxBytesReader and DisallowUnknownFields to reject malformed payloads.
	var zero T
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	decoder.DisallowUnknownFields()
	var input T
	if err := decoder.Decode(&input); err != nil {
		return zero, fmt.Errorf("invalid JSON: %w", err)
	}

	// ES: Verificar que no exista un segundo valor JSON concatenado en el flujo.
	// EN: Verify there is no trailing second JSON value in the stream.
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return zero, errors.New("request must contain one JSON object")
	}
	return input, nil
}

// ES: validateNoteInput impone limites simples antes de acceder al almacenamiento.
// EN: validateNoteInput enforces simple field boundaries before hitting storage.
func validateNoteInput(input NoteInput) error {
	// ES: Exigir titulo no vacio y limitar el conteo de runas UTF-8 de titulo y cuerpo.
	// EN: Require non-empty title and cap UTF-8 rune counts for title and body.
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

// ES: requestLogger registra metodo, ruta y duracion sin leer el cuerpo.
// EN: requestLogger logs HTTP method, path, and duration without reading the request body.
func requestLogger(logger *log.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		next.ServeHTTP(w, r)
		logger.Printf("method=%s path=%s duration=%s", r.Method, r.URL.Path, time.Since(started))
	})
}

// ES: writeJSON serializa la respuesta y establece el status y Content-Type.
// EN: writeJSON serializes the response payload and sets the status code and Content-Type.
func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

// ES: writeError aplica un formato JSON comun a errores de entrada.
// EN: writeError formats error responses in a consistent JSON envelope.
func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

// ES: writeStoreError oculta detalles internos y traduce ausencias (404) y conflictos de version (409).
// EN: writeStoreError hides internal storage details while mapping missing items (404) and version conflicts (409).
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
