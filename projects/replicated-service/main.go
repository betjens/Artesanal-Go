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

type putItemRequest struct {
	Value string `json:"value"`
}

// NewClusterHTTPHandler expone GET /cluster/status, PUT /items/{key} y GET /items/{key}.
func NewClusterHTTPHandler(cluster *Cluster) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /cluster/status", func(w http.ResponseWriter, _ *http.Request) {
		writeClusterJSON(w, http.StatusOK, cluster.Status())
	})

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

func writeClusterJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func main() {
	addr := os.Getenv("REPLICATED_ADDR")
	if addr == "" {
		addr = ":8094"
	}

	cluster := NewCluster()
	server := &http.Server{
		Addr:              addr,
		Handler:           NewClusterHTTPHandler(cluster),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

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
