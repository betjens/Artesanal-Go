// ES: Pruebas unitarias y HTTP para CRUD de notas, PATCH con OCC, paginacion, migraciones SQL embebidas y manejo de fallos.
// EN: Unit and HTTP tests for notes CRUD, PATCH with OCC, pagination, embedded SQL migrations, and failure handling.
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

// ES: testHandler construye el handler HTTP silenciando los logs para pruebas rapidas.
// EN: testHandler builds the HTTP handler with discarded logs for clean test output.
func testHandler(store noteStore) http.Handler {
	return newHandler(store, log.New(io.Discard, "", 0))
}

// ES: TestCreateGetUpdatePatchOCCAndDelete verifica CRUD completo, PATCH parcial y Optimistic Concurrency Control (409).
// EN: TestCreateGetUpdatePatchOCCAndDelete verifies full CRUD, partial PATCH, and Optimistic Concurrency Control (409).
func TestCreateGetUpdatePatchOCCAndDelete(t *testing.T) {
	store := newFakeDB()
	handler := testHandler(store)

	// ES: Crear una nota nueva y comprobar 201 Created junto con la cabecera Location.
	// EN: Create a new note and verify 201 Created along with the Location header.
	create := httptest.NewRequest(http.MethodPost, "/notes", strings.NewReader(`{"title":"  First note  ","body":"body"}`))
	createResponse := httptest.NewRecorder()
	handler.ServeHTTP(createResponse, create)
	if createResponse.Code != http.StatusCreated || createResponse.Header().Get("Location") != "/notes/1" {
		t.Fatalf("create status/location = %d/%q", createResponse.Code, createResponse.Header().Get("Location"))
	}

	// ES: Leer la nota creada y verificar que el titulo fue recortado y Version inicia en 1.
	// EN: Read the created note and verify the title was trimmed and Version starts at 1.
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

	// ES: PATCH parcial cambiando solo body con expected_version=1 -> pasa a version=2 conservando Title.
	// EN: Partial PATCH updating only body with expected_version=1 -> advances to version=2 while keeping Title.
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

	// ES: Segundo cliente concurrente intenta PATCH con expected_version=1 obsoleta -> 409 Conflict.
	// EN: Second concurrent client attempts PATCH with stale expected_version=1 -> 409 Conflict.
	patchStale := httptest.NewRequest(http.MethodPatch, "/notes/1", strings.NewReader(`{"title":"Lost Update?","expected_version":1}`))
	patchStaleResp := httptest.NewRecorder()
	handler.ServeHTTP(patchStaleResp, patchStale)
	if patchStaleResp.Code != http.StatusConflict {
		t.Fatalf("stale PATCH status = %d, want 409 Conflict", patchStaleResp.Code)
	}

	// ES: Reemplazar con PUT y finalmente eliminar con DELETE comprobando 204 No Content.
	// EN: Replace with PUT and finally remove with DELETE verifying 204 No Content.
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

// ES: TestFakeDBListFilteringSortingPaginationAndTotalCount verifica filtrado y cabecera X-Total-Count.
// EN: TestFakeDBListFilteringSortingPaginationAndTotalCount verifies filtering and the X-Total-Count header.
func TestFakeDBListFilteringSortingPaginationAndTotalCount(t *testing.T) {
	// ES: Sembrar tres notas para probar busqueda por subcadena, orden ascendente y desplazamiento.
	// EN: Seed three notes to test substring search, ascending sort, and pagination offset.
	store := newFakeDB()
	ctx := context.Background()
	for _, title := range []string{"Go Concurrency", "Go Interfaces", "Rust Basics"} {
		if _, err := store.Create(ctx, NoteInput{Title: title, Body: "nota"}); err != nil {
			t.Fatal(err)
		}
	}

	// ES: Consultar la segunda coincidencia de "Go" y confirmar X-Total-Count=2 con un unico elemento devuelto.
	// EN: Query the second match for "Go" and confirm X-Total-Count=2 with a single returned item.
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

// ES: TestEmbeddedSQLMigrationsApplyIdempotentlyAndRollback verifica el gestor de migraciones SQL embebidas.
// EN: TestEmbeddedSQLMigrationsApplyIdempotentlyAndRollback verifies the embedded SQL migration runner.
func TestEmbeddedSQLMigrationsApplyIdempotentlyAndRollback(t *testing.T) {
	target := newFakeSQLMigrationTarget()
	ctx := context.Background()

	// ES: Aplicar todas las migraciones `.up.sql` en orden lexicografico.
	// EN: Apply all `.up.sql` migrations in lexicographical order.
	if err := MigrateUp(ctx, embeddedMigrations, target); err != nil {
		t.Fatalf("MigrateUp error: %v", err)
	}
	applied := target.AppliedVersions()
	if len(applied) != 2 || applied[0] != "0001_create_notes" || applied[1] != "0002_add_notes_version" {
		t.Fatalf("applied migrations = %v, want [0001_create_notes 0002_add_notes_version]", applied)
	}

	// ES: Segunda ejecucion idempotente: no vuelve a aplicar migraciones ya registradas.
	// EN: Second idempotent run: does not re-apply migrations already recorded.
	if err := MigrateUp(ctx, embeddedMigrations, target); err != nil {
		t.Fatalf("second MigrateUp error: %v", err)
	}
	if len(target.historyLog) != 2 {
		t.Fatalf("historyLog len = %d, want 2 (idempotent)", len(target.historyLog))
	}

	// ES: Rollback de la ultima migracion aplicada.
	// EN: Roll back the last applied migration.
	if err := MigrateDownLast(ctx, embeddedMigrations, target); err != nil {
		t.Fatalf("MigrateDownLast error: %v", err)
	}
	if remaining := target.AppliedVersions(); len(remaining) != 1 || remaining[0] != "0001_create_notes" {
		t.Fatalf("remaining after rollback = %v, want [0001_create_notes]", remaining)
	}
}

// ES: TestFakeDBContextCancellationAndSimulatedFailure verifica cancelacion y errores internos ocultos al cliente.
// EN: TestFakeDBContextCancellationAndSimulatedFailure verifies context cancellation and hidden internal errors.
func TestFakeDBContextCancellationAndSimulatedFailure(t *testing.T) {
	// ES: Comprobar que un contexto cancelado aborta inmediatamente la consulta al fakeDB.
	// EN: Verify that a canceled context immediately aborts the fakeDB query.
	store := newFakeDB()
	canceledCtx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, _, err := store.List(canceledCtx, listFilter{limit: 10}); !errors.Is(err, context.Canceled) {
		t.Fatalf("List with canceled context error = %v, want context.Canceled", err)
	}

	// ES: Inyectar un fallo de almacenamiento y comprobar que el HTTP 500 no filtra detalles internos.
	// EN: Inject a storage failure and verify that HTTP 500 does not leak internal error details.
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

// ES: TestRejectsInvalidFiltersJSONAndEmptyPatch comprueba parseo y validacion antes de persistir.
// EN: TestRejectsInvalidFiltersJSONAndEmptyPatch verifies query/body parsing and validation before persisting.
func TestRejectsInvalidFiltersJSONAndEmptyPatch(t *testing.T) {
	handler := testHandler(newFakeDB())

	// ES: Rechazar parametros de consulta fuera de rango o columnas no permitidas con 400 Bad Request.
	// EN: Reject out-of-range query parameters or disallowed sort columns with 400 Bad Request.
	for _, query := range []string{"?sort=other", "?limit=101", "?offset=-1", "?order=sideways"} {
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/notes"+query, nil))
		if response.Code != http.StatusBadRequest {
			t.Errorf("GET /notes%s status = %d, want 400", query, response.Code)
		}
	}

	// ES: Rechazar JSON invalido, campos desconocidos, objetos concatenados y PATCH vacio.
	// EN: Reject invalid JSON, unknown fields, concatenated objects, and empty PATCH payloads.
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
