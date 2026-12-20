package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// TestRegisterLoginIdentityAndLogout comprueba el ciclo de una sesión.
func TestRegisterLoginIdentityAndLogout(t *testing.T) {
	handler := newHandler(newAuthStore())
	register := httptest.NewRequest(http.MethodPost, "/users", strings.NewReader(`{"username":" Ana ","password":"correct-horse-42"}`))
	registered := httptest.NewRecorder()
	handler.ServeHTTP(registered, register)
	if registered.Code != http.StatusCreated {
		t.Fatalf("register status = %d, want %d", registered.Code, http.StatusCreated)
	}

	login := httptest.NewRequest(http.MethodPost, "/sessions", strings.NewReader(`{"username":"ana","password":"correct-horse-42"}`))
	loggedIn := httptest.NewRecorder()
	handler.ServeHTTP(loggedIn, login)
	if loggedIn.Code != http.StatusCreated {
		t.Fatalf("login status = %d, want %d", loggedIn.Code, http.StatusCreated)
	}
	var tokenResponse struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(loggedIn.Body.Bytes(), &tokenResponse); err != nil {
		t.Fatal(err)
	}
	if tokenResponse.Token == "" {
		t.Fatalf("login response did not contain a token: %q", loggedIn.Body.String())
	}

	identity := httptest.NewRequest(http.MethodGet, "/me", nil)
	identity.Header.Set("Authorization", "Bearer "+tokenResponse.Token)
	identityResponse := httptest.NewRecorder()
	handler.ServeHTTP(identityResponse, identity)
	if identityResponse.Code != http.StatusOK || !strings.Contains(identityResponse.Body.String(), `"username":"ana"`) {
		t.Fatalf("identity status/body = %d/%q", identityResponse.Code, identityResponse.Body.String())
	}

	logout := httptest.NewRequest(http.MethodDelete, "/sessions", nil)
	logout.Header.Set("Authorization", "Bearer "+tokenResponse.Token)
	loggedOut := httptest.NewRecorder()
	handler.ServeHTTP(loggedOut, logout)
	if loggedOut.Code != http.StatusNoContent {
		t.Fatalf("logout status = %d, want %d", loggedOut.Code, http.StatusNoContent)
	}
	identityResponse = httptest.NewRecorder()
	handler.ServeHTTP(identityResponse, identity)
	if identityResponse.Code != http.StatusUnauthorized {
		t.Fatalf("identity after logout status = %d, want %d", identityResponse.Code, http.StatusUnauthorized)
	}
}

// TestDuplicateUserAndInvalidLogin comprueba los errores de autenticación.
func TestDuplicateUserAndInvalidLogin(t *testing.T) {
	store := newAuthStore()
	if err := store.register("ana", "correct-horse-42"); err != nil {
		t.Fatal(err)
	}
	if err := store.register("ANA", "correct-horse-42"); err != errUserExists {
		t.Fatalf("duplicate registration error = %v", err)
	}
	if _, err := store.login("ana", "wrong-password"); err != errInvalidCredentials {
		t.Fatalf("invalid login error = %v", err)
	}
}

// TestExpiredSessionIsRejected comprueba que la sesión vence después de 30 minutos.
func TestExpiredSessionIsRejected(t *testing.T) {
	store := newAuthStore()
	current := time.Now()
	store.now = func() time.Time { return current }
	if err := store.register("ana", "correct-horse-42"); err != nil {
		t.Fatal(err)
	}
	token, err := store.login("ana", "correct-horse-42")
	if err != nil {
		t.Fatal(err)
	}
	current = current.Add(31 * time.Minute)
	if _, err := store.authenticate(token); err != errSessionNotFound {
		t.Fatalf("expired session error = %v", err)
	}
}
