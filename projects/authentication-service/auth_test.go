// ES: Pruebas unitarias y de integración HTTP del servicio de autenticación.
// EN: Unit and HTTP integration tests for the authentication service.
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

// ES: TestRegisterLoginIdentityAndLogout comprueba el ciclo completo de registro, login, consulta y cierre de sesión.
// EN: TestRegisterLoginIdentityAndLogout verifies the full register, login, identity lookup, and logout lifecycle.
func TestRegisterLoginIdentityAndLogout(t *testing.T) {
	// ES: Registra una cuenta con espacios y mayúsculas para verificar la normalización canónica.
	// EN: Register an account with spaces and uppercase letters to verify canonical normalization.
	handler := newHandler(newAuthStore())
	register := httptest.NewRequest(http.MethodPost, "/users", strings.NewReader(`{"username":" Ana ","password":"correct-horse-42"}`))
	registered := httptest.NewRecorder()
	handler.ServeHTTP(registered, register)
	if registered.Code != http.StatusCreated {
		t.Fatalf("register status = %d, want %d", registered.Code, http.StatusCreated)
	}

	// ES: Inicia sesión con el usuario canónico y extrae el token Bearer emitido.
	// EN: Log in with the canonical username and extract the issued Bearer token.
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

	// ES: Consulta /me con el token activo y confirma la identidad autenticada.
	// EN: Query /me with the active token and confirm the authenticated identity.
	identity := httptest.NewRequest(http.MethodGet, "/me", nil)
	identity.Header.Set("Authorization", "Bearer "+tokenResponse.Token)
	identityResponse := httptest.NewRecorder()
	handler.ServeHTTP(identityResponse, identity)
	if identityResponse.Code != http.StatusOK || !strings.Contains(identityResponse.Body.String(), `"username":"ana"`) {
		t.Fatalf("identity status/body = %d/%q", identityResponse.Code, identityResponse.Body.String())
	}

	// ES: Revoca la sesión y comprueba que /me rechaza el token posteriormente.
	// EN: Revoke the session and verify that /me subsequently rejects the token.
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

// ES: TestDuplicateUserAndInvalidLogin comprueba colisiones por usuario duplicado y rechazo de contraseña errónea.
// EN: TestDuplicateUserAndInvalidLogin verifies duplicate user collisions and bad password rejection.
func TestDuplicateUserAndInvalidLogin(t *testing.T) {
	// ES: Registra el usuario inicial y valida que variantes en mayúsculas fallen con errUserExists.
	// EN: Register the initial user and validate that uppercase variants fail with errUserExists.
	store := newAuthStore()
	if err := store.register("ana", "correct-horse-42"); err != nil {
		t.Fatal(err)
	}
	if err := store.register("ANA", "correct-horse-42"); err != errUserExists {
		t.Fatalf("duplicate registration error = %v", err)
	}

	// ES: Verifica que una contraseña incorrecta devuelva errInvalidCredentials.
	// EN: Verify that an incorrect password returns errInvalidCredentials.
	if _, err := store.login("ana", "wrong-password"); err != errInvalidCredentials {
		t.Fatalf("invalid login error = %v", err)
	}
}

// ES: TestExpiredSessionIsRejected comprueba que la sesión caduca determinísticamente tras 30 minutos.
// EN: TestExpiredSessionIsRejected verifies that sessions expire deterministically after 30 minutes.
func TestExpiredSessionIsRejected(t *testing.T) {
	// ES: Inyecta un reloj controlable, registra al usuario y abre una sesión válida.
	// EN: Inject a controllable clock, register the user, and open a valid session.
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

	// ES: Adelanta el reloj 31 minutos y comprueba que la sesión ya no sea aceptada.
	// EN: Advance the clock by 31 minutes and verify that the session is no longer accepted.
	current = current.Add(31 * time.Minute)
	if _, err := store.authenticate(token); err != errSessionNotFound {
		t.Fatalf("expired session error = %v", err)
	}
}

// ES: TestActivationOneTimeTokenAndOutbox verifica indexación SHA-256 en outbox y rechazo al reutilizar el token.
// EN: TestActivationOneTimeTokenAndOutbox verifies SHA-256 indexing, outbox recording, and token reuse rejection.
func TestActivationOneTimeTokenAndOutbox(t *testing.T) {
	// ES: Registra un usuario por HTTP y captura el token de activación emitido.
	// EN: Register a user over HTTP and capture the issued activation token.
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

	// ES: Comprueba que el outbox contiene el mensaje y que el almacén guarda solo el hash SHA-256.
	// EN: Confirm that the outbox holds the message and the store indexes only the SHA-256 hash.
	outbox := store.outboxMessages()
	if len(outbox) != 1 || outbox[0].Username != "ana" || outbox[0].Token != regBody.ActivationToken {
		t.Fatalf("unexpected outbox = %+v", outbox)
	}
	expectedHash := sha256.Sum256([]byte(regBody.ActivationToken))
	if _, found := store.activations[expectedHash]; !found {
		t.Fatal("store did not index activation by SHA-256 hash")
	}

	// ES: Inicia sesión antes de activar y verifica que Activated sea false en /me.
	// EN: Log in before activating and verify that Activated is false on /me.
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

	// ES: Canjea el token de activación, confirma Activated=true y verifica fallo en segundo uso.
	// EN: Redeem the activation token, confirm Activated=true, and verify failure on second use.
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

// ES: TestExpiredActivationTokenIsRejected comprueba la expiración determinista de 24 horas del token de activación.
// EN: TestExpiredActivationTokenIsRejected verifies deterministic 24-hour expiration of the activation token.
func TestExpiredActivationTokenIsRejected(t *testing.T) {
	// ES: Fija un reloj determinista y emite el token de activación inicial.
	// EN: Pin a deterministic clock and issue the initial activation token.
	store := newAuthStore()
	current := time.Date(2026, time.January, 10, 12, 0, 0, 0, time.UTC)
	store.now = func() time.Time { return current }

	token, err := store.registerWithToken("carlos", "correct-horse-42")
	if err != nil {
		t.Fatal(err)
	}

	// ES: Avanza más allá de 24 horas y verifica rechazo tanto en dominio como por HTTP.
	// EN: Advance past 24 hours and verify rejection in both the domain layer and HTTP handler.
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
