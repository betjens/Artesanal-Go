// ES: Demuestra plantillas HTML cacheadas, archivos estaticos embebidos, validacion de formularios, proteccion CSRF y middlewares de seguridad.
// EN: Demonstrates cached HTML templates, embedded static files, form validation, CSRF protection, and security middlewares.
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

// ES: uiFiles embebe las plantillas HTML y los recursos estaticos en el binario compilado.
// EN: uiFiles embeds the HTML templates and static assets into the compiled binary.
//
//go:embed ui/html/*.tmpl.html ui/static/*
var uiFiles embed.FS

// ES: csrfCookieName define el nombre de la cookie HttpOnly usada para el patron Double-Submit CSRF.
// EN: csrfCookieName defines the HttpOnly cookie name used for the Double-Submit CSRF pattern.
const csrfCookieName = "artesanal_csrf"

// ES: snippetForm conserva los valores enviados por el usuario para re-renderizar el formulario ante errores.
// EN: snippetForm preserves user-submitted values to re-render the form when validation errors occur.
type snippetForm struct {
	Title string
}

// ES: pageData agrupa el token CSRF, estado del formulario, errores de validacion y lista de snippets para la vista.
// EN: pageData groups the CSRF token, form state, validation errors, and snippet list for the view.
type pageData struct {
	CSRFToken string
	Form      snippetForm
	Errors    map[string]string
	Snippets  []string
}

// ES: webApp mantiene la plantilla HTML precompilada y el listado concurrente de snippets en memoria.
// EN: webApp holds the precompiled HTML template and the concurrent in-memory list of snippets.
type webApp struct {
	tmpl     *template.Template
	mu       sync.RWMutex
	snippets []string
}

// ES: newWebApp compila y cachea las plantillas HTML una sola vez al iniciar la aplicacion.
// EN: newWebApp compiles and caches the HTML templates once at application startup.
func newWebApp() (*webApp, error) {
	// ES: Cachear el template parseado una sola vez al iniciar (Let's Go Cap. 4).
	// EN: Cache the parsed template once at startup (Let's Go Ch. 4).
	parsed, err := template.ParseFS(uiFiles, "ui/html/base.tmpl.html", "ui/html/snippets.tmpl.html")
	if err != nil {
		return nil, err
	}
	return &webApp{tmpl: parsed}, nil
}

// ES: render ejecuta la plantilla en un buffer intermedio para evitar respuestas HTML truncadas si ocurre un error.
// EN: render executes the template into an intermediate buffer to prevent truncated HTML responses on error.
func (app *webApp) render(w http.ResponseWriter, status int, data pageData) {
	// ES: Renderizar primero en bytes.Buffer para devolver 500 limpio si falla la plantilla.
	// EN: Render into bytes.Buffer first so a clean 500 is returned if template execution fails.
	var buf bytes.Buffer
	if err := app.tmpl.ExecuteTemplate(&buf, "layout", data); err != nil {
		http.Error(w, "template render error", http.StatusInternalServerError)
		return
	}

	// ES: Volcar cabeceras, codigo HTTP y contenido HTML validado al cliente.
	// EN: Flush headers, HTTP status code, and validated HTML content to the client.
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_, _ = buf.WriteTo(w)
}

// ES: ensureCSRFCookie reutiliza el token CSRF existente en la cookie o genera uno nuevo criptograficamente seguro.
// EN: ensureCSRFCookie reuses the existing CSRF token cookie or generates a new cryptographically secure one.
func ensureCSRFCookie(w http.ResponseWriter, r *http.Request) (string, error) {
	// ES: Reutilizar la cookie CSRF actual si ya existe y cumple la longitud minima.
	// EN: Reuse the current CSRF cookie if it already exists and meets the minimum length.
	if cookie, err := r.Cookie(csrfCookieName); err == nil && len(cookie.Value) >= 32 {
		return cookie.Value, nil
	}

	// ES: Generar 32 bytes aleatorios y emitir una cookie HttpOnly con politica SameSite=Lax.
	// EN: Generate 32 random bytes and issue an HttpOnly cookie with SameSite=Lax policy.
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

// ES: validCSRF compara en tiempo constante el token enviado en el formulario contra la cookie CSRF.
// EN: validCSRF compares the form-submitted token against the CSRF cookie in constant time.
func validCSRF(r *http.Request, submitted string) bool {
	cookie, err := r.Cookie(csrfCookieName)
	if err != nil || len(cookie.Value) < 32 || len(submitted) != len(cookie.Value) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(cookie.Value), []byte(submitted)) == 1
}

// ES: secureHeaders adjunta cabeceras HTTP defensivas contra XSS, clickjacking y MIME sniffing.
// EN: secureHeaders attaches defensive HTTP headers against XSS, clickjacking, and MIME sniffing.
func secureHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// ES: Establecer politicas de seguridad de contenido y aislamiento de marcos antes del handler.
		// EN: Set content security and frame isolation policies before invoking the handler.
		w.Header().Set("Content-Security-Policy", "default-src 'self'")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "origin-when-cross-origin")
		next.ServeHTTP(w, r)
	})
}

// ES: recoverPanic captura panics en handlers HTTP y responde 500 cerrando la conexion de forma ordenada.
// EN: recoverPanic catches panics in HTTP handlers and responds with 500 while cleanly closing the connection.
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

// ES: handler construye el enrutador HTTP con archivos estaticos, formulario protegido con CSRF y cadena de middlewares.
// EN: handler builds the HTTP router with static files, CSRF-protected form endpoints, and middleware chain.
func (app *webApp) handler() (http.Handler, error) {
	// ES: Extraer el subarbol de archivos estaticos embebidos para servirlos bajo /static/.
	// EN: Extract the embedded static files subtree to serve them under /static/.
	staticSub, err := fs.Sub(uiFiles, "ui/static")
	if err != nil {
		return nil, err
	}

	mux := http.NewServeMux()
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServerFS(staticSub)))

	// ES: GET /snippets garantiza la cookie CSRF y renderiza la lista actual con escape HTML contextual.
	// EN: GET /snippets ensures the CSRF cookie is set and renders the current list with contextual HTML escaping.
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

	// ES: POST /snippets limita el cuerpo, verifica CSRF, valida campos y aplica Post/Redirect/Get (303).
	// EN: POST /snippets limits body size, verifies CSRF, validates fields, and applies Post/Redirect/Get (303).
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
			// ES: Re-renderiza el formulario conservando el valor enviado y mostrando errores (422).
			// EN: Re-renders the form keeping the submitted value and displaying validation errors (422).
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

	// ES: Endpoint deliberado para verificar la recuperacion de panics en pruebas.
	// EN: Deliberate endpoint used to verify panic recovery in tests.
	mux.HandleFunc("GET /panic-demo", func(http.ResponseWriter, *http.Request) {
		panic("simulated handler crash")
	})

	return recoverPanic(secureHeaders(mux)), nil
}

// ES: main inicializa la aplicacion web y arranca el servidor HTTP con timeouts defensivos.
// EN: main initializes the web application and starts the HTTP server with defensive timeouts.
func main() {
	// ES: Construir la aplicacion y el handler HTTP principal antes de abrir el socket.
	// EN: Build the application and main HTTP handler before opening the socket.
	app, err := newWebApp()
	if err != nil {
		log.Fatal(err)
	}
	h, err := app.handler()
	if err != nil {
		log.Fatal(err)
	}

	// ES: Configurar timeouts explicitos para mitigar clientes lentos.
	// EN: Configure explicit timeouts to mitigate slow-client attacks.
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
