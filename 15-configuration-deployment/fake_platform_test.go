package deployment

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

type fakeDaemon struct {
	root string
}

type fakeKubernetes struct{}

type fakeNginx struct{}

// build comprueba el Dockerfile y compila el binario que iria en la imagen.
func (daemon fakeDaemon) build(ctx context.Context, output string) error {
	dockerfile, err := os.ReadFile(filepath.Join(daemon.root, "15-configuration-deployment", "Dockerfile"))
	if err != nil {
		return err
	}
	for _, required := range []string{"FROM golang:1.27-alpine AS build", "CGO_ENABLED=0 go build", "FROM scratch", "USER 65532:65532"} {
		if !strings.Contains(string(dockerfile), required) {
			return fmt.Errorf("Dockerfile is missing %q", required)
		}
	}
	command := exec.CommandContext(ctx, "go", "build", "-trimpath", "-o", output, "./14-observability/observable-api")
	command.Dir = daemon.root
	if result, err := command.CombinedOutput(); err != nil {
		return fmt.Errorf("compile service: %w: %s", err, result)
	}
	return nil
}

// run inicia el binario como proceso local con la configuracion de despliegue.
func (fakeDaemon) run(binary, address string) *exec.Cmd {
	command := exec.Command(binary)
	command.Env = append(os.Environ(), "OBSERVABILITY_ADDR="+address, "APP_VERSION=fake-platform", "FEATURE_GREETING=true")
	return command
}

// apply valida los recursos minimos y devuelve la direccion local del Service.
func (fakeKubernetes) apply(manifestPath, address string) (string, error) {
	manifest, err := os.ReadFile(manifestPath)
	if err != nil {
		return "", err
	}
	for _, required := range []string{"kind: ConfigMap", "kind: Deployment", "kind: Service", "name: observable-api", "readinessProbe:", "livenessProbe:", "path: /healthz", "FEATURE_GREETING:"} {
		if !strings.Contains(string(manifest), required) {
			return "", fmt.Errorf("Kubernetes manifest is missing %q", required)
		}
	}
	return "http://" + address, nil
}

// probe consulta el readiness endpoint equivalente al configurado en Kubernetes.
func (fakeKubernetes) probe(ctx context.Context, endpoint string) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint+"/healthz", nil)
	if err != nil {
		return err
	}
	response, err := (&http.Client{Timeout: 250 * time.Millisecond}).Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	_, _ = io.Copy(io.Discard, response.Body)
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("readiness status = %d", response.StatusCode)
	}
	return nil
}

// proxy comprueba nginx.conf y simula sus cabeceras con el proxy HTTP de Go.
func (fakeNginx) proxy(configPath, upstream string) (http.Handler, error) {
	configuration, err := os.ReadFile(configPath)
	if err != nil {
		return nil, err
	}
	for _, required := range []string{"proxy_pass http://observable_api;", "proxy_set_header Host $host;", "proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;", "proxy_set_header X-Forwarded-Proto $scheme;", "proxy_set_header X-Trace-ID $request_id;"} {
		if !strings.Contains(string(configuration), required) {
			return nil, fmt.Errorf("Nginx configuration is missing %q", required)
		}
	}
	target, err := url.Parse(upstream)
	if err != nil {
		return nil, err
	}
	proxy := httputil.NewSingleHostReverseProxy(target)
	director := proxy.Director
	proxy.Director = func(request *http.Request) {
		director(request)
		request.Header.Set("X-Trace-ID", "0123456789abcdef")
		request.Header.Set("X-Forwarded-Proto", "http")
	}
	return proxy, nil
}

// TestFakeDaemonAndFakeKubernetes valida compilacion, arranque y readiness local.
func TestFakeDaemonAndFakeKubernetes(t *testing.T) {
	root, err := filepath.Abs("..")
	if err != nil {
		t.Fatal(err)
	}
	binary := filepath.Join(t.TempDir(), "observable-api")
	if runtime.GOOS == "windows" {
		binary += ".exe"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if err := (fakeDaemon{root: root}).build(ctx, binary); err != nil {
		t.Fatal(err)
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := listener.Addr().String()
	_ = listener.Close()

	command := (fakeDaemon{}).run(binary, address)
	command.Dir = root
	if err := command.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = command.Process.Kill()
		_ = command.Wait()
	})

	kubernetes := fakeKubernetes{}
	service, err := kubernetes.apply(filepath.Join(root, "15-configuration-deployment", "kubernetes.yaml"), address)
	if err != nil {
		t.Fatal(err)
	}
	for {
		if err := kubernetes.probe(ctx, service); err == nil {
			break
		}
		select {
		case <-ctx.Done():
			t.Fatalf("fake readiness probe did not pass: %v", ctx.Err())
		case <-time.After(25 * time.Millisecond):
		}
	}
	for path, want := range map[string]string{"/version": `"version":"fake-platform"`, "/feature": `"message":"feature enabled"`} {
		response, err := http.Get(service + path)
		if err != nil {
			t.Fatalf("GET %s: %v", path, err)
		}
		body, readErr := io.ReadAll(response.Body)
		_ = response.Body.Close()
		if readErr != nil || response.StatusCode != http.StatusOK || !strings.Contains(string(body), want) {
			t.Fatalf("GET %s status/body = %d/%s (read error %v)", path, response.StatusCode, body, readErr)
		}
	}

	reverseProxy, err := (fakeNginx{}).proxy(filepath.Join(root, "15-configuration-deployment", "nginx.conf"), service)
	if err != nil {
		t.Fatal(err)
	}
	proxyServer := httptest.NewServer(reverseProxy)
	defer proxyServer.Close()
	response, err := http.Get(proxyServer.URL + "/version")
	if err != nil {
		t.Fatal(err)
	}
	body, readErr := io.ReadAll(response.Body)
	_ = response.Body.Close()
	if readErr != nil || response.StatusCode != http.StatusOK || response.Header.Get("X-Trace-ID") != "0123456789abcdef" || !strings.Contains(string(body), `"version":"fake-platform"`) {
		t.Fatalf("fake Nginx status/trace/body = %d/%q/%s (read error %v)", response.StatusCode, response.Header.Get("X-Trace-ID"), body, readErr)
	}
}
