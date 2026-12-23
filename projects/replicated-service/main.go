// ES: Paquete main expone la API HTTP del servicio replicado e inicia su servidor con cierre ordenado.
// EN: Package main exposes the HTTP API of the replicated service and starts its server with graceful shutdown.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
)

// ES: putItemRequest representa la carga JSON enviada a PUT /items/{key}.
// EN: putItemRequest represents the JSON payload sent to PUT /items/{key}.
type putItemRequest struct {
	Value string `json:"value"`
}

// ES: NewClusterHTTPHandler expone GET /cluster/status, PUT /items/{key} y GET /items/{key}.
// EN: NewClusterHTTPHandler exposes GET /cluster/status, PUT /items/{key}, and GET /items/{key}.
func NewClusterHTTPHandler(cluster *Cluster) http.Handler {
	mux := http.NewServeMux()

	// ES: Endpoint de diagnóstico con el estado de consenso y datos confirmados de cada nodo.
	// EN: Diagnostic endpoint returning consensus state and committed data for every node.
	mux.HandleFunc("GET /cluster/status", func(w http.ResponseWriter, _ *http.Request) {
		writeClusterJSON(w, http.StatusOK, cluster.Status())
	})

	// ES: Endpoint de escritura replicada por mayoría con validación de clave y cuerpo JSON.
	// EN: Majority-replicated write endpoint with key and JSON body validation.
	mux.HandleFunc("PUT /items/{key}", func(w http.ResponseWriter, r *http.Request) {
		key := strings.TrimSpace(r.PathValue("key"))
		if key == "" {
			writeClusterJSON(w, http.StatusBadRequest, map[string]string{"error": "item key is required"})
			return
		}
		var body putItemRequest
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16*1024))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&body); err != nil {
			writeClusterJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON payload"})
			return
		}

		res, err := cluster.Write(key, body.Value)
		if err != nil {
			if errors.Is(err, ErrQuorumNotReached) {
				writeClusterJSON(w, http.StatusServiceUnavailable, map[string]string{"error": err.Error()})
				return
			}
			writeClusterJSON(w, http.StatusInternalServerError, map[string]string{"error": "replication failure"})
			return
		}
		writeClusterJSON(w, http.StatusOK, res)
	})

	// ES: Endpoint de lectura distribuida entre réplicas saludables con código 404 si la clave no existe.
	// EN: Distributed read endpoint across healthy replicas returning 404 when the key is missing.
	mux.HandleFunc("GET /items/{key}", func(w http.ResponseWriter, r *http.Request) {
		key := strings.TrimSpace(r.PathValue("key"))
		res, found, err := cluster.Read(key)
		if err != nil {
			if errors.Is(err, ErrNoHealthyNode) {
				writeClusterJSON(w, http.StatusServiceUnavailable, map[string]string{"error": err.Error()})
				return
			}
			writeClusterJSON(w, http.StatusInternalServerError, map[string]string{"error": "read failure"})
			return
		}
		if !found {
			writeClusterJSON(w, http.StatusNotFound, map[string]string{"error": "key not found"})
			return
		}
		writeClusterJSON(w, http.StatusOK, res)
	})

	return mux
}

// ES: writeClusterJSON escribe una respuesta JSON con el código de estado HTTP indicado.
// EN: writeClusterJSON writes a JSON response with the specified HTTP status code.
func writeClusterJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

// ES: main inicializa el clúster replicado de tres nodos y sirve su API HTTP hasta recibir señal de apagado.
// EN: main initializes the three-node replicated cluster and serves its HTTP API until receiving a shutdown signal.
func main() {
	// ES: Resuelve la dirección de escucha desde REPLICATED_ADDR o usa :8094 por defecto.
	// EN: Resolve the listen address from REPLICATED_ADDR or default to :8094.
	addr := os.Getenv("REPLICATED_ADDR")
	if addr == "" {
		addr = ":8094"
	}

	// ES: Construye el clúster y el servidor HTTP con tiempos de espera acotados.
	// EN: Build the cluster and HTTP server with bounded timeouts.
	cluster := NewCluster()
	server := &http.Server{
		Addr:              addr,
		Handler:           NewClusterHTTPHandler(cluster),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	// ES: Inicia la escucha asíncrona y coordina el apagado ordenado ante SIGINT o SIGTERM.
	// EN: Start asynchronous listening and coordinate graceful shutdown on SIGINT or SIGTERM.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	serverErrs := make(chan error, 1)
	go func() {
		log.Printf("replicated-service listening on %s", addr)
		serverErrs <- server.ListenAndServe()
	}()

	select {
	case err := <-serverErrs:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			log.Fatal(err)
		}
		if err := <-serverErrs; err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	}
}
