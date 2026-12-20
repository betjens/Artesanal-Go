package main

import (
	"encoding/json"
	"log"
	"net/http"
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

// main inicia el endpoint HTTP para solicitudes manuales.
func main() {
	log.Fatal(http.ListenAndServe(":8082", newHandler()))
}
