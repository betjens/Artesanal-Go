// ES: Paquete main que expone un endpoint HTTP JSON minimalista con validacion de metodo, parametros y timeouts explicitos.
// EN: Package main exposing a minimal HTTP JSON endpoint with method validation, query checks, and explicit server timeouts.
package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"
)

// ES: HelloResponse representa el cuerpo JSON serializado devuelto por el endpoint /hello.
// EN: HelloResponse represents the serialized JSON payload returned by the /hello endpoint.
type HelloResponse struct {
	Message string `json:"message"`
}

// ES: newHandler construye un ServeMux con la ruta GET /hello validando metodo HTTP y parametro name.
// EN: newHandler builds a ServeMux registering GET /hello while validating HTTP method and name query parameter.
func newHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/hello", func(w http.ResponseWriter, r *http.Request) {
		// ES: Rechazamos metodos distintos de GET y solicitudes sin el parametro obligatorio name.
		// EN: Reject non-GET HTTP methods and requests missing the required name query parameter.
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		name := r.URL.Query().Get("name")
		if name == "" {
			http.Error(w, "name is required", http.StatusBadRequest)
			return
		}

		// ES: Declaramos Content-Type JSON y codificamos la respuesta estructurada.
		// EN: Set JSON Content-Type header and encode the structured response body.
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(HelloResponse{Message: "Hello, " + name})
	})
	return mux
}

// ES: main arranca el servidor HTTP configurando timeouts defensivos de lectura, escritura e inactividad.
// EN: main starts the HTTP server configured with defensive read, write, and idle connection timeouts.
func main() {
	// ES: Resolvemos la direccion de escucha desde HTTP_JSON_ADDR o usamos :8089 por defecto.
	// EN: Resolve the listen address from HTTP_JSON_ADDR or fall back to :8089 by default.
	addr := os.Getenv("HTTP_JSON_ADDR")
	if addr == "" {
		addr = ":8089"
	}
	// ES: Inicializamos http.Server con limites de tiempo explicitos para proteger recursos del proceso.
	// EN: Initialize http.Server with explicit timeouts to protect process resources from slow peers.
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
