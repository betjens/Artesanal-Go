// ES: Pruebas unitarias de los dobles locales de Kubernetes y Nginx en platformfake.
// EN: Unit tests for the local Kubernetes and Nginx test doubles in platformfake.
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

// ES: TestFakeKubernetesApplyAndProbe verifica validacion de manifiesto y readiness probe HTTP.
// EN: TestFakeKubernetesApplyAndProbe verifies manifest validation and HTTP readiness probing.
func TestFakeKubernetesApplyAndProbe(t *testing.T) {
	// ES: Creamos un manifiesto parcial y comprobamos que Apply falle si falta un recurso exigido.
	// EN: Create a partial manifest and verify that Apply fails when a required resource is missing.
	dir := t.TempDir()
	manifest := filepath.Join(dir, "k8s.yaml")
	if err := os.WriteFile(manifest, []byte("kind: Deployment\nreadinessProbe:\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	k8s := FakeKubernetes{}
	if _, err := k8s.Apply(manifest, "127.0.0.1:8080", []string{"kind: Service"}); err == nil {
		t.Fatal("Apply accepted manifest missing required Service")
	}

	// ES: Levantamos un servidor HTTP local que expone /healthz para probar los probes.
	// EN: Start a local HTTP server exposing /healthz to test readiness probes.
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/healthz" {
			w.WriteHeader(http.StatusOK)
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer upstream.Close()

	// ES: Aplicamos el manifiesto valido y verificamos tanto una ruta sana como una inexistente.
	// EN: Apply the valid manifest and verify both a healthy route and a missing route.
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

// ES: TestFakeNginxProxyForwardsHeaders verifica reenvio HTTP e inyeccion de X-Trace-ID.
// EN: TestFakeNginxProxyForwardsHeaders verifies HTTP forwarding and X-Trace-ID header injection.
func TestFakeNginxProxyForwardsHeaders(t *testing.T) {
	// ES: Escribimos una configuracion minima de Nginx con proxy_pass.
	// EN: Write a minimal Nginx configuration containing proxy_pass.
	dir := t.TempDir()
	conf := filepath.Join(dir, "nginx.conf")
	if err := os.WriteFile(conf, []byte("proxy_pass http://app;\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	// ES: Iniciamos el servidor upstream que captura las cabeceras reenviadas por el proxy.
	// EN: Start the upstream server that captures headers forwarded by the proxy.
	var gotTrace, gotProto string
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotTrace = r.Header.Get("X-Trace-ID")
		gotProto = r.Header.Get("X-Forwarded-Proto")
		w.WriteHeader(http.StatusOK)
	}))
	defer upstream.Close()

	// ES: Ejecutamos una peticion a traves del proxy y comprobamos estado y cabeceras.
	// EN: Execute a request through the proxy and verify response status and headers.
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
