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
	"net/http/httptest"
	"testing"
	"time"
)

func TestSegmentedLogRotationAndReopenPersistence(t *testing.T) {
	dir := t.TempDir()

	// maxSegmentBytes=48 fuerza rotacion (cada entrada ocupa 8B cabecera + ~16B payload = ~24B; 3ra entrada rota).
	store, err := OpenSegmentedLog(dir, 48)
	if err != nil {
		t.Fatalf("OpenSegmentedLog: %v", err)
	}

	expected := []string{
		"event-00-created",
		"event-01-charged",
		"event-02-packed!",
		"event-03-shipped",
		"event-04-arrived",
	}

	for i, msg := range expected {
		off, err := store.Append([]byte(msg))
		if err != nil {
			t.Fatalf("Append(%d): %v", i, err)
		}
		if off != uint64(i) {
			t.Fatalf("offset = %d, want %d", off, i)
		}
	}

	if store.SegmentCount() < 3 {
		t.Fatalf("expected >= 3 rotated segments, got %d", store.SegmentCount())
	}

	if err := store.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	// Reabrimos desde disco y comprobamos reconstruccion integra de indices .index y .store.
	reopened, err := OpenSegmentedLog(dir, 48)
	if err != nil {
		t.Fatalf("reopen OpenSegmentedLog: %v", err)
	}
	defer reopened.Close()

	if reopened.NextOffset() != uint64(len(expected)) {
		t.Fatalf("NextOffset after reopen = %d, want %d", reopened.NextOffset(), len(expected))
	}

	for i, want := range expected {
		got, err := reopened.Read(uint64(i))
		if err != nil {
			t.Fatalf("Read(%d) after reopen: %v", i, err)
		}
		if string(got) != want {
			t.Fatalf("Read(%d) = %q, want %q", i, string(got), want)
		}
	}

	if _, err := reopened.Read(999); !errors.Is(err, ErrOffsetOutOfRange) {
		t.Fatalf("expected ErrOffsetOutOfRange for missing offset, got %v", err)
	}
}

func TestDistributedLogMTLSAndACLEnforcement(t *testing.T) {
	dir := t.TempDir()
	store, err := OpenSegmentedLog(dir, 64)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	pki, err := GenerateEphemeralPKI()
	if err != nil {
		t.Fatal(err)
	}

	acl := NewACL()
	acl.Grant("writer-client", ActionProduce, ActionConsume)
	acl.Grant("reader-client", ActionConsume)

	rawLn, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	tlsLn := tls.NewListener(rawLn, pki.ServerTLSConfig())

	srv := &http.Server{
		Handler:           NewLogAPIHandler(store, acl),
		ErrorLog:          log.New(io.Discard, "", 0),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	srvDone := make(chan error, 1)
	go func() {
		srvDone <- srv.Serve(tlsLn)
	}()
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = srv.Shutdown(ctx)
		<-srvDone
	}()

	baseURL := "https://" + rawLn.Addr().String()
	writerClient := pki.NewMTLSClient(pki.WriterCert)
	defer writerClient.CloseIdleConnections()
	readerClient := pki.NewMTLSClient(pki.ReaderCert)
	defer readerClient.CloseIdleConnections()

	// 1. writer-client produce 2 registros (201 Created).
	records := []string{"invoice-issued-101", "invoice-paid-101"}
	for wantOffset, rec := range records {
		body := fmt.Sprintf(`{"record":%q}`, rec)
		resp, err := writerClient.Post(baseURL+"/records", "application/json", bytes.NewBufferString(body))
		if err != nil {
			t.Fatalf("writer POST failed: %v", err)
		}
		if resp.StatusCode != http.StatusCreated {
			_ = resp.Body.Close()
			t.Fatalf("writer POST status = %d, want 201", resp.StatusCode)
		}
		var out produceResponse
		if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
			_ = resp.Body.Close()
			t.Fatal(err)
		}
		_ = resp.Body.Close()
		if out.Offset != uint64(wantOffset) {
			t.Fatalf("produced offset = %d, want %d", out.Offset, wantOffset)
		}
	}

	// 2. writer-client tambien puede consumir (200 OK).
	wReadResp, err := writerClient.Get(baseURL + "/records/0")
	if err != nil {
		t.Fatal(err)
	}
	_ = wReadResp.Body.Close()
	if wReadResp.StatusCode != http.StatusOK {
		t.Fatalf("writer GET /records/0 status = %d, want 200", wReadResp.StatusCode)
	}

	// 3. reader-client autenticado por la misma CA intenta producir -> 403 Forbidden por ACL!
	forbidResp, err := readerClient.Post(baseURL+"/records", "application/json",
		bytes.NewBufferString(`{"record":"unauthorized-write"}`))
	if err != nil {
		t.Fatalf("reader POST transport error: %v", err)
	}
	_ = forbidResp.Body.Close()
	if forbidResp.StatusCode != http.StatusForbidden {
		t.Fatalf("reader POST status = %d, want 403 Forbidden", forbidResp.StatusCode)
	}

	// 4. reader-client consume registros existentes -> 200 OK con contenido exacto.
	for i, wantRec := range records {
		cResp, err := readerClient.Get(fmt.Sprintf("%s/records/%d", baseURL, i))
		if err != nil {
			t.Fatalf("reader GET %d failed: %v", i, err)
		}
		if cResp.StatusCode != http.StatusOK {
			_ = cResp.Body.Close()
			t.Fatalf("reader GET %d status = %d, want 200", i, cResp.StatusCode)
		}
		var got consumeResponse
		if err := json.NewDecoder(cResp.Body).Decode(&got); err != nil {
			_ = cResp.Body.Close()
			t.Fatal(err)
		}
		_ = cResp.Body.Close()
		if got.Offset != uint64(i) || got.Record != wantRec {
			t.Fatalf("got %+v, want offset=%d record=%q", got, i, wantRec)
		}
	}

	// 5. Offset inexistente -> 404 Not Found.
	notFoundResp, err := readerClient.Get(baseURL + "/records/99")
	if err != nil {
		t.Fatal(err)
	}
	_ = notFoundResp.Body.Close()
	if notFoundResp.StatusCode != http.StatusNotFound {
		t.Fatalf("missing offset status = %d, want 404", notFoundResp.StatusCode)
	}

	// 6. Cliente sin certificado de cliente es rechazado por el handshake mTLS.
	noCertClient := &http.Client{
		Timeout: 2 * time.Second,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{
				MinVersion: tls.VersionTLS13,
				RootCAs:    pki.CAPool,
				ServerName: "localhost",
			},
		},
	}
	defer noCertClient.CloseIdleConnections()
	if _, err := noCertClient.Get(baseURL + "/records/0"); err == nil {
		t.Fatalf("expected TLS handshake error when client presents no certificate")
	}

	// 7. Validacion de JSON invalido, offset invalido y solicitud sin TLS (401).
	badJSONResp, err := writerClient.Post(baseURL+"/records", "application/json", bytes.NewBufferString(`{"unknown":1}`))
	if err != nil {
		t.Fatal(err)
	}
	_ = badJSONResp.Body.Close()
	if badJSONResp.StatusCode != http.StatusBadRequest {
		t.Fatalf("unknown field POST status = %d, want 400", badJSONResp.StatusCode)
	}

	badOffsetResp, err := readerClient.Get(baseURL + "/records/not-a-number")
	if err != nil {
		t.Fatal(err)
	}
	_ = badOffsetResp.Body.Close()
	if badOffsetResp.StatusCode != http.StatusBadRequest {
		t.Fatalf("invalid offset GET status = %d, want 400", badOffsetResp.StatusCode)
	}

	plainRec := httptest.NewRecorder()
	NewLogAPIHandler(store, acl).ServeHTTP(plainRec, httptest.NewRequest(http.MethodGet, "/records/0", nil))
	if plainRec.Code != http.StatusUnauthorized {
		t.Fatalf("non-TLS request status = %d, want 401", plainRec.Code)
	}

	var demoOut bytes.Buffer
	if err := runLocalMTLSDemo(context.Background(), false, "", &demoOut); err != nil {
		t.Fatalf("runLocalMTLSDemo failed: %v", err)
	}
	if !bytes.Contains(demoOut.Bytes(), []byte("mTLS demo ok: produced_status=201")) {
		t.Fatalf("unexpected demo output: %s", demoOut.String())
	}
}
