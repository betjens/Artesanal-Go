package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestMovieCRUD comprueba creacion, lectura, actualizacion y eliminacion.
func TestMovieCRUD(t *testing.T) {
	handler := newHandler(newMemoryStore())
	create := httptest.NewRequest(http.MethodPost, "/movies", strings.NewReader(`{"title":"Arrival","director":"Denis Villeneuve","year":2016,"rating":8}`))
	created := httptest.NewRecorder()
	handler.ServeHTTP(created, create)
	if created.Code != http.StatusCreated || created.Header().Get("Location") != "/movies/1" {
		t.Fatalf("create status/location = %d/%q", created.Code, created.Header().Get("Location"))
	}

	get := httptest.NewRequest(http.MethodGet, "/movies/1", nil)
	read := httptest.NewRecorder()
	handler.ServeHTTP(read, get)
	var movie Movie
	if err := json.Unmarshal(read.Body.Bytes(), &movie); err != nil {
		t.Fatal(err)
	}
	if movie.Title != "Arrival" || movie.Year != 2016 || movie.Rating != 8 {
		t.Fatalf("movie = %+v", movie)
	}

	update := httptest.NewRequest(http.MethodPut, "/movies/1", strings.NewReader(`{"title":"Dune","director":"Denis Villeneuve","year":2021,"rating":8.5}`))
	updated := httptest.NewRecorder()
	handler.ServeHTTP(updated, update)
	if updated.Code != http.StatusOK || !strings.Contains(updated.Body.String(), `"title":"Dune"`) {
		t.Fatalf("update status/body = %d/%q", updated.Code, updated.Body.String())
	}

	remove := httptest.NewRequest(http.MethodDelete, "/movies/1", nil)
	deleted := httptest.NewRecorder()
	handler.ServeHTTP(deleted, remove)
	if deleted.Code != http.StatusNoContent {
		t.Fatalf("delete status = %d, want %d", deleted.Code, http.StatusNoContent)
	}
}

// TestMovieListFiltersAndPagination verifica busqueda por año, orden y limite.
func TestMovieListFiltersAndPagination(t *testing.T) {
	storage := newMemoryStore()
	storage.create(MovieInput{Title: "Dune", Director: "Denis Villeneuve", Year: 2021, Rating: 8})
	storage.create(MovieInput{Title: "Arrival", Director: "Denis Villeneuve", Year: 2016, Rating: 8})
	handler := newHandler(storage)
	request := httptest.NewRequest(http.MethodGet, "/movies?q=Denis&year=2016&sort=year&order=desc&limit=1&offset=0", nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	var movies []Movie
	if err := json.Unmarshal(response.Body.Bytes(), &movies); err != nil {
		t.Fatal(err)
	}
	if response.Code != http.StatusOK || len(movies) != 1 || movies[0].Title != "Arrival" {
		t.Fatalf("list status/movies = %d/%+v", response.Code, movies)
	}
}

// TestMovieValidationRejectsInvalidInputAndFilters comprueba datos incorrectos.
func TestMovieValidationRejectsInvalidInputAndFilters(t *testing.T) {
	for _, body := range []string{
		`{"title":" ","director":"Director","year":2020,"rating":5}`,
		`{"title":"Film","director":"Director","year":1700,"rating":5}`,
		`{"title":"Film","director":"Director","year":2020,"rating":11}`,
		`{"title":"Film","director":"Director","year":2020,"rating":5,"extra":true}`,
	} {
		request := httptest.NewRequest(http.MethodPost, "/movies", strings.NewReader(body))
		response := httptest.NewRecorder()
		newHandler(newMemoryStore()).ServeHTTP(response, request)
		if response.Code != http.StatusBadRequest {
			t.Errorf("POST body %q status = %d, want %d", body, response.Code, http.StatusBadRequest)
		}
	}
	request := httptest.NewRequest(http.MethodGet, "/movies?limit=101", nil)
	response := httptest.NewRecorder()
	newHandler(newMemoryStore()).ServeHTTP(response, request)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("invalid list filter status = %d, want %d", response.Code, http.StatusBadRequest)
	}
}

// TestMissingMovieReturns404 comprueba el estado de una película desconocida.
func TestMissingMovieReturns404(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/movies/99", nil)
	response := httptest.NewRecorder()
	newHandler(newMemoryStore()).ServeHTTP(response, request)
	if response.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusNotFound)
	}
}
