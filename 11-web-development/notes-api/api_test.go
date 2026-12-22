package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// testHandler crea un handler con fakeDB real y logging descartado para pruebas aisladas.
func testHandler(store noteStore) http.Handler {
	return newHandler(store, log.New(io.Discard, "", 0))
}

// TestCreateGetUpdateDelete verifica las cuatro operaciones basicas contra fakeDB.
func TestCreateGetUpdateDelete(t *testing.T) {
	store := newFakeDB()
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

// TestFakeDBListFilteringSortingAndPagination verifica el contrato observable de fakeDB.List.
func TestFakeDBListFilteringSortingAndPagination(t *testing.T) {
	store := newFakeDB()
	ctx := context.Background()
	for _, title := range []string{"Go Concurrency", "Go Interfaces", "Rust Basics"} {
		if _, err := store.Create(ctx, NoteInput{Title: title, Body: "nota"}); err != nil {
			t.Fatal(err)
		}
	}

	request := httptest.NewRequest(http.MethodGet, "/notes?q=Go&sort=title&order=asc&limit=1&offset=1", nil)
	response := httptest.NewRecorder()
	testHandler(store).ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	var notes []Note
	if err := json.Unmarshal(response.Body.Bytes(), &notes); err != nil {
		t.Fatal(err)
	}
	if len(notes) != 1 || notes[0].Title != "Go Interfaces" {
		t.Fatalf("filtered notes = %+v, want [Go Interfaces]", notes)
	}

	emptyPage := httptest.NewRecorder()
	testHandler(store).ServeHTTP(emptyPage, httptest.NewRequest(http.MethodGet, "/notes?offset=10", nil))
	if emptyPage.Code != http.StatusOK || strings.TrimSpace(emptyPage.Body.String()) != "[]" {
		t.Fatalf("high offset status/body = %d/%q", emptyPage.Code, emptyPage.Body.String())
	}
}

// TestFakeDBContextCancellationAndSimulatedFailure verifica cancelacion y errores ocultos al cliente.
func TestFakeDBContextCancellationAndSimulatedFailure(t *testing.T) {
	store := newFakeDB()
	canceledCtx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := store.List(canceledCtx, listFilter{limit: 10}); !errors.Is(err, context.Canceled) {
		t.Fatalf("List with canceled context error = %v, want context.Canceled", err)
	}

	store.setFailure(errors.New("simulated disk failure"))
	response := httptest.NewRecorder()
	testHandler(store).ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/notes", nil))
	if response.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusInternalServerError)
	}
	if strings.Contains(response.Body.String(), "simulated disk failure") {
		t.Fatalf("internal error leaked details: %s", response.Body.String())
	}
}

// TestListRejectsInvalidFilters comprueba que parametros fuera de rango no llegan al store.
func TestListRejectsInvalidFilters(t *testing.T) {
	for _, query := range []string{"?sort=other", "?limit=101", "?offset=-1", "?order=sideways"} {
		request := httptest.NewRequest(http.MethodGet, "/notes"+query, nil)
		response := httptest.NewRecorder()
		testHandler(newFakeDB()).ServeHTTP(response, request)
		if response.Code != http.StatusBadRequest {
			t.Errorf("GET /notes%s status = %d, want %d", query, response.Code, http.StatusBadRequest)
		}
	}
}

// TestCreateRejectsInvalidJSONAndTitle comprueba parseo y validacion antes de persistir.
func TestCreateRejectsInvalidJSONAndTitle(t *testing.T) {
	for _, body := range []string{`{"title":"  "}`, `{"title":"valid","extra":true}`, `not-json`, `{"title":"a"}{"title":"b"}`} {
		request := httptest.NewRequest(http.MethodPost, "/notes", strings.NewReader(body))
		response := httptest.NewRecorder()
		testHandler(newFakeDB()).ServeHTTP(response, request)
		if response.Code != http.StatusBadRequest {
			t.Errorf("POST body %q status = %d, want %d", body, response.Code, http.StatusBadRequest)
		}
	}
}

// TestMissingNoteReturns404 comprueba que un id desconocido o invalido devuelve el codigo adecuado.
func TestMissingNoteReturns404(t *testing.T) {
	handler := testHandler(newFakeDB())
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/notes/99", nil))
	if response.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusNotFound)
	}

	badID := httptest.NewRecorder()
	handler.ServeHTTP(badID, httptest.NewRequest(http.MethodGet, "/notes/0", nil))
	if badID.Code != http.StatusBadRequest {
		t.Fatalf("invalid ID status = %d, want %d", badID.Code, http.StatusBadRequest)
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
