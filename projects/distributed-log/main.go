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

func runLocalMTLSDemo(ctx context.Context, serveForever bool, addr string, out io.Writer) error {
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

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	serveForever := strings.EqualFold(os.Getenv("DISTLOG_SERVE"), "true")
	if err := runLocalMTLSDemo(ctx, serveForever, os.Getenv("DISTLOG_ADDR"), os.Stdout); err != nil {
		log.Fatal(err)
	}
}
