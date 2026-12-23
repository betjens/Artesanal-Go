// ES: Paquete main implementa una API HTTP REST de catálogo de películas con concurrencia optimista.
// EN: Package main implements a movie catalog REST HTTP API with optimistic concurrency.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"
)

// ES: Movie representa una película almacenada con control de versión para concurrencia optimista.
// EN: Movie represents a stored movie with version tracking for optimistic concurrency.
type Movie struct {
	ID       int64   `json:"id"`
	Title    string  `json:"title"`
	Director string  `json:"director"`
	Year     int     `json:"year"`
	Rating   float64 `json:"rating"`
	Version  int     `json:"version"`
}

// ES: MovieInput define la carga útil requerida para crear o reemplazar una película.
// EN: MovieInput defines the required payload to create or replace a movie.
type MovieInput struct {
	Title    string  `json:"title"`
	Director string  `json:"director"`
	Year     int     `json:"year"`
	Rating   float64 `json:"rating"`
}

// ES: MoviePatchInput define los campos opcionales para una actualización parcial con versión esperada opcional.
// EN: MoviePatchInput defines optional fields for a partial update with an optional expected version.
type MoviePatchInput struct {
	Title           *string  `json:"title"`
	Director        *string  `json:"director"`
	Year            *int     `json:"year"`
	Rating          *float64 `json:"rating"`
	ExpectedVersion *int     `json:"expected_version"`
}

// ES: movieAPI encapsula los manejadores HTTP respaldados por un almacenamiento de películas.
// EN: movieAPI encapsulates the HTTP handlers backed by a movie store.
type movieAPI struct {
	store movieStore
}

// ES: newHandler registra las rutas de salud y CRUD completo de películas.
// EN: newHandler registers health and full CRUD routes for movies.
func newHandler(store movieStore) http.Handler {
	// ES: Inicializa el controlador de API y el enrutador HTTP estándar.
	// EN: Initialize the API controller and standard HTTP multiplexer.
	api := &movieAPI{store: store}
	mux := http.NewServeMux()

	// ES: Registra los endpoints de verificación de salud y operaciones sobre películas.
	// EN: Register health check and movie resource endpoints.
	mux.HandleFunc("GET /healthz", api.health)
	mux.HandleFunc("GET /movies", api.list)
	mux.HandleFunc("POST /movies", api.create)
	mux.HandleFunc("GET /movies/{id}", api.get)
	mux.HandleFunc("PUT /movies/{id}", api.update)
	mux.HandleFunc("PATCH /movies/{id}", api.patch)
	mux.HandleFunc("DELETE /movies/{id}", api.delete)
	return mux
}

// ES: health responde con estado 200 OK cuando el proceso está disponible.
// EN: health responds with 200 OK status when the process is available.
func (api *movieAPI) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// ES: list valida los filtros de consulta, fija X-Total-Count y devuelve la página solicitada.
// EN: list validates query filters, sets X-Total-Count, and returns the requested page.
func (api *movieAPI) list(w http.ResponseWriter, r *http.Request) {
	// ES: Extrae y valida los parámetros de búsqueda, ordenación y paginación.
	// EN: Extract and validate search, sorting, and pagination parameters.
	filter, err := parseMovieFilter(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	// ES: Consulta la colección filtrada y expone el total previo a paginar en la cabecera.
	// EN: Query the filtered collection and expose the pre-pagination total in the header.
	items, total := api.store.list(filter)
	w.Header().Set("X-Total-Count", strconv.Itoa(total))
	writeJSON(w, http.StatusOK, items)
}

// ES: create decodifica, valida y almacena una nueva película devolviendo su ubicación.
// EN: create decodes, validates, and stores a new movie while returning its location.
func (api *movieAPI) create(w http.ResponseWriter, r *http.Request) {
	// ES: Decodifica y valida el cuerpo JSON de entrada.
	// EN: Decode and validate the incoming JSON body.
	input, err := decodeMovieInput(w, r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := validateMovie(input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	// ES: Normaliza espacios en cadenas, persiste la película y fija la cabecera Location.
	// EN: Normalize whitespace on strings, persist the movie, and set the Location header.
	input.Title = strings.TrimSpace(input.Title)
	input.Director = strings.TrimSpace(input.Director)
	movie := api.store.create(input)
	w.Header().Set("Location", "/movies/"+strconv.FormatInt(movie.ID, 10))
	writeJSON(w, http.StatusCreated, movie)
}

// ES: get recupera una película existente a partir de su identificador de ruta.
// EN: get retrieves an existing movie from its path identifier.
func (api *movieAPI) get(w http.ResponseWriter, r *http.Request) {
	// ES: Valida que el parámetro de ruta sea un entero positivo.
	// EN: Validate that the path parameter is a positive integer.
	id, err := parseMovieID(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	// ES: Busca la película en el almacenamiento y traduce errores a estados HTTP.
	// EN: Look up the movie in the store and translate errors to HTTP statuses.
	movie, err := api.store.get(id)
	if err != nil {
		if errors.Is(err, errMovieNotFound) {
			http.NotFound(w, r)
		} else {
			http.Error(w, "internal server error", http.StatusInternalServerError)
		}
		return
	}
	writeJSON(w, http.StatusOK, movie)
}

// ES: update valida la entrada completa y reemplaza los campos de una película existente.
// EN: update validates the full input and replaces the fields of an existing movie.
func (api *movieAPI) update(w http.ResponseWriter, r *http.Request) {
	// ES: Analiza el identificador y decodifica el objeto JSON completo.
	// EN: Parse the identifier and decode the full JSON object.
	id, err := parseMovieID(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	input, err := decodeMovieInput(w, r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := validateMovie(input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	// ES: Limpia los campos textuales y aplica el reemplazo en el almacenamiento.
	// EN: Trim text fields and apply the replacement in the store.
	input.Title = strings.TrimSpace(input.Title)
	input.Director = strings.TrimSpace(input.Director)
	movie, err := api.store.update(id, input)
	if err != nil {
		if errors.Is(err, errMovieNotFound) {
			http.NotFound(w, r)
		} else {
			http.Error(w, "internal server error", http.StatusInternalServerError)
		}
		return
	}
	writeJSON(w, http.StatusOK, movie)
}

// ES: patch actualiza parcialmente una película y verifica expected_version cuando se envía.
// EN: patch partially updates a movie and checks expected_version when provided.
func (api *movieAPI) patch(w http.ResponseWriter, r *http.Request) {
	// ES: Valida el identificador de ruta y decodifica el parche JSON.
	// EN: Validate the path identifier and decode the JSON patch payload.
	id, err := parseMovieID(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	input, err := decodeMoviePatchInput(w, r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	// ES: Ejecuta la actualización parcial y mapea conflictos de versión o validación a códigos HTTP.
	// EN: Execute the partial update and map version or validation conflicts to HTTP status codes.
	movie, err := api.store.patch(id, input)
	if err != nil {
		var invalidErr validationError
		switch {
		case errors.Is(err, errMovieNotFound):
			http.NotFound(w, r)
		case errors.Is(err, errEditConflict):
			writeError(w, http.StatusConflict, err.Error())
		case errors.As(err, &invalidErr):
			writeError(w, http.StatusBadRequest, invalidErr.Error())
		default:
			http.Error(w, "internal server error", http.StatusInternalServerError)
		}
		return
	}
	writeJSON(w, http.StatusOK, movie)
}

// ES: delete elimina una película existente y responde 204 No Content.
// EN: delete removes an existing movie and responds with 204 No Content.
func (api *movieAPI) delete(w http.ResponseWriter, r *http.Request) {
	// ES: Valida el identificador antes de solicitar el borrado en el almacén.
	// EN: Validate the identifier before requesting deletion from the store.
	id, err := parseMovieID(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	// ES: Elimina el registro o devuelve 404 si no existe.
	// EN: Delete the record or return 404 if it does not exist.
	if err := api.store.delete(id); err != nil {
		if errors.Is(err, errMovieNotFound) {
			http.NotFound(w, r)
		} else {
			http.Error(w, "internal server error", http.StatusInternalServerError)
		}
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ES: parseMovieFilter extrae y valida los filtros de búsqueda, orden y paginación de la URL.
// EN: parseMovieFilter extracts and validates search, sort, and pagination filters from the URL.
func parseMovieFilter(r *http.Request) (movieFilter, error) {
	// ES: Configura valores predeterminados para búsqueda, criterio de orden y límite de página.
	// EN: Set default values for search query, sort field, and page limit.
	filter := movieFilter{query: strings.TrimSpace(r.URL.Query().Get("q")), sort: "title", order: "asc", limit: 20}
	if value := r.URL.Query().Get("year"); value != "" {
		year, err := strconv.Atoi(value)
		if err != nil || year < 1888 || year > 2100 {
			return movieFilter{}, errors.New("year must be between 1888 and 2100")
		}
		filter.year = year
	}

	// ES: Valida campo y dirección de ordenamiento permitidos.
	// EN: Validate allowed sort field and sort direction.
	if value := r.URL.Query().Get("sort"); value != "" {
		if value != "title" && value != "year" {
			return movieFilter{}, errors.New("sort must be title or year")
		}
		filter.sort = value
	}
	if value := r.URL.Query().Get("order"); value != "" {
		value = strings.ToLower(value)
		if value != "asc" && value != "desc" {
			return movieFilter{}, errors.New("order must be asc or desc")
		}
		filter.order = value
	}

	// ES: Valida límites de tamaño de página y desplazamiento inicial.
	// EN: Validate page size bounds and starting offset.
	if value := r.URL.Query().Get("limit"); value != "" {
		limit, err := strconv.Atoi(value)
		if err != nil || limit < 1 || limit > 100 {
			return movieFilter{}, errors.New("limit must be between 1 and 100")
		}
		filter.limit = limit
	}
	if value := r.URL.Query().Get("offset"); value != "" {
		offset, err := strconv.Atoi(value)
		if err != nil || offset < 0 {
			return movieFilter{}, errors.New("offset must be zero or greater")
		}
		filter.offset = offset
	}
	return filter, nil
}

// ES: decodeMovieInput limita el tamaño del cuerpo y acepta exactamente un objeto JSON sin campos desconocidos.
// EN: decodeMovieInput limits body size and accepts exactly one JSON object with no unknown fields.
func decodeMovieInput(w http.ResponseWriter, r *http.Request) (MovieInput, error) {
	// ES: Acota la lectura a 1 MiB y rechaza propiedades no declaradas.
	// EN: Cap body reading to 1 MiB and reject undeclared properties.
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	decoder.DisallowUnknownFields()
	var input MovieInput
	if err := decoder.Decode(&input); err != nil {
		return MovieInput{}, fmt.Errorf("invalid JSON: %w", err)
	}

	// ES: Asegura que no existan objetos JSON adicionales concatenados en el cuerpo.
	// EN: Ensure no trailing JSON objects exist in the request body.
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return MovieInput{}, errors.New("request must contain one JSON object")
	}
	return input, nil
}

// ES: decodeMoviePatchInput decodifica exactamente un objeto JSON de actualización parcial.
// EN: decodeMoviePatchInput decodes exactly one partial-update JSON object.
func decodeMoviePatchInput(w http.ResponseWriter, r *http.Request) (MoviePatchInput, error) {
	// ES: Configura el decodificador con límite de 1 MiB y rechazo de campos extra.
	// EN: Configure the decoder with a 1 MiB limit and unknown-field rejection.
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	decoder.DisallowUnknownFields()
	var input MoviePatchInput
	if err := decoder.Decode(&input); err != nil {
		return MoviePatchInput{}, fmt.Errorf("invalid JSON: %w", err)
	}

	// ES: Comprueba que el flujo termine tras el primer objeto JSON.
	// EN: Verify that the stream ends right after the first JSON object.
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return MoviePatchInput{}, errors.New("request must contain one JSON object")
	}
	return input, nil
}

// ES: validateMovie comprueba las invariantes de título, director, año y puntuación.
// EN: validateMovie checks title, director, year, and rating invariants.
func validateMovie(input MovieInput) error {
	// ES: Verifica presencia y longitud máxima de título y director en runas UTF-8.
	// EN: Check non-empty presence and maximum UTF-8 rune length for title and director.
	if strings.TrimSpace(input.Title) == "" || utf8.RuneCountInString(input.Title) > 200 {
		return errors.New("title is required and must be at most 200 characters")
	}
	if strings.TrimSpace(input.Director) == "" || utf8.RuneCountInString(input.Director) > 200 {
		return errors.New("director is required and must be at most 200 characters")
	}

	// ES: Verifica rangos válidos de año cinematográfico y calificación.
	// EN: Verify valid cinema year and rating bounds.
	if input.Year < 1888 || input.Year > 2100 {
		return errors.New("year must be between 1888 and 2100")
	}
	if input.Rating < 0 || input.Rating > 10 {
		return errors.New("rating must be between 0 and 10")
	}
	return nil
}

// ES: parseMovieID convierte y valida identificadores enteros positivos.
// EN: parseMovieID parses and validates positive integer identifiers.
func parseMovieID(value string) (int64, error) {
	id, err := strconv.ParseInt(value, 10, 64)
	if err != nil || id < 1 {
		return 0, errors.New("id must be a positive integer")
	}
	return id, nil
}

// ES: writeJSON serializa un valor como respuesta HTTP con Content-Type application/json.
// EN: writeJSON serializes a value as an HTTP response with Content-Type application/json.
func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

// ES: writeError emite un mensaje de error uniforme en formato JSON.
// EN: writeError writes a uniform JSON-formatted error message.
func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
