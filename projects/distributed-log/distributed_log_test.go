// ES: Pruebas de rotación y recuperación de segmentos en disco, autenticación mTLS y control ACL.
// EN: Tests for on-disk segment rotation and recovery, mTLS authentication, and ACL enforcement.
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

// ES: TestSegmentedLogRotationAndReopenPersistence verifica rotación de segmentos y reapertura íntegra desde disco.
// EN: TestSegmentedLogRotationAndReopenPersistence verifies segment rotation and intact reopen from disk.
func TestSegmentedLogRotationAndReopenPersistence(t *testing.T) {
	dir := t.TempDir()

	// ES: Usa maxSegmentBytes=48 para forzar rotación frecuente (8B cabecera + ~16B carga útil por entrada).
	// EN: Set maxSegmentBytes=48 to force frequent rotation (8B header + ~16B payload per record).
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

	// ES: Anexa los eventos secuenciales validando offsets crecientes y creación de al menos 3 segmentos.
	// EN: Append sequential events while asserting monotonic offsets and creation of at least 3 segments.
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

	// ES: Reabre desde disco y comprueba la reconstrucción exacta de índices .index y archivos .store.
	// EN: Reopen from disk and verify exact reconstruction of .index and .store segment files.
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

	// ES: Verifica que consultar un offset inexistente devuelva ErrOffsetOutOfRange.
	// EN: Verify that reading a non-existent offset returns ErrOffsetOutOfRange.
	if _, err := reopened.Read(999); !errors.Is(err, ErrOffsetOutOfRange) {
		t.Fatalf("expected ErrOffsetOutOfRange for missing offset, got %v", err)
	}
}

// ES: TestDistributedLogMTLSAndACLEnforcement comprueba mTLS obligatorio, permisos por rol y casos de error HTTP.
// EN: TestDistributedLogMTLSAndACLEnforcement verifies mandatory mTLS, role-based ACLs, and HTTP error cases.
func TestDistributedLogMTLSAndACLEnforcement(t *testing.T) {
	// ES: Levanta log segmentado temporal, PKI efímera, reglas ACL y servidor HTTPS con mTLS estricto.
	// EN: Set up a temporary segmented log, ephemeral PKI, ACL rules, and an HTTPS server with strict mTLS.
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

	// ES: Paso 1: writer-client produce dos registros recibiendo 201 Created y offsets correlativos.
	// EN: Step 1: writer-client produces two records, receiving 201 Created and sequential offsets.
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

	// ES: Paso 2: writer-client también tiene permiso de lectura sobre los registros publicados.
	// EN: Step 2: writer-client is also authorized to consume published records.
	wReadResp, err := writerClient.Get(baseURL + "/records/0")
	if err != nil {
		t.Fatal(err)
	}
	_ = wReadResp.Body.Close()
	if wReadResp.StatusCode != http.StatusOK {
		t.Fatalf("writer GET /records/0 status = %d, want 200", wReadResp.StatusCode)
	}

	// ES: Paso 3: reader-client autenticado por la misma CA recibe 403 Forbidden al intentar escribir.
	// EN: Step 3: reader-client authenticated by the same CA receives 403 Forbidden when attempting writes.
	forbidResp, err := readerClient.Post(baseURL+"/records", "application/json",
		bytes.NewBufferString(`{"record":"unauthorized-write"}`))
	if err != nil {
		t.Fatalf("reader POST transport error: %v", err)
	}
	_ = forbidResp.Body.Close()
	if forbidResp.StatusCode != http.StatusForbidden {
		t.Fatalf("reader POST status = %d, want 403 Forbidden", forbidResp.StatusCode)
	}

	// ES: Paso 4: reader-client consume los registros existentes con código 200 OK y carga exacta.
	// EN: Step 4: reader-client consumes existing records with 200 OK and exact payload fidelity.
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

	// ES: Paso 5: un offset fuera de rango devuelve 404 Not Found.
	// EN: Step 5: an out-of-range offset returns 404 Not Found.
	notFoundResp, err := readerClient.Get(baseURL + "/records/99")
	if err != nil {
		t.Fatal(err)
	}
	_ = notFoundResp.Body.Close()
	if notFoundResp.StatusCode != http.StatusNotFound {
		t.Fatalf("missing offset status = %d, want 404", notFoundResp.StatusCode)
	}

	// ES: Paso 6: un cliente TLS sin certificado cliente es rechazado durante el handshake mTLS.
	// EN: Step 6: a TLS client presenting no client certificate is rejected during the mTLS handshake.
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

	// ES: Paso 7: valida errores 400 por JSON/offset inválido, 401 sin TLS y flujo completo de demo local.
	// EN: Step 7: validate 400 errors on bad JSON/offset, 401 without TLS, and the full local demo flow.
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
