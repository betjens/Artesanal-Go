package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"time"
)

// greet contiene la regla que usa el endpoint para formar una respuesta.
func greet(name string) string {
	return "Hello, " + name
}

// newHandler conecta la ruta HTTP con la regla greet.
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

		fmt.Fprint(w, greet(name))
	})
	return mux
}

// main inicia el servidor local con timeouts explicitos para pruebas manuales.
func main() {
	addr := os.Getenv("HTTP_TEST_ADDR")
	if addr == "" {
		addr = ":8090"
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
