// ES: Servidor HTTP mínimo desacoplado en regla pura y adaptador http.Handler para pruebas con httptest.
// EN: Minimal HTTP server decoupled into a pure domain rule and an http.Handler adapter for httptest verification.
package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"time"
)

// ES: greet construye el saludo de dominio usado por el endpoint HTTP.
// EN: greet builds the domain greeting message returned by the HTTP endpoint.
func greet(name string) string {
	return "Hello, " + name
}

// ES: newHandler registra la ruta /hello aplicando validación de método HTTP y parámetro de consulta.
// EN: newHandler wires the /hello route with HTTP method and query-parameter validation.
func newHandler() http.Handler {
	mux := http.NewServeMux()
	// ES: Valida que la petición sea GET y contenga el parámetro name antes de responder.
	// EN: Validate that the incoming request uses GET and supplies a non-empty name parameter.
	mux.HandleFunc("/hello", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		name := r.URL.Query().Get("name")
		if name == "" {
			http.Error(w, "name is required", http.StatusBadRequest)
			return
		}

		fmt.Fprint(w, greet(name))
	})
	return mux
}

// ES: main arranca el servidor local con tiempos límite explícitos para pruebas manuales seguras.
// EN: main starts the local HTTP server with explicit timeouts for safe manual testing.
func main() {
	// ES: Permite sobrescribir la dirección de escucha mediante la variable de entorno HTTP_TEST_ADDR.
	// EN: Allow overriding the listen address through the HTTP_TEST_ADDR environment variable.
	addr := os.Getenv("HTTP_TEST_ADDR")
	if addr == "" {
		addr = ":8090"
	}

	// ES: Configura tiempos máximos de lectura, escritura e inactividad en http.Server.
	// EN: Configure explicit header, read, write, and idle timeouts on http.Server.
	server := &http.Server{
		Addr:              addr,
		Handler:           newHandler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	log.Fatal(server.ListenAndServe())
}
