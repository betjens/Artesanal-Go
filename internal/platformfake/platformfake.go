package platformfake

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"os/exec"
	"strings"
	"time"
)

// FakeDaemon verifica las directivas esenciales de un Dockerfile y compila/ejecuta el binario Go localmente.
// No construye imagenes OCI reales ni requiere Docker instalado.
type FakeDaemon struct {
	Root string
}

// Build valida que dockerfilePath cumpla el contrato multi-stage sin privilegios y compila targetPkg.
func (d FakeDaemon) Build(ctx context.Context, dockerfilePath, targetPkg, outputBinary string, requiredDirectives []string) error {
	dockerfile, err := os.ReadFile(dockerfilePath)
	if err != nil {
		return err
	}
	content := string(dockerfile)
	for _, required := range requiredDirectives {
		if !strings.Contains(content, required) {
			return fmt.Errorf("Dockerfile is missing %q", required)
		}
	}
	command := exec.CommandContext(ctx, "go", "build", "-trimpath", "-o", outputBinary, targetPkg)
	command.Dir = d.Root
	command.Env = append(os.Environ(), "CGO_ENABLED=0")
	if result, err := command.CombinedOutput(); err != nil {
		return fmt.Errorf("compile service: %w: %s", err, result)
	}
	return nil
}

// Command prepara el proceso local con las variables de entorno de despliegue.
func (d FakeDaemon) Command(binary string, env ...string) *exec.Cmd {
	command := exec.Command(binary)
	command.Dir = d.Root
	command.Env = append(os.Environ(), env...)
	return command
}

// FakeKubernetes valida recursos minimos de un manifiesto YAML y ejecuta probes HTTP locales.
// No reemplaza la validacion de esquemas de un API server Kubernetes real.
type FakeKubernetes struct{}

// Apply comprueba las secciones requeridas del manifiesto y devuelve la URL HTTP local del Service.
func (FakeKubernetes) Apply(manifestPath, localAddress string, requiredFields []string) (string, error) {
	manifest, err := os.ReadFile(manifestPath)
	if err != nil {
		return "", err
	}
	content := string(manifest)
	for _, required := range requiredFields {
		if !strings.Contains(content, required) {
			return "", fmt.Errorf("Kubernetes manifest is missing %q", required)
		}
	}
	return "http://" + localAddress, nil
}

// Probe consulta el endpoint de salud configurado en el manifiesto.
func (FakeKubernetes) Probe(ctx context.Context, serviceURL, healthPath string) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, serviceURL+healthPath, nil)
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
		return fmt.Errorf("probe status = %d", response.StatusCode)
	}
	return nil
}

// FakeNginx valida directivas clave de nginx.conf y emula el reenvio con httputil.ReverseProxy.
type FakeNginx struct{}

// Proxy crea un reverse proxy HTTP en memoria que inyecta cabeceras de correlacion y protocolo.
func (FakeNginx) Proxy(configPath, upstreamURL, traceID string, requiredDirectives []string) (http.Handler, error) {
	configuration, err := os.ReadFile(configPath)
	if err != nil {
		return nil, err
	}
	content := string(configuration)
	for _, required := range requiredDirectives {
		if !strings.Contains(content, required) {
			return nil, fmt.Errorf("Nginx configuration is missing %q", required)
		}
	}
	target, err := url.Parse(upstreamURL)
	if err != nil {
		return nil, err
	}
	proxy := httputil.NewSingleHostReverseProxy(target)
	director := proxy.Director
	proxy.Director = func(request *http.Request) {
		director(request)
		request.Header.Set("X-Trace-ID", traceID)
		request.Header.Set("X-Forwarded-Proto", "http")
	}
	return proxy, nil
}
