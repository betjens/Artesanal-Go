package platformfake

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestFakeKubernetesApplyAndProbe verifica validacion de manifiesto y readiness probe HTTP.
func TestFakeKubernetesApplyAndProbe(t *testing.T) {
	dir := t.TempDir()
	manifest := filepath.Join(dir, "k8s.yaml")
	if err := os.WriteFile(manifest, []byte("kind: Deployment\nreadinessProbe:\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	k8s := FakeKubernetes{}
	if _, err := k8s.Apply(manifest, "127.0.0.1:8080", []string{"kind: Service"}); err == nil {
		t.Fatal("Apply accepted manifest missing required Service")
	}

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/healthz" {
			w.WriteHeader(http.StatusOK)
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer upstream.Close()

	addr := strings.TrimPrefix(upstream.URL, "http://")
	serviceURL, err := k8s.Apply(manifest, addr, []string{"kind: Deployment", "readinessProbe:"})
	if err != nil {
		t.Fatalf("Apply returned error: %v", err)
	}
	if err := k8s.Probe(context.Background(), serviceURL, "/healthz"); err != nil {
		t.Fatalf("Probe /healthz failed: %v", err)
	}
	if err := k8s.Probe(context.Background(), serviceURL, "/missing"); err == nil {
		t.Fatal("Probe /missing succeeded, want error")
	}
}

// TestFakeNginxProxyForwardsHeaders verifica reenvio HTTP e inyeccion de X-Trace-ID.
func TestFakeNginxProxyForwardsHeaders(t *testing.T) {
	dir := t.TempDir()
	conf := filepath.Join(dir, "nginx.conf")
	if err := os.WriteFile(conf, []byte("proxy_pass http://app;\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	var gotTrace, gotProto string
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotTrace = r.Header.Get("X-Trace-ID")
		gotProto = r.Header.Get("X-Forwarded-Proto")
		w.WriteHeader(http.StatusOK)
	}))
	defer upstream.Close()

	handler, err := (FakeNginx{}).Proxy(conf, upstream.URL, "0123456789abcdef", []string{"proxy_pass http://app;"})
	if err != nil {
		t.Fatalf("Proxy returned error: %v", err)
	}
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || gotTrace != "0123456789abcdef" || gotProto != "http" {
		t.Fatalf("status/trace/proto = %d/%q/%q", rec.Code, gotTrace, gotProto)
	}
}
