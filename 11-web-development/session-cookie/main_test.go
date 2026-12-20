package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestSessionLifecycle comprueba la creacion, lectura y eliminacion de una sesion.
func TestSessionLifecycle(t *testing.T) {
	handler := handler(newSessionStore(true))
	create := httptest.NewRequest(http.MethodPost, "/session", strings.NewReader(`{"user":"ana"}`))
	created := httptest.NewRecorder()
	handler.ServeHTTP(created, create)
	if created.Code != http.StatusCreated {
		t.Fatalf("create status = %d, want %d", created.Code, http.StatusCreated)
	}
	cookie := created.Result().Cookies()[0]
	if !cookie.HttpOnly || !cookie.Secure || cookie.SameSite != http.SameSiteLaxMode {
		t.Fatalf("cookie flags = %+v", cookie)
	}

	get := httptest.NewRequest(http.MethodGet, "/session", nil)
	get.AddCookie(cookie)
	read := httptest.NewRecorder()
	handler.ServeHTTP(read, get)
	var result map[string]string
	if err := json.Unmarshal(read.Body.Bytes(), &result); err != nil {
		t.Fatalf("decode session response: %v", err)
	}
	if read.Code != http.StatusOK || result["user"] != "ana" {
		t.Fatalf("read status/body = %d/%v", read.Code, result)
	}

	remove := httptest.NewRequest(http.MethodDelete, "/session", nil)
	remove.AddCookie(cookie)
	deleted := httptest.NewRecorder()
	handler.ServeHTTP(deleted, remove)
	if deleted.Code != http.StatusNoContent {
		t.Fatalf("delete status = %d, want %d", deleted.Code, http.StatusNoContent)
	}

	getAgain := httptest.NewRequest(http.MethodGet, "/session", nil)
	getAgain.AddCookie(cookie)
	missing := httptest.NewRecorder()
	handler.ServeHTTP(missing, getAgain)
	if missing.Code != http.StatusUnauthorized {
		t.Fatalf("read after delete status = %d, want %d", missing.Code, http.StatusUnauthorized)
	}
}
