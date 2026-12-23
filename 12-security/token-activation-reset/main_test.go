// ES: Pruebas deterministas de almacenamiento por hash SHA-256, aislamiento por scope, consumo unico y expiracion de tokens.
// EN: Deterministic tests for SHA-256 hash storage, scope isolation, single-use consumption, and token expiration.
package main

import (
	"crypto/sha256"
	"errors"
	"testing"
	"time"
)

// ES: TestActivationAndPasswordResetSingleUseScopeAndHashStorage verifica todas las invariantes de seguridad del token.
// EN: TestActivationAndPasswordResetSingleUseScopeAndHashStorage verifies all security invariants of the token workflow.
func TestActivationAndPasswordResetSingleUseScopeAndHashStorage(t *testing.T) {
	now := time.Date(2026, 8, 1, 10, 0, 0, 0, time.UTC)
	wf := NewTokenWorkflow(func() time.Time { return now })

	actToken, err := wf.RegisterPendingUser("u-42", "ada@example.com", "hash-v1")
	if err != nil || len(actToken) < 26 {
		t.Fatalf("RegisterPendingUser = (%q, %v)", actToken, err)
	}

	// ES: 1. Verificar que el token en texto plano NO existe como clave directa: solo su SHA-256.
	// EN: 1. Verify that the plaintext token does NOT exist as a direct key: only its SHA-256 digest is stored.
	expectedHash := sha256.Sum256([]byte(actToken))
	if _, ok := wf.tokens[expectedHash]; !ok {
		t.Fatal("expected SHA-256 hash of token to be stored, not plaintext")
	}

	// ES: 2. Aislamiento por Scope: un token de activacion NO puede usarse para resetear la contrasena.
	// EN: 2. Scope isolation: an activation token CANNOT be used to reset the password.
	if err := wf.ResetPassword(actToken, "hacked"); !errors.Is(err, ErrInvalidOrExpiredToken) {
		t.Fatalf("cross-scope misuse error = %v, want ErrInvalidOrExpiredToken", err)
	}

	// ES: 3. Activacion exitosa y consumo estricto de un solo uso (reutilizarlo falla).
	// EN: 3. Successful activation and strict single-use consumption (reusing it fails).
	acc, err := wf.ActivateAccount(actToken)
	if err != nil || !acc.Activated {
		t.Fatalf("ActivateAccount = (%+v, %v)", acc, err)
	}
	if _, err := wf.ActivateAccount(actToken); !errors.Is(err, ErrInvalidOrExpiredToken) {
		t.Fatalf("second use of single-use token error = %v, want ErrInvalidOrExpiredToken", err)
	}

	// ES: 4. Expiracion determinista de password-reset (TTL 30m) avanzando el reloj inyectado.
	// EN: 4. Deterministic password-reset expiration (30m TTL) by advancing the injected clock.
	resetTok, err := wf.IssueToken("u-42", ScopePasswordReset, 30*time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	now = now.Add(31 * time.Minute)
	if err := wf.ResetPassword(resetTok, "hash-v2"); !errors.Is(err, ErrInvalidOrExpiredToken) {
		t.Fatalf("expired reset token error = %v, want ErrInvalidOrExpiredToken", err)
	}

	// ES: 5. Nuevo token vigente actualiza la credencial del usuario.
	// EN: 5. Fresh non-expired token updates the user's credential hash.
	freshTok, _ := wf.IssueToken("u-42", ScopePasswordReset, 30*time.Minute)
	if err := wf.ResetPassword(freshTok, "hash-v2"); err != nil {
		t.Fatalf("valid ResetPassword error: %v", err)
	}
	if wf.accounts["u-42"].PasswordHash != "hash-v2" {
		t.Fatalf("PasswordHash = %q, want hash-v2", wf.accounts["u-42"].PasswordHash)
	}
}
