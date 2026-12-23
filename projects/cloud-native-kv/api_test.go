// ES: Pruebas HTTP de autorización por API key, ciclo CRUD y endpoint público de salud.
// EN: HTTP tests for API key authorization, CRUD lifecycle, and the public health endpoint.
package main

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// ES: TestProtectedCRUD comprueba el rechazo sin credenciales y las operaciones PUT, GET y DELETE.
// EN: TestProtectedCRUD verifies unauthenticated rejection and authenticated PUT, GET, and DELETE calls.
func TestProtectedCRUD(t *testing.T) {
	// ES: Verifica que el acceso sin cabecera Bearer sea rechazado con 401 Unauthorized.
	// EN: Verify that accessing a key without a Bearer header fails with 401 Unauthorized.
	api := newHandler("01234567890123456789012345678901", newStore(4), slog.New(slog.NewJSONHandler(io.Discard, nil)))
	unauthorized := httptest.NewRecorder()
	api.ServeHTTP(unauthorized, httptest.NewRequest(http.MethodGet, "/kv/name", nil))
	if unauthorized.Code != http.StatusUnauthorized {
		t.Fatalf("unauthorized status = %d, want %d", unauthorized.Code, http.StatusUnauthorized)
	}

	// ES: Almacena un valor autenticado mediante PUT /kv/name.
	// EN: Store an authenticated value via PUT /kv/name.
	put := httptest.NewRequest(http.MethodPut, "/kv/name", strings.NewReader(`{"value":"Artesanal"}`))
	put.Header.Set("Authorization", "Bearer 01234567890123456789012345678901")
	put.Header.Set("Content-Type", "application/json")
	putResponse := httptest.NewRecorder()
	api.ServeHTTP(putResponse, put)
	if putResponse.Code != http.StatusOK {
		t.Fatalf("put status = %d, want %d", putResponse.Code, http.StatusOK)
	}

	// ES: Lee la clave recién escrita y luego la elimina esperando 204 No Content.
	// EN: Read back the newly written key and then delete it expecting 204 No Content.
	get := httptest.NewRequest(http.MethodGet, "/kv/name", nil)
	get.Header.Set("Authorization", "Bearer 01234567890123456789012345678901")
	getResponse := httptest.NewRecorder()
	api.ServeHTTP(getResponse, get)
	if getResponse.Code != http.StatusOK || !strings.Contains(getResponse.Body.String(), `"value":"Artesanal"`) {
		t.Fatalf("get status/body = %d/%q", getResponse.Code, getResponse.Body.String())
	}

	remove := httptest.NewRequest(http.MethodDelete, "/kv/name", nil)
	remove.Header.Set("Authorization", "Bearer 01234567890123456789012345678901")
	removeResponse := httptest.NewRecorder()
	api.ServeHTTP(removeResponse, remove)
	if removeResponse.Code != http.StatusNoContent {
		t.Fatalf("delete status = %d, want %d", removeResponse.Code, http.StatusNoContent)
	}
}

// ES: TestHealthIsPublic comprueba que /healthz responda 200 OK sin exigir API key.
// EN: TestHealthIsPublic verifies that /healthz returns 200 OK without requiring an API key.
func TestHealthIsPublic(t *testing.T) {
	// ES: Invoca GET /healthz sin credenciales para simular sondas de Kubernetes.
	// EN: Invoke GET /healthz without credentials to simulate Kubernetes probes.
	api := newHandler("01234567890123456789012345678901", newStore(2), slog.New(slog.NewJSONHandler(io.Discard, nil)))
	response := httptest.NewRecorder()
	api.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if response.Code != http.StatusOK {
		t.Fatalf("health status = %d, want %d", response.Code, http.StatusOK)
	}
}
