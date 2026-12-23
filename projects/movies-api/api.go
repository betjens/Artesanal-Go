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

type Movie struct {
	ID       int64   `json:"id"`
	Title    string  `json:"title"`
	Director string  `json:"director"`
	Year     int     `json:"year"`
	Rating   float64 `json:"rating"`
	Version  int     `json:"version"`
}

type MovieInput struct {
	Title    string  `json:"title"`
	Director string  `json:"director"`
	Year     int     `json:"year"`
	Rating   float64 `json:"rating"`
}

type MoviePatchInput struct {
	Title           *string  `json:"title"`
	Director        *string  `json:"director"`
	Year            *int     `json:"year"`
	Rating          *float64 `json:"rating"`
	ExpectedVersion *int     `json:"expected_version"`
}

type movieAPI struct {
	store movieStore
}

// newHandler registra rutas de salud y CRUD de películas.
func newHandler(store movieStore) http.Handler {
	api := &movieAPI{store: store}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", api.health)
	mux.HandleFunc("GET /movies", api.list)
	mux.HandleFunc("POST /movies", api.create)
	mux.HandleFunc("GET /movies/{id}", api.get)
	mux.HandleFunc("PUT /movies/{id}", api.update)
	mux.HandleFunc("PATCH /movies/{id}", api.patch)
	mux.HandleFunc("DELETE /movies/{id}", api.delete)
	return mux
}

// health responde si el proceso esta disponible.
func (api *movieAPI) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// list aplica filtros, fija X-Total-Count y devuelve la pagina solicitada.
func (api *movieAPI) list(w http.ResponseWriter, r *http.Request) {
	filter, err := parseMovieFilter(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	items, total := api.store.list(filter)
	w.Header().Set("X-Total-Count", strconv.Itoa(total))
	writeJSON(w, http.StatusOK, items)
}

// create valida y agrega una película.
func (api *movieAPI) create(w http.ResponseWriter, r *http.Request) {
	input, err := decodeMovieInput(w, r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := validateMovie(input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	input.Title = strings.TrimSpace(input.Title)
	input.Director = strings.TrimSpace(input.Director)
	movie := api.store.create(input)
	w.Header().Set("Location", "/movies/"+strconv.FormatInt(movie.ID, 10))
	writeJSON(w, http.StatusCreated, movie)
}

// get recupera una película por ID.
func (api *movieAPI) get(w http.ResponseWriter, r *http.Request) {
	id, err := parseMovieID(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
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

// update valida y reemplaza los campos de una película.
func (api *movieAPI) update(w http.ResponseWriter, r *http.Request) {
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

// patch actualiza parcialmente una película y verifica expected_version si se envia.
func (api *movieAPI) patch(w http.ResponseWriter, r *http.Request) {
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

// delete elimina una película existente.
func (api *movieAPI) delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseMovieID(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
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

// parseMovieFilter valida los filtros de busqueda, orden y paginacion.
func parseMovieFilter(r *http.Request) (movieFilter, error) {
	filter := movieFilter{query: strings.TrimSpace(r.URL.Query().Get("q")), sort: "title", order: "asc", limit: 20}
	if value := r.URL.Query().Get("year"); value != "" {
		year, err := strconv.Atoi(value)
		if err != nil || year < 1888 || year > 2100 {
			return movieFilter{}, errors.New("year must be between 1888 and 2100")
		}
		filter.year = year
	}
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

// decodeMovieInput limita el cuerpo y acepta exactamente un objeto JSON.
func decodeMovieInput(w http.ResponseWriter, r *http.Request) (MovieInput, error) {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	decoder.DisallowUnknownFields()
	var input MovieInput
	if err := decoder.Decode(&input); err != nil {
		return MovieInput{}, fmt.Errorf("invalid JSON: %w", err)
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return MovieInput{}, errors.New("request must contain one JSON object")
	}
	return input, nil
}

// decodeMoviePatchInput decodifica un objeto JSON de actualizacion parcial.
func decodeMoviePatchInput(w http.ResponseWriter, r *http.Request) (MoviePatchInput, error) {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	decoder.DisallowUnknownFields()
	var input MoviePatchInput
	if err := decoder.Decode(&input); err != nil {
		return MoviePatchInput{}, fmt.Errorf("invalid JSON: %w", err)
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return MoviePatchInput{}, errors.New("request must contain one JSON object")
	}
	return input, nil
}

// validateMovie comprueba titulo, director, año y puntuacion.
func validateMovie(input MovieInput) error {
	if strings.TrimSpace(input.Title) == "" || utf8.RuneCountInString(input.Title) > 200 {
		return errors.New("title is required and must be at most 200 characters")
	}
	if strings.TrimSpace(input.Director) == "" || utf8.RuneCountInString(input.Director) > 200 {
		return errors.New("director is required and must be at most 200 characters")
	}
	if input.Year < 1888 || input.Year > 2100 {
		return errors.New("year must be between 1888 and 2100")
	}
	if input.Rating < 0 || input.Rating > 10 {
		return errors.New("rating must be between 0 and 10")
	}
	return nil
}

// parseMovieID acepta identificadores enteros positivos.
func parseMovieID(value string) (int64, error) {
	id, err := strconv.ParseInt(value, 10, 64)
	if err != nil || id < 1 {
		return 0, errors.New("id must be a positive integer")
	}
	return id, nil
}

// writeJSON serializa una respuesta JSON.
func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

// writeError usa el mismo formato JSON en errores de entrada.
func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
