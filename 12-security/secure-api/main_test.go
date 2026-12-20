package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// TestLoginAndAuthorization comprueba login, token y acceso por rol.
func TestLoginAndAuthorization(t *testing.T) {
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

// TestTokenRejectsExpiredAndModifiedValues comprueba caducidad e integridad.
func TestTokenRejectsExpiredAndModifiedValues(t *testing.T) {
	secret := []byte("01234567890123456789012345678901")
	token, err := signToken(secret, claims{Username: "ana", Role: "user", Expires: time.Now().Add(-time.Minute).Unix()})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := verifyToken(secret, token, time.Now()); err == nil {
		t.Fatal("expired token was accepted")
	}
	valid, err := signToken(secret, claims{Username: "ana", Role: "user", Expires: time.Now().Add(time.Minute).Unix()})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := verifyToken(secret, valid+"x", time.Now()); err == nil {
		t.Fatal("modified token was accepted")
	}
}

// TestCORSAndRateLimit comprueba origen permitido y limite por cliente.
func TestCORSAndRateLimit(t *testing.T) {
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

	limiter := &limiter{counts: make(map[string]int), resetAt: time.Now().Add(time.Minute), limit: 1}
	if !limiter.allow("client", time.Now()) || limiter.allow("client", time.Now()) {
		t.Fatal("rate limiter did not enforce its limit")
	}
}
