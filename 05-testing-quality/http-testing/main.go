package main

import (
	"fmt"
	"log"
	"net/http"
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

// main inicia el servidor local para poder probar el endpoint manualmente.
func main() {
	log.Fatal(http.ListenAndServe(":8080", newHandler()))
}
