package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"
)

// HelloResponse es la forma JSON que devuelve el endpoint.
type HelloResponse struct {
	Message string `json:"message"`
}

// newHandler registra una ruta GET que valida y responde con JSON.
func newHandler() http.Handler {
	mux := http.NewServeMux()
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

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(HelloResponse{Message: "Hello, " + name})
	})
	return mux
}

// main inicia el endpoint HTTP con timeouts explicitos para solicitudes manuales.
func main() {
	addr := os.Getenv("HTTP_JSON_ADDR")
	if addr == "" {
		addr = ":8089"
	}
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
