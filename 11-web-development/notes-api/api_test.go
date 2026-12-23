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

func testHandler(store noteStore) http.Handler {
	return newHandler(store, log.New(io.Discard, "", 0))
}

// TestCreateGetUpdatePatchOCCAndDelete verifica CRUD completo, PATCH parcial y Optimistic Concurrency Control (409).
func TestCreateGetUpdatePatchOCCAndDelete(t *testing.T) {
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
	if note.Title != "First note" || note.Body != "body" || note.Version != 1 {
		t.Fatalf("created note = %+v", note)
	}

	// PATCH parcial cambiando solo body con expected_version=1 -> pasa a version=2 conservando Title!
	patchOK := httptest.NewRequest(http.MethodPatch, "/notes/1", strings.NewReader(`{"body":"patched body","expected_version":1}`))
	patchOKResp := httptest.NewRecorder()
	handler.ServeHTTP(patchOKResp, patchOK)
	if patchOKResp.Code != http.StatusOK {
		t.Fatalf("PATCH status = %d, want 200 (%s)", patchOKResp.Code, patchOKResp.Body.String())
	}
	if err := json.Unmarshal(patchOKResp.Body.Bytes(), &note); err != nil {
		t.Fatal(err)
	}
	if note.Title != "First note" || note.Body != "patched body" || note.Version != 2 {
		t.Fatalf("patched note = %+v", note)
	}

	// Segundo cliente concurrente intenta PATCH con expected_version=1 obsoleta -> 409 Conflict!
	patchStale := httptest.NewRequest(http.MethodPatch, "/notes/1", strings.NewReader(`{"title":"Lost Update?","expected_version":1}`))
	patchStaleResp := httptest.NewRecorder()
	handler.ServeHTTP(patchStaleResp, patchStale)
	if patchStaleResp.Code != http.StatusConflict {
		t.Fatalf("stale PATCH status = %d, want 409 Conflict", patchStaleResp.Code)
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

// TestFakeDBListFilteringSortingPaginationAndTotalCount verifica filtrado y cabecera X-Total-Count.
func TestFakeDBListFilteringSortingPaginationAndTotalCount(t *testing.T) {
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
	if response.Code != http.StatusOK || response.Header().Get("X-Total-Count") != "2" {
		t.Fatalf("status=%d X-Total-Count=%q, want 200 and \"2\"", response.Code, response.Header().Get("X-Total-Count"))
	}
	var notes []Note
	if err := json.Unmarshal(response.Body.Bytes(), &notes); err != nil {
		t.Fatal(err)
	}
	if len(notes) != 1 || notes[0].Title != "Go Interfaces" {
		t.Fatalf("filtered notes = %+v, want [Go Interfaces]", notes)
	}
}

// TestEmbeddedSQLMigrationsApplyIdempotentlyAndRollback verifica el gestor de migraciones SQL embebidas.
func TestEmbeddedSQLMigrationsApplyIdempotentlyAndRollback(t *testing.T) {
	target := newFakeSQLMigrationTarget()
	ctx := context.Background()

	if err := MigrateUp(ctx, embeddedMigrations, target); err != nil {
		t.Fatalf("MigrateUp error: %v", err)
	}
	applied := target.AppliedVersions()
	if len(applied) != 2 || applied[0] != "0001_create_notes" || applied[1] != "0002_add_notes_version" {
		t.Fatalf("applied migrations = %v, want [0001_create_notes 0002_add_notes_version]", applied)
	}

	// Segunda ejecucion idempotente: no vuelve a aplicar migraciones ya registradas.
	if err := MigrateUp(ctx, embeddedMigrations, target); err != nil {
		t.Fatalf("second MigrateUp error: %v", err)
	}
	if len(target.historyLog) != 2 {
		t.Fatalf("historyLog len = %d, want 2 (idempotent)", len(target.historyLog))
	}

	// Rollback de la ultima migracion.
	if err := MigrateDownLast(ctx, embeddedMigrations, target); err != nil {
		t.Fatalf("MigrateDownLast error: %v", err)
	}
	if remaining := target.AppliedVersions(); len(remaining) != 1 || remaining[0] != "0001_create_notes" {
		t.Fatalf("remaining after rollback = %v, want [0001_create_notes]", remaining)
	}
}

// TestFakeDBContextCancellationAndSimulatedFailure verifica cancelacion y errores ocultos al cliente.
func TestFakeDBContextCancellationAndSimulatedFailure(t *testing.T) {
	store := newFakeDB()
	canceledCtx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, _, err := store.List(canceledCtx, listFilter{limit: 10}); !errors.Is(err, context.Canceled) {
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

// TestRejectsInvalidFiltersJSONAndEmptyPatch comprueba parseo y validacion antes de persistir.
func TestRejectsInvalidFiltersJSONAndEmptyPatch(t *testing.T) {
	handler := testHandler(newFakeDB())
	for _, query := range []string{"?sort=other", "?limit=101", "?offset=-1", "?order=sideways"} {
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/notes"+query, nil))
		if response.Code != http.StatusBadRequest {
			t.Errorf("GET /notes%s status = %d, want 400", query, response.Code)
		}
	}
	for _, body := range []string{`{"title":"  "}`, `{"title":"valid","extra":true}`, `not-json`, `{"title":"a"}{"title":"b"}`} {
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/notes", strings.NewReader(body)))
		if response.Code != http.StatusBadRequest {
			t.Errorf("POST body %q status = %d, want 400", body, response.Code)
		}
	}
	emptyPatch := httptest.NewRecorder()
	handler.ServeHTTP(emptyPatch, httptest.NewRequest(http.MethodPatch, "/notes/1", strings.NewReader(`{}`)))
	if emptyPatch.Code != http.StatusBadRequest {
		t.Fatalf("empty PATCH status = %d, want 400", emptyPatch.Code)
	}
}
