package main

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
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

// build comprueba el Dockerfile y compila el binario que iria en la imagen.
func (daemon fakeDaemon) build(ctx context.Context, output string) error {
	dockerfile, err := os.ReadFile(filepath.Join(daemon.root, "projects", "cloud-native-kv", "Dockerfile"))
	if err != nil {
		return err
	}
	for _, required := range []string{"FROM golang:1.27-alpine AS build", "CGO_ENABLED=0 go build", "FROM scratch", "USER 65532:65532"} {
		if !strings.Contains(string(dockerfile), required) {
			return fmt.Errorf("Dockerfile is missing %q", required)
		}
	}
	command := exec.CommandContext(ctx, "go", "build", "-trimpath", "-o", output, "./projects/cloud-native-kv")
	command.Dir = daemon.root
	if result, err := command.CombinedOutput(); err != nil {
		return fmt.Errorf("compile service: %w: %s", err, result)
	}
	return nil
}

// run inicia el binario local con las variables usadas en el manifiesto.
func (fakeDaemon) run(binary, address, apiKey string) *exec.Cmd {
	command := exec.Command(binary)
	command.Env = append(os.Environ(), "KV_ADDR="+address, "KV_API_KEY="+apiKey)
	return command
}

// apply comprueba los recursos minimos y devuelve la direccion local del Service.
func (fakeKubernetes) apply(manifestPath, address string) (string, error) {
	manifest, err := os.ReadFile(manifestPath)
	if err != nil {
		return "", err
	}
	for _, required := range []string{"kind: ConfigMap", "kind: Deployment", "kind: Service", "name: cloud-native-kv", "readinessProbe:", "livenessProbe:", "path: /healthz", "secretKeyRef:", "KV_API_KEY"} {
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

// TestFakeDeploymentAndCRUD comprueba el despliegue local sin Docker ni Kubernetes.
func TestFakeDeploymentAndCRUD(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	binary := filepath.Join(t.TempDir(), "cloud-native-kv")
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
	apiKey := "fake-platform-key-with-at-least-32-chars"
	command := (fakeDaemon{}).run(binary, address, apiKey)
	command.Dir = root
	if err := command.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = command.Process.Kill()
		_ = command.Wait()
	})

	service, err := (fakeKubernetes{}).apply(filepath.Join(root, "projects", "cloud-native-kv", "kubernetes.yaml"), address)
	if err != nil {
		t.Fatal(err)
	}
	for {
		if err := (fakeKubernetes{}).probe(ctx, service); err == nil {
			break
		}
		select {
		case <-ctx.Done():
			t.Fatalf("fake readiness probe did not pass: %v", ctx.Err())
		case <-time.After(25 * time.Millisecond):
		}
	}
	request, err := http.NewRequest(http.MethodPut, service+"/kv/deployment", strings.NewReader(`{"value":"ready"}`))
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("Authorization", "Bearer "+apiKey)
	request.Header.Set("Content-Type", "application/json")
	client := &http.Client{Timeout: time.Second}
	response, err := client.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	_ = response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("fake deployment PUT status = %d", response.StatusCode)
	}
	get, err := http.NewRequest(http.MethodGet, service+"/kv/deployment", nil)
	if err != nil {
		t.Fatal(err)
	}
	get.Header.Set("Authorization", "Bearer "+apiKey)
	readResponse, err := client.Do(get)
	if err != nil {
		t.Fatal(err)
	}
	body, readErr := io.ReadAll(readResponse.Body)
	_ = readResponse.Body.Close()
	if readErr != nil || readResponse.StatusCode != http.StatusOK || !strings.Contains(string(body), `"value":"ready"`) {
		t.Fatalf("fake deployment GET status/body = %d/%s (read error %v)", readResponse.StatusCode, body, readErr)
	}
}
