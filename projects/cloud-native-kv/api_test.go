package main

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestProtectedCRUD comprueba autorizacion y las operaciones basicas de clave-valor.
func TestProtectedCRUD(t *testing.T) {
	api := newHandler("01234567890123456789012345678901", newStore(4), slog.New(slog.NewJSONHandler(io.Discard, nil)))
	unauthorized := httptest.NewRecorder()
	api.ServeHTTP(unauthorized, httptest.NewRequest(http.MethodGet, "/kv/name", nil))
	if unauthorized.Code != http.StatusUnauthorized {
		t.Fatalf("unauthorized status = %d, want %d", unauthorized.Code, http.StatusUnauthorized)
	}

	put := httptest.NewRequest(http.MethodPut, "/kv/name", strings.NewReader(`{"value":"Artesanal"}`))
	put.Header.Set("Authorization", "Bearer 01234567890123456789012345678901")
	put.Header.Set("Content-Type", "application/json")
	putResponse := httptest.NewRecorder()
	api.ServeHTTP(putResponse, put)
	if putResponse.Code != http.StatusOK {
		t.Fatalf("put status = %d, want %d", putResponse.Code, http.StatusOK)
	}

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

// TestHealthIsPublic comprueba el health check sin API key.
func TestHealthIsPublic(t *testing.T) {
	api := newHandler("01234567890123456789012345678901", newStore(2), slog.New(slog.NewJSONHandler(io.Discard, nil)))
	response := httptest.NewRecorder()
	api.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if response.Code != http.StatusOK {
		t.Fatalf("health status = %d, want %d", response.Code, http.StatusOK)
	}
}
