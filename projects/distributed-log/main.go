// ES: Punto de entrada y demostración autónoma mTLS del commit log segmentado distribuido.
// EN: Entrypoint and self-contained mTLS demonstration for the distributed segmented commit log.
package main

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
)

// ES: runLocalMTLSDemo levanta el log segmentado con PKI efímera y sirve continuo o ejecuta una ronda mTLS.
// EN: runLocalMTLSDemo boots the segmented log with ephemeral PKI and either serves or runs an mTLS round-trip.
func runLocalMTLSDemo(ctx context.Context, serveForever bool, addr string, out io.Writer) error {
	// ES: Crea almacenamiento temporal, genera certificados ECDSA efímeros y configura permisos ACL.
	// EN: Create temporary storage, generate ephemeral ECDSA certificates, and configure ACL grants.
	tempDir, err := os.MkdirTemp("", "artesanal-distributed-log-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tempDir)

	store, err := OpenSegmentedLog(tempDir, 256)
	if err != nil {
		return err
	}
	defer store.Close()

	pki, err := GenerateEphemeralPKI()
	if err != nil {
		return err
	}

	acl := NewACL()
	acl.Grant("writer-client", ActionProduce, ActionConsume)
	acl.Grant("reader-client", ActionConsume)

	// ES: Abre el listener TCP envuelto en TLS 1.3 con verificación obligatoria de certificado cliente.
	// EN: Open the TCP listener wrapped in TLS 1.3 with mandatory client certificate verification.
	listenAddr := "127.0.0.1:0"
	if serveForever {
		listenAddr = addr
		if listenAddr == "" {
			listenAddr = ":8093"
		}
	}

	rawListener, err := net.Listen("tcp", listenAddr)
	if err != nil {
		return err
	}
	tlsListener := tls.NewListener(rawListener, pki.ServerTLSConfig())

	server := &http.Server{
		Handler:           NewLogAPIHandler(store, acl),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	serverErrs := make(chan error, 1)
	go func() {
		serverErrs <- server.Serve(tlsListener)
	}()

	// ES: En modo servidor espera señal de apagado; en modo demo produce con writer y consume con reader.
	// EN: In server mode await shutdown signal; in demo mode produce as writer and consume as reader.
	if serveForever {
		_, _ = fmt.Fprintf(out, "distributed-log mTLS server listening on https://%s\n", rawListener.Addr().String())
		select {
		case serveErr := <-serverErrs:
			if serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
				return serveErr
			}
			return nil
		case <-ctx.Done():
		}
	} else {
		baseURL := "https://" + rawListener.Addr().String()
		writerClient := pki.NewMTLSClient(pki.WriterCert)
		defer writerClient.CloseIdleConnections()
		readerClient := pki.NewMTLSClient(pki.ReaderCert)
		defer readerClient.CloseIdleConnections()

		postReq, err := http.NewRequestWithContext(ctx, http.MethodPost, baseURL+"/records",
			bytes.NewBufferString(`{"record":"payment-authorized-tx-1001"}`))
		if err != nil {
			_ = server.Close()
			return err
		}
		postReq.Header.Set("Content-Type", "application/json")
		postResp, err := writerClient.Do(postReq)
		if err != nil {
			_ = server.Close()
			return err
		}
		var produced produceResponse
		_ = json.NewDecoder(postResp.Body).Decode(&produced)
		_ = postResp.Body.Close()

		getReq, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("%s/records/%d", baseURL, produced.Offset), nil)
		if err != nil {
			_ = server.Close()
			return err
		}
		getResp, err := readerClient.Do(getReq)
		if err != nil {
			_ = server.Close()
			return err
		}
		var consumed consumeResponse
		_ = json.NewDecoder(getResp.Body).Decode(&consumed)
		_ = getResp.Body.Close()

		_, _ = fmt.Fprintf(out, "mTLS demo ok: produced_status=%d offset=%d consumed_status=%d record=%q segments=%d\n",
			postResp.StatusCode, produced.Offset, getResp.StatusCode, consumed.Record, store.SegmentCount())
	}

	// ES: Ejecuta apagado limpio del servidor HTTPS antes de liberar el directorio temporal.
	// EN: Perform a clean HTTPS server shutdown prior to removing the temporary directory.
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		return err
	}
	if serveErr := <-serverErrs; serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
		return serveErr
	}
	return nil
}

// ES: main captura señales del sistema y lanza el servidor mTLS o la verificación autónoma local.
// EN: main traps OS signals and launches either the mTLS server or the local self-test demo.
func main() {
	// ES: Construye contexto cancelable por señal y evalúa DISTLOG_SERVE / DISTLOG_ADDR.
	// EN: Build signal-cancelable context and evaluate DISTLOG_SERVE / DISTLOG_ADDR settings.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	serveForever := strings.EqualFold(os.Getenv("DISTLOG_SERVE"), "true")
	if err := runLocalMTLSDemo(ctx, serveForever, os.Getenv("DISTLOG_ADDR"), os.Stdout); err != nil {
		log.Fatal(err)
	}
}
