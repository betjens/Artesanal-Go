package main

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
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

// TestActivationOneTimeTokenAndOutbox verifica activación con hash SHA-256 y rechazo de reutilización.
func TestActivationOneTimeTokenAndOutbox(t *testing.T) {
	store := newAuthStore()
	handler := newHandler(store)

	regReq := httptest.NewRequest(http.MethodPost, "/users", strings.NewReader(`{"username":"ana","password":"correct-horse-42"}`))
	regRes := httptest.NewRecorder()
	handler.ServeHTTP(regRes, regReq)
	if regRes.Code != http.StatusCreated {
		t.Fatalf("register status = %d, want %d", regRes.Code, http.StatusCreated)
	}
	var regBody struct {
		ActivationToken string `json:"activation_token"`
	}
	if err := json.Unmarshal(regRes.Body.Bytes(), &regBody); err != nil {
		t.Fatal(err)
	}
	if regBody.ActivationToken == "" {
		t.Fatal("missing activation_token in register response")
	}

	outbox := store.outboxMessages()
	if len(outbox) != 1 || outbox[0].Username != "ana" || outbox[0].Token != regBody.ActivationToken {
		t.Fatalf("unexpected outbox = %+v", outbox)
	}
	expectedHash := sha256.Sum256([]byte(regBody.ActivationToken))
	if _, found := store.activations[expectedHash]; !found {
		t.Fatal("store did not index activation by SHA-256 hash")
	}

	loginReq := httptest.NewRequest(http.MethodPost, "/sessions", strings.NewReader(`{"username":"ana","password":"correct-horse-42"}`))
	loginRes := httptest.NewRecorder()
	handler.ServeHTTP(loginRes, loginReq)
	var sessionBody struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(loginRes.Body.Bytes(), &sessionBody); err != nil {
		t.Fatal(err)
	}

	meBefore := httptest.NewRecorder()
	meReq := httptest.NewRequest(http.MethodGet, "/me", nil)
	meReq.Header.Set("Authorization", "Bearer "+sessionBody.Token)
	handler.ServeHTTP(meBefore, meReq)
	var identity identityPayload
	if err := json.Unmarshal(meBefore.Body.Bytes(), &identity); err != nil {
		t.Fatal(err)
	}
	if identity.Username != "ana" || identity.Activated {
		t.Fatalf("identity before activation = %+v", identity)
	}

	actBody := `{"token":"` + regBody.ActivationToken + `"}`
	actRes := httptest.NewRecorder()
	handler.ServeHTTP(actRes, httptest.NewRequest(http.MethodPost, "/activations", strings.NewReader(actBody)))
	if actRes.Code != http.StatusOK {
		t.Fatalf("activation status = %d, body = %s", actRes.Code, actRes.Body.String())
	}

	meAfter := httptest.NewRecorder()
	handler.ServeHTTP(meAfter, meReq)
	if err := json.Unmarshal(meAfter.Body.Bytes(), &identity); err != nil {
		t.Fatal(err)
	}
	if identity.Username != "ana" || !identity.Activated {
		t.Fatalf("identity after activation = %+v", identity)
	}

	reuseRes := httptest.NewRecorder()
	handler.ServeHTTP(reuseRes, httptest.NewRequest(http.MethodPost, "/activations", strings.NewReader(actBody)))
	if reuseRes.Code != http.StatusUnauthorized && reuseRes.Code != http.StatusBadRequest {
		t.Fatalf("reused token status = %d, want 400 or 401", reuseRes.Code)
	}
}

// TestExpiredActivationTokenIsRejected comprueba expiración determinista de 24h con store.now.
func TestExpiredActivationTokenIsRejected(t *testing.T) {
	store := newAuthStore()
	current := time.Date(2026, time.January, 10, 12, 0, 0, 0, time.UTC)
	store.now = func() time.Time { return current }

	token, err := store.registerWithToken("carlos", "correct-horse-42")
	if err != nil {
		t.Fatal(err)
	}
	current = current.Add(24*time.Hour + time.Second)
	if _, err := store.activate(token); !errors.Is(err, errInvalidActivationToken) {
		t.Fatalf("expired activation error = %v, want %v", err, errInvalidActivationToken)
	}

	handler := newHandler(store)
	res := httptest.NewRecorder()
	handler.ServeHTTP(res, httptest.NewRequest(http.MethodPost, "/activations", strings.NewReader(`{"token":"`+token+`"}`)))
	if res.Code != http.StatusUnauthorized {
		t.Fatalf("expired activation HTTP status = %d, want %d", res.Code, http.StatusUnauthorized)
	}
}
