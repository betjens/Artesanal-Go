package deployment

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"artesanal-go/internal/platformfake"
)

// TestFakeDaemonAndFakeKubernetes valida compilacion, arranque, probes y proxy inverso local.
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

	daemon := platformfake.FakeDaemon{Root: root}
	err = daemon.Build(
		ctx,
		filepath.Join(root, "15-configuration-deployment", "Dockerfile"),
		"./14-observability/observable-api",
		binary,
		[]string{"FROM golang:1.27-alpine AS build", "CGO_ENABLED=0 go build", "FROM scratch", "USER 65532:65532"},
	)
	if err != nil {
		t.Fatal(err)
	}

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := listener.Addr().String()
	_ = listener.Close()

	command := daemon.Command(binary, "OBSERVABILITY_ADDR="+address, "APP_VERSION=fake-platform", "FEATURE_GREETING=true")
	if err := command.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = command.Process.Kill()
		_ = command.Wait()
	})

	kubernetes := platformfake.FakeKubernetes{}
	service, err := kubernetes.Apply(
		filepath.Join(root, "15-configuration-deployment", "kubernetes.yaml"),
		address,
		[]string{"kind: ConfigMap", "kind: Deployment", "kind: Service", "name: observable-api", "readinessProbe:", "livenessProbe:", "path: /healthz", "FEATURE_GREETING:"},
	)
	if err != nil {
		t.Fatal(err)
	}
	for {
		if err := kubernetes.Probe(ctx, service, "/healthz"); err == nil {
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

	reverseProxy, err := (platformfake.FakeNginx{}).Proxy(
		filepath.Join(root, "15-configuration-deployment", "nginx.conf"),
		service,
		"0123456789abcdef",
		[]string{
			"proxy_pass http://observable_api;",
			"proxy_set_header Host $host;",
			"proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;",
			"proxy_set_header X-Forwarded-Proto $scheme;",
			"proxy_set_header X-Trace-ID $request_id;",
		},
	)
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
