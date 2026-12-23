// ES: Prueba de integración de compilación, manifiestos y despliegue simulado sin demonios externos.
// EN: Integration test for build, manifests, and simulated deployment without external daemons.
package main

import (
	"context"
	"io"
	"net"
	"net/http"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"artesanal-go/internal/platformfake"
)

// ES: TestFakeDeploymentAndCRUD valida Dockerfile, kubernetes.yaml, sondas /healthz y tráfico CRUD real.
// EN: TestFakeDeploymentAndCRUD validates Dockerfile, kubernetes.yaml, /healthz probes, and live CRUD traffic.
func TestFakeDeploymentAndCRUD(t *testing.T) {
	// ES: Prepara rutas del repositorio, binario temporal y timeout global de compilación.
	// EN: Prepare repository paths, temporary binary output, and overall build timeout.
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	binary := filepath.Join(t.TempDir(), "cloud-native-kv")
	if runtime.GOOS == "windows" {
		binary += ".exe"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	// ES: Valida directivas del Dockerfile y compila el binario real mediante FakeDaemon.
	// EN: Validate Dockerfile directives and compile the real binary through FakeDaemon.
	daemon := platformfake.FakeDaemon{Root: root}
	err = daemon.Build(
		ctx,
		filepath.Join(root, "projects", "cloud-native-kv", "Dockerfile"),
		"./projects/cloud-native-kv",
		binary,
		[]string{"FROM golang:1.27-alpine AS build", "CGO_ENABLED=0 go build", "FROM scratch", "USER 65532:65532"},
	)
	if err != nil {
		t.Fatal(err)
	}

	// ES: Reserva un puerto efímero libre y lanza el proceso compilado con variables de entorno.
	// EN: Reserve a free ephemeral port and launch the compiled process with environment variables.
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := listener.Addr().String()
	_ = listener.Close()

	apiKey := "fake-platform-key-with-at-least-32-chars"
	command := daemon.Command(binary, "KV_ADDR="+address, "KV_API_KEY="+apiKey)
	if err := command.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = command.Process.Kill()
		_ = command.Wait()
	})

	// ES: Audita el manifiesto Kubernetes y ejecuta la sonda de readiness hasta que el servicio esté listo.
	// EN: Audit the Kubernetes manifest and poll the readiness probe until the service becomes ready.
	k8s := platformfake.FakeKubernetes{}
	service, err := k8s.Apply(
		filepath.Join(root, "projects", "cloud-native-kv", "kubernetes.yaml"),
		address,
		[]string{"kind: ConfigMap", "kind: Deployment", "kind: Service", "name: cloud-native-kv", "readinessProbe:", "livenessProbe:", "path: /healthz", "secretKeyRef:", "KV_API_KEY"},
	)
	if err != nil {
		t.Fatal(err)
	}
	for {
		if err := k8s.Probe(ctx, service, "/healthz"); err == nil {
			break
		}
		select {
		case <-ctx.Done():
			t.Fatalf("fake readiness probe did not pass: %v", ctx.Err())
		case <-time.After(25 * time.Millisecond):
		}
	}

	// ES: Ejecuta operaciones PUT y GET contra el proceso en ejecución verificando persistencia en memoria.
	// EN: Execute PUT and GET requests against the running process to verify end-to-end CRUD behavior.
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
