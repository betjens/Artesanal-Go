// ES: Paquete main contiene las pruebas de integración HTTP y concurrencia optimista de movies-api.
// EN: Package main contains HTTP integration and optimistic concurrency tests for movies-api.
package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// ES: TestMovieCRUD comprueba el ciclo completo de creación, lectura, reemplazo y eliminación.
// EN: TestMovieCRUD verifies the full create, read, replace, and delete lifecycle.
func TestMovieCRUD(t *testing.T) {
	// ES: Crea una película mediante POST y verifica código 201 junto con cabecera Location.
	// EN: Create a movie via POST and verify status 201 along with the Location header.
	handler := newHandler(newMemoryStore())
	create := httptest.NewRequest(http.MethodPost, "/movies", strings.NewReader(`{"title":"Arrival","director":"Denis Villeneuve","year":2016,"rating":8}`))
	created := httptest.NewRecorder()
	handler.ServeHTTP(created, create)
	if created.Code != http.StatusCreated || created.Header().Get("Location") != "/movies/1" {
		t.Fatalf("create status/location = %d/%q", created.Code, created.Header().Get("Location"))
	}

	// ES: Recupera la película recién creada y comprueba su versión inicial 1.
	// EN: Retrieve the newly created movie and verify its initial version 1.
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

	// ES: Reemplaza la película con PUT y confirma el incremento a versión 2.
	// EN: Replace the movie with PUT and confirm the version increments to 2.
	update := httptest.NewRequest(http.MethodPut, "/movies/1", strings.NewReader(`{"title":"Dune","director":"Denis Villeneuve","year":2021,"rating":8.5}`))
	updated := httptest.NewRecorder()
	handler.ServeHTTP(updated, update)
	if updated.Code != http.StatusOK || !strings.Contains(updated.Body.String(), `"title":"Dune"`) || !strings.Contains(updated.Body.String(), `"version":2`) {
		t.Fatalf("update status/body = %d/%q", updated.Code, updated.Body.String())
	}

	// ES: Elimina el recurso y verifica respuesta 204 No Content.
	// EN: Delete the resource and verify a 204 No Content response.
	remove := httptest.NewRequest(http.MethodDelete, "/movies/1", nil)
	deleted := httptest.NewRecorder()
	handler.ServeHTTP(deleted, remove)
	if deleted.Code != http.StatusNoContent {
		t.Fatalf("delete status = %d, want %d", deleted.Code, http.StatusNoContent)
	}
}

// ES: TestMovieListFiltersAndPagination verifica búsqueda textual, filtro por año, orden y límite.
// EN: TestMovieListFiltersAndPagination verifies text search, year filter, sorting, and limit.
func TestMovieListFiltersAndPagination(t *testing.T) {
	// ES: Prepara dos películas en memoria y ejecuta una consulta filtrada por director y año.
	// EN: Seed two movies in memory and execute a query filtered by director and year.
	storage := newMemoryStore()
	storage.create(MovieInput{Title: "Dune", Director: "Denis Villeneuve", Year: 2021, Rating: 8})
	storage.create(MovieInput{Title: "Arrival", Director: "Denis Villeneuve", Year: 2016, Rating: 8})
	handler := newHandler(storage)
	request := httptest.NewRequest(http.MethodGet, "/movies?q=Denis&year=2016&sort=year&order=desc&limit=1&offset=0", nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	// ES: Comprueba que solo coincida Arrival y que X-Total-Count refleje 1 resultado.
	// EN: Verify that only Arrival matches and X-Total-Count reflects 1 result.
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

// ES: TestMovieListTotalCountBeforePagination comprueba que X-Total-Count reporte el total filtrado antes de paginar.
// EN: TestMovieListTotalCountBeforePagination checks that X-Total-Count reports the filtered total before pagination.
func TestMovieListTotalCountBeforePagination(t *testing.T) {
	// ES: Siembra cuatro películas donde tres coinciden con la consulta q=Denis.
	// EN: Seed four movies where three match the query q=Denis.
	storage := newMemoryStore()
	storage.create(MovieInput{Title: "Arrival", Director: "Denis Villeneuve", Year: 2016, Rating: 8.0})
	storage.create(MovieInput{Title: "Sicario", Director: "Denis Villeneuve", Year: 2015, Rating: 7.6})
	storage.create(MovieInput{Title: "Dune", Director: "Denis Villeneuve", Year: 2021, Rating: 8.2})
	storage.create(MovieInput{Title: "Memento", Director: "Christopher Nolan", Year: 2000, Rating: 8.4})

	// ES: Solicita la segunda página de tamaño 1 ordenada ascendentemente por año.
	// EN: Request the second page of size 1 sorted ascending by year.
	handler := newHandler(storage)
	request := httptest.NewRequest(http.MethodGet, "/movies?q=Denis&sort=year&order=asc&limit=1&offset=1", nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	// ES: Verifica que X-Total-Count sea 3 aunque la página devuelva 1 elemento.
	// EN: Verify X-Total-Count is 3 even though the page returns 1 item.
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

// ES: TestMoviePatchPartialAndOptimisticConcurrency verifica PATCH parcial, detección 409 Conflict y atomicidad ante errores.
// EN: TestMoviePatchPartialAndOptimisticConcurrency verifies partial PATCH, 409 Conflict detection, and atomicity on error.
func TestMoviePatchPartialAndOptimisticConcurrency(t *testing.T) {
	// ES: Crea una película inicial en versión 1.
	// EN: Create an initial movie at version 1.
	storage := newMemoryStore()
	created := storage.create(MovieInput{Title: "Arrival", Director: "Denis Villeneuve", Year: 2016, Rating: 8.0})
	if created.Version != 1 {
		t.Fatalf("initial version = %d, want 1", created.Version)
	}
	handler := newHandler(storage)

	// ES: Aplica un PATCH parcial válido con expected_version=1 y verifica avance a versión 2.
	// EN: Apply a valid partial PATCH with expected_version=1 and verify advancement to version 2.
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

	// ES: Reintenta con expected_version obsoleto y comprueba respuesta 409 Conflict.
	// EN: Retry with a stale expected_version and check for a 409 Conflict response.
	staleReq := httptest.NewRequest(http.MethodPatch, "/movies/1", strings.NewReader(`{"title":"Arrival Director Cut","expected_version":1}`))
	staleRes := httptest.NewRecorder()
	handler.ServeHTTP(staleRes, staleReq)
	if staleRes.Code != http.StatusConflict {
		t.Fatalf("stale patch status = %d, want %d", staleRes.Code, http.StatusConflict)
	}

	// ES: Envía una calificación inválida y confirma que el registro almacenado permanece intacto.
	// EN: Send an invalid rating and confirm the stored record remains untouched.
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

// ES: TestMovieValidationRejectsInvalidInputAndFilters comprueba el rechazo 400 ante cargas útiles y filtros inválidos.
// EN: TestMovieValidationRejectsInvalidInputAndFilters checks 400 rejection for invalid payloads and filters.
func TestMovieValidationRejectsInvalidInputAndFilters(t *testing.T) {
	// ES: Recorre distintos cuerpos JSON inválidos asegurando código 400 Bad Request.
	// EN: Iterate over invalid JSON payloads ensuring a 400 Bad Request status.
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

	// ES: Verifica que un límite de paginación fuera de rango también devuelva 400.
	// EN: Verify that an out-of-range pagination limit also returns 400.
	request := httptest.NewRequest(http.MethodGet, "/movies?limit=101", nil)
	response := httptest.NewRecorder()
	newHandler(newMemoryStore()).ServeHTTP(response, request)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("invalid list filter status = %d, want %d", response.Code, http.StatusBadRequest)
	}
}

// ES: TestMissingMovieReturns404 comprueba que consultar un identificador inexistente devuelva 404 Not Found.
// EN: TestMissingMovieReturns404 checks that querying a non-existent identifier returns 404 Not Found.
func TestMissingMovieReturns404(t *testing.T) {
	// ES: Ejecuta GET sobre un ID ausente y verifica el código 404.
	// EN: Execute GET on a missing ID and verify the 404 status code.
	request := httptest.NewRequest(http.MethodGet, "/movies/99", nil)
	response := httptest.NewRecorder()
	newHandler(newMemoryStore()).ServeHTTP(response, request)
	if response.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusNotFound)
	}
}
