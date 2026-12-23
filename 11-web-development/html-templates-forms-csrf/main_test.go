// ES: Pruebas de integracion HTTP para plantillas cacheadas, archivos estaticos, validacion CSRF, escape XSS y recuperacion de panics.
// EN: HTTP integration tests for cached templates, static assets, CSRF validation, XSS escaping, and panic recovery.
package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

// ES: TestTemplateCachingStaticFilesCSRFValidationAndXSSProtection verifica el flujo completo estilo Let's Go.
// EN: TestTemplateCachingStaticFilesCSRFValidationAndXSSProtection verifies the full Let's Go web workflow.
func TestTemplateCachingStaticFilesCSRFValidationAndXSSProtection(t *testing.T) {
	app, err := newWebApp()
	if err != nil {
		t.Fatal(err)
	}
	h, err := app.handler()
	if err != nil {
		t.Fatal(err)
	}

	// ES: 1. Archivos estaticos embebidos + cabeceras de seguridad del middleware.
	// EN: 1. Embedded static assets + security headers from middleware.
	cssRec := httptest.NewRecorder()
	h.ServeHTTP(cssRec, httptest.NewRequest(http.MethodGet, "/static/site.css", nil))
	if cssRec.Code != http.StatusOK || cssRec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("static CSS status/header = %d / %q", cssRec.Code, cssRec.Header().Get("X-Content-Type-Options"))
	}

	// ES: 2. GET /snippets emite la cookie CSRF HttpOnly y renderiza el layout base.
	// EN: 2. GET /snippets issues the HttpOnly CSRF cookie and renders the base layout.
	getRec := httptest.NewRecorder()
	h.ServeHTTP(getRec, httptest.NewRequest(http.MethodGet, "/snippets", nil))
	if getRec.Code != http.StatusOK {
		t.Fatalf("GET /snippets status = %d", getRec.Code)
	}
	var csrfCookie *http.Cookie
	for _, c := range getRec.Result().Cookies() {
		if c.Name == csrfCookieName {
			csrfCookie = c
		}
	}
	if csrfCookie == nil || !csrfCookie.HttpOnly {
		t.Fatal("expected HttpOnly CSRF cookie on GET /snippets")
	}

	// ES: 3. POST sin token CSRF -> bloqueado con 403 Forbidden.
	// EN: 3. POST without CSRF token -> blocked with 403 Forbidden.
	forgedReq := httptest.NewRequest(http.MethodPost, "/snippets", strings.NewReader("title=forged"))
	forgedReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	forgedReq.AddCookie(csrfCookie)
	forgedRec := httptest.NewRecorder()
	h.ServeHTTP(forgedRec, forgedReq)
	if forgedRec.Code != http.StatusForbidden {
		t.Fatalf("POST without CSRF token status = %d, want 403", forgedRec.Code)
	}

	// ES: 4. POST con token CSRF valido pero titulo vacio -> 422 con mensaje de validacion.
	// EN: 4. POST with valid CSRF token but blank title -> 422 with validation message.
	emptyForm := url.Values{"csrf_token": {csrfCookie.Value}, "title": {"   "}}
	invalidReq := httptest.NewRequest(http.MethodPost, "/snippets", strings.NewReader(emptyForm.Encode()))
	invalidReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	invalidReq.AddCookie(csrfCookie)
	invalidRec := httptest.NewRecorder()
	h.ServeHTTP(invalidRec, invalidReq)
	if invalidRec.Code != http.StatusUnprocessableEntity || !strings.Contains(invalidRec.Body.String(), "El titulo es obligatorio") {
		t.Fatalf("invalid form status/body = %d / %s", invalidRec.Code, invalidRec.Body.String())
	}

	// ES: 5. POST con intento de XSS `<script>alert(1)</script>` -> 303 Redirect y escape contextual HTML automatico.
	// EN: 5. POST with XSS payload `<script>alert(1)</script>` -> 303 Redirect and automatic contextual HTML escaping.
	xssPayload := "<script>alert(1)</script>"
	validForm := url.Values{"csrf_token": {csrfCookie.Value}, "title": {xssPayload}}
	postReq := httptest.NewRequest(http.MethodPost, "/snippets", strings.NewReader(validForm.Encode()))
	postReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	postReq.AddCookie(csrfCookie)
	postRec := httptest.NewRecorder()
	h.ServeHTTP(postRec, postReq)
	if postRec.Code != http.StatusSeeOther {
		t.Fatalf("valid POST status = %d, want 303 SeeOther", postRec.Code)
	}

	listReq := httptest.NewRequest(http.MethodGet, "/snippets", nil)
	listReq.AddCookie(csrfCookie)
	listRec := httptest.NewRecorder()
	h.ServeHTTP(listRec, listReq)
	body := listRec.Body.String()
	if strings.Contains(body, "<script>alert(1)</script>") || !strings.Contains(body, "&lt;script&gt;alert(1)&lt;/script&gt;") {
		t.Fatalf("html/template did not escape XSS payload: %s", body)
	}

	// ES: 6. Middleware recoverPanic convierte un panic en 500 + Connection: close.
	// EN: 6. Middleware recoverPanic converts a panic into 500 + Connection: close.
	panicRec := httptest.NewRecorder()
	h.ServeHTTP(panicRec, httptest.NewRequest(http.MethodGet, "/panic-demo", nil))
	if panicRec.Code != http.StatusInternalServerError || panicRec.Header().Get("Connection") != "close" {
		t.Fatalf("panic recovery status/header = %d / %q", panicRec.Code, panicRec.Header().Get("Connection"))
	}
}
