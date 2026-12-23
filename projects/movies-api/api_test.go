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
	if movie.Title != "Arrival" || movie.Year != 2016 || movie.Rating != 8 || movie.Version != 1 {
		t.Fatalf("movie = %+v", movie)
	}

	update := httptest.NewRequest(http.MethodPut, "/movies/1", strings.NewReader(`{"title":"Dune","director":"Denis Villeneuve","year":2021,"rating":8.5}`))
	updated := httptest.NewRecorder()
	handler.ServeHTTP(updated, update)
	if updated.Code != http.StatusOK || !strings.Contains(updated.Body.String(), `"title":"Dune"`) || !strings.Contains(updated.Body.String(), `"version":2`) {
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
	if got := response.Header().Get("X-Total-Count"); got != "1" {
		t.Fatalf("X-Total-Count = %q, want 1", got)
	}
}

// TestMovieListTotalCountBeforePagination comprueba X-Total-Count con filtro y paginacion.
func TestMovieListTotalCountBeforePagination(t *testing.T) {
	storage := newMemoryStore()
	storage.create(MovieInput{Title: "Arrival", Director: "Denis Villeneuve", Year: 2016, Rating: 8.0})
	storage.create(MovieInput{Title: "Sicario", Director: "Denis Villeneuve", Year: 2015, Rating: 7.6})
	storage.create(MovieInput{Title: "Dune", Director: "Denis Villeneuve", Year: 2021, Rating: 8.2})
	storage.create(MovieInput{Title: "Memento", Director: "Christopher Nolan", Year: 2000, Rating: 8.4})

	handler := newHandler(storage)
	request := httptest.NewRequest(http.MethodGet, "/movies?q=Denis&sort=year&order=asc&limit=1&offset=1", nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	if got := response.Header().Get("X-Total-Count"); got != "3" {
		t.Fatalf("X-Total-Count = %q, want 3", got)
	}
	var movies []Movie
	if err := json.Unmarshal(response.Body.Bytes(), &movies); err != nil {
		t.Fatal(err)
	}
	if len(movies) != 1 || movies[0].Title != "Arrival" {
		t.Fatalf("page movies = %+v", movies)
	}
}

// TestMoviePatchPartialAndOptimisticConcurrency verifica PATCH parcial y 409 Conflict.
func TestMoviePatchPartialAndOptimisticConcurrency(t *testing.T) {
	storage := newMemoryStore()
	created := storage.create(MovieInput{Title: "Arrival", Director: "Denis Villeneuve", Year: 2016, Rating: 8.0})
	if created.Version != 1 {
		t.Fatalf("initial version = %d, want 1", created.Version)
	}
	handler := newHandler(storage)

	patchReq := httptest.NewRequest(http.MethodPatch, "/movies/1", strings.NewReader(`{"rating":8.7,"expected_version":1}`))
	patchRes := httptest.NewRecorder()
	handler.ServeHTTP(patchRes, patchReq)
	if patchRes.Code != http.StatusOK {
		t.Fatalf("patch status = %d, body = %s", patchRes.Code, patchRes.Body.String())
	}
	var updated Movie
	if err := json.Unmarshal(patchRes.Body.Bytes(), &updated); err != nil {
		t.Fatal(err)
	}
	if updated.Title != "Arrival" || updated.Director != "Denis Villeneuve" || updated.Year != 2016 || updated.Rating != 8.7 || updated.Version != 2 {
		t.Fatalf("patched movie = %+v", updated)
	}

	staleReq := httptest.NewRequest(http.MethodPatch, "/movies/1", strings.NewReader(`{"title":"Arrival Director Cut","expected_version":1}`))
	staleRes := httptest.NewRecorder()
	handler.ServeHTTP(staleRes, staleReq)
	if staleRes.Code != http.StatusConflict {
		t.Fatalf("stale patch status = %d, want %d", staleRes.Code, http.StatusConflict)
	}

	invalidReq := httptest.NewRequest(http.MethodPatch, "/movies/1", strings.NewReader(`{"rating":15}`))
	invalidRes := httptest.NewRecorder()
	handler.ServeHTTP(invalidRes, invalidReq)
	if invalidRes.Code != http.StatusBadRequest {
		t.Fatalf("invalid patch status = %d, want %d", invalidRes.Code, http.StatusBadRequest)
	}

	current, err := storage.get(1)
	if err != nil {
		t.Fatal(err)
	}
	if current.Title != "Arrival" || current.Version != 2 {
		t.Fatalf("movie changed after failed patch: %+v", current)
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
