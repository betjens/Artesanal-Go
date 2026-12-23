// ES: Pruebas de autenticacion JWT, autorizacion por roles, integridad criptografica, CORS y rate limiting.
// EN: Tests for JWT authentication, role-based authorization, cryptographic integrity, CORS, and rate limiting.
package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// ES: TestLoginAndAuthorization comprueba login valido, emision de token y control de acceso por rol.
// EN: TestLoginAndAuthorization verifies valid login, token issuance, and role-based access control.
func TestLoginAndAuthorization(t *testing.T) {
	// ES: Autenticar como admin y extraer el token JWT devuelto por POST /login.
	// EN: Authenticate as admin and extract the JWT token returned by POST /login.
	secret := []byte(strings.Repeat("x", 32))
	handler, err := newHandler(secret, "http://localhost:3000")
	if err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(`{"username":"admin","password":"demo"}`))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("login status = %d, want %d", response.Code, http.StatusOK)
	}
	var result map[string]string
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}

	// ES: Confirmar acceso 200 OK a /admin con rol admin y rechazo 403 Forbidden con rol user.
	// EN: Confirm 200 OK access to /admin with admin role and 403 Forbidden rejection with user role.
	admin := httptest.NewRequest(http.MethodGet, "/admin", nil)
	admin.Header.Set("Authorization", "Bearer "+result["token"])
	adminResponse := httptest.NewRecorder()
	handler.ServeHTTP(adminResponse, admin)
	if adminResponse.Code != http.StatusOK {
		t.Fatalf("admin status = %d, want %d", adminResponse.Code, http.StatusOK)
	}
	userToken, err := signToken(secret, claims{Username: "reader", Role: "user", Expires: time.Now().Add(time.Minute).Unix()})
	if err != nil {
		t.Fatal(err)
	}
	reader := httptest.NewRequest(http.MethodGet, "/admin", nil)
	reader.Header.Set("Authorization", "Bearer "+userToken)
	readerResponse := httptest.NewRecorder()
	handler.ServeHTTP(readerResponse, reader)
	if readerResponse.Code != http.StatusForbidden {
		t.Fatalf("reader status = %d, want %d", readerResponse.Code, http.StatusForbidden)
	}
}

// ES: TestTokenRejectsExpiredAndModifiedValues comprueba rechazo de tokens vencidos o adulterados.
// EN: TestTokenRejectsExpiredAndModifiedValues verifies rejection of expired or tampered tokens.
func TestTokenRejectsExpiredAndModifiedValues(t *testing.T) {
	// ES: Emitir un token ya expirado y verificar que verifyToken lo rechaza.
	// EN: Issue an already-expired token and verify that verifyToken rejects it.
	secret := []byte("01234567890123456789012345678901")
	token, err := signToken(secret, claims{Username: "ana", Role: "user", Expires: time.Now().Add(-time.Minute).Unix()})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := verifyToken(secret, token, time.Now()); err == nil {
		t.Fatal("expired token was accepted")
	}

	// ES: Alterar la firma de un token vigente y comprobar que la validacion HMAC falla.
	// EN: Tamper with a valid token signature and verify that HMAC validation fails.
	valid, err := signToken(secret, claims{Username: "ana", Role: "user", Expires: time.Now().Add(time.Minute).Unix()})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := verifyToken(secret, valid+"x", time.Now()); err == nil {
		t.Fatal("modified token was accepted")
	}
}

// ES: TestCORSAndRateLimit comprueba lista blanca de origenes CORS y bloqueo al exceder la cuota por cliente.
// EN: TestCORSAndRateLimit verifies CORS origin allowlisting and blocking when per-client quota is exceeded.
func TestCORSAndRateLimit(t *testing.T) {
	// ES: Verificar respuesta preflight 204 para el origen permitido y 403 para un origen externo bloqueado.
	// EN: Verify 204 preflight response for the allowed origin and 403 for a blocked external origin.
	handler, err := newHandler([]byte(strings.Repeat("x", 32)), "http://localhost:3000")
	if err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodOptions, "/admin", nil)
	request.Header.Set("Origin", "http://localhost:3000")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusNoContent || response.Header().Get("Access-Control-Allow-Origin") != "http://localhost:3000" {
		t.Fatalf("preflight status/allow-origin = %d/%q", response.Code, response.Header().Get("Access-Control-Allow-Origin"))
	}
	request = httptest.NewRequest(http.MethodGet, "/health", nil)
	request.Header.Set("Origin", "https://blocked.example")
	response = httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusForbidden {
		t.Fatalf("blocked origin status = %d, want %d", response.Code, http.StatusForbidden)
	}

	// ES: Comprobar que el limitador permite la primera solicitud y rechaza la segunda en la misma ventana.
	// EN: Verify that the limiter allows the first request and rejects the second within the same window.
	limiter := &limiter{counts: make(map[string]int), resetAt: time.Now().Add(time.Minute), limit: 1}
	if !limiter.allow("client", time.Now()) || limiter.allow("client", time.Now()) {
		t.Fatal("rate limiter did not enforce its limit")
	}
}
