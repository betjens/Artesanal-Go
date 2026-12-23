// ES: Pruebas del ciclo de vida completo de sesiones basadas en cookies seguras (creacion, lectura y cierre).
// EN: Tests for the full lifecycle of secure cookie-based sessions (creation, retrieval, and logout).
package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// ES: TestSessionLifecycle comprueba la creacion, lectura autenticada y eliminacion de una sesion.
// EN: TestSessionLifecycle verifies creating, authenticated reading, and deleting a session.
func TestSessionLifecycle(t *testing.T) {
	// ES: Crear sesion con POST /session y verificar atributos de seguridad de la cookie emitida.
	// EN: Create session via POST /session and verify security attributes on the issued cookie.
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

	// ES: Consultar GET /session adjuntando la cookie y confirmar la identidad devuelta.
	// EN: Query GET /session attaching the cookie and confirm the returned user identity.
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

	// ES: Cerrar sesion con DELETE /session y comprobar que reutilizar la cookie devuelve 401 Unauthorized.
	// EN: Log out with DELETE /session and verify that reusing the cookie returns 401 Unauthorized.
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
