package main

import (
	"bytes"
	"crypto/rand"
	"crypto/subtle"
	"embed"
	"encoding/base64"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

//go:embed ui/html/*.tmpl.html ui/static/*
var uiFiles embed.FS

const csrfCookieName = "artesanal_csrf"

type snippetForm struct {
	Title string
}

type pageData struct {
	CSRFToken string
	Form      snippetForm
	Errors    map[string]string
	Snippets  []string
}

type webApp struct {
	tmpl     *template.Template
	mu       sync.RWMutex
	snippets []string
}

func newWebApp() (*webApp, error) {
	// Cachear el template parseado una sola vez al iniciar (Let's Go Cap. 4).
	parsed, err := template.ParseFS(uiFiles, "ui/html/base.tmpl.html", "ui/html/snippets.tmpl.html")
	if err != nil {
		return nil, err
	}
	return &webApp{tmpl: parsed}, nil
}

// render escribe primero en un bytes.Buffer temporal: si la plantilla falla a mitad,
// el usuario recibe un 500 limpio en lugar de HTML truncado con status 200 OK (Let's Go Cap. 4).
func (app *webApp) render(w http.ResponseWriter, status int, data pageData) {
	var buf bytes.Buffer
	if err := app.tmpl.ExecuteTemplate(&buf, "layout", data); err != nil {
		http.Error(w, "template render error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_, _ = buf.WriteTo(w)
}

func ensureCSRFCookie(w http.ResponseWriter, r *http.Request) (string, error) {
	if cookie, err := r.Cookie(csrfCookieName); err == nil && len(cookie.Value) >= 32 {
		return cookie.Value, nil
	}
	var raw [32]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", err
	}
	token := base64.RawURLEncoding.EncodeToString(raw[:])
	http.SetCookie(w, &http.Cookie{
		Name:     csrfCookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
	return token, nil
}

func validCSRF(r *http.Request, submitted string) bool {
	cookie, err := r.Cookie(csrfCookieName)
	if err != nil || len(cookie.Value) < 32 || len(submitted) != len(cookie.Value) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(cookie.Value), []byte(submitted)) == 1
}

// secureHeaders y recoverPanic forman una cadena composable de middlewares HTTP (Let's Go Cap. 5).
func secureHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", "default-src 'self'")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "origin-when-cross-origin")
		next.ServeHTTP(w, r)
	})
}

func recoverPanic(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				w.Header().Set("Connection", "close")
				http.Error(w, fmt.Sprintf("internal server error"), http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func (app *webApp) handler() (http.Handler, error) {
	staticSub, err := fs.Sub(uiFiles, "ui/static")
	if err != nil {
		return nil, err
	}

	mux := http.NewServeMux()
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServerFS(staticSub)))

	mux.HandleFunc("GET /snippets", func(w http.ResponseWriter, r *http.Request) {
		token, err := ensureCSRFCookie(w, r)
		if err != nil {
			http.Error(w, "csrf generation error", http.StatusInternalServerError)
			return
		}
		app.mu.RLock()
		items := append([]string(nil), app.snippets...)
		app.mu.RUnlock()
		app.render(w, http.StatusOK, pageData{CSRFToken: token, Snippets: items})
	})

	mux.HandleFunc("POST /snippets", func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 16*1024)
		if err := r.ParseForm(); err != nil {
			http.Error(w, "invalid form body", http.StatusBadRequest)
			return
		}
		if !validCSRF(r, r.PostForm.Get("csrf_token")) {
			http.Error(w, "invalid CSRF token", http.StatusForbidden)
			return
		}

		title := strings.TrimSpace(r.PostForm.Get("title"))
		errs := make(map[string]string)
		if title == "" {
			errs["title"] = "El titulo es obligatorio"
		} else if utf8.RuneCountInString(title) > 100 {
			errs["title"] = "El titulo no puede superar 100 caracteres"
		}

		cookie, _ := r.Cookie(csrfCookieName)
		if len(errs) > 0 {
			app.mu.RLock()
			items := append([]string(nil), app.snippets...)
			app.mu.RUnlock()
			// Re-renderiza el formulario conservando el valor enviado y mostrando errores (422).
			app.render(w, http.StatusUnprocessableEntity, pageData{
				CSRFToken: cookie.Value,
				Form:      snippetForm{Title: r.PostForm.Get("title")},
				Errors:    errs,
				Snippets:  items,
			})
			return
		}

		app.mu.Lock()
		app.snippets = append(app.snippets, title)
		app.mu.Unlock()
		http.Redirect(w, r, "/snippets", http.StatusSeeOther)
	})

	mux.HandleFunc("GET /panic-demo", func(http.ResponseWriter, *http.Request) {
		panic("simulated handler crash")
	})

	return recoverPanic(secureHeaders(mux)), nil
}

func main() {
	app, err := newWebApp()
	if err != nil {
		log.Fatal(err)
	}
	h, err := app.handler()
	if err != nil {
		log.Fatal(err)
	}
	server := &http.Server{
		Addr:              ":8091",
		Handler:           h,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	log.Fatal(server.ListenAndServe())
}
