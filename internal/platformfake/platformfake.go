// ES: Paquete platformfake ofrece dobles de prueba locales para validar contratos de Docker, Kubernetes y Nginx sin demonios externos.
// EN: Package platformfake provides local test doubles to validate Docker, Kubernetes, and Nginx contracts without external daemons.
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

// ES: FakeDaemon verifica las directivas esenciales de un Dockerfile y compila/ejecuta el binario Go localmente sin requerir Docker instalado.
// EN: FakeDaemon verifies essential Dockerfile directives and builds/runs the Go binary locally without requiring Docker to be installed.
type FakeDaemon struct {
	// ES: Root indica el directorio raiz del modulo desde donde se invoca go build.
	// EN: Root specifies the module root directory from which go build is invoked.
	Root string
}

// ES: Build valida que dockerfilePath cumpla el contrato multi-stage sin privilegios y compila targetPkg.
// EN: Build validates that dockerfilePath meets the non-privileged multi-stage contract and compiles targetPkg.
func (d FakeDaemon) Build(ctx context.Context, dockerfilePath, targetPkg, outputBinary string, requiredDirectives []string) error {
	// ES: Leemos el Dockerfile y comprobamos que contenga todas las directivas exigidas.
	// EN: Read the Dockerfile and verify that it contains all required directives.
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

	// ES: Compilamos el binario estatico localmente con CGO deshabilitado y rutas recortadas.
	// EN: Compile the static binary locally with CGO disabled and trimmed paths.
	command := exec.CommandContext(ctx, "go", "build", "-trimpath", "-o", outputBinary, targetPkg)
	command.Dir = d.Root
	command.Env = append(os.Environ(), "CGO_ENABLED=0")
	if result, err := command.CombinedOutput(); err != nil {
		return fmt.Errorf("compile service: %w: %s", err, result)
	}
	return nil
}

// ES: Command prepara el proceso local con las variables de entorno de despliegue.
// EN: Command prepares the local process with deployment environment variables.
func (d FakeDaemon) Command(binary string, env ...string) *exec.Cmd {
	// ES: Configuramos el ejecutable, su directorio de trabajo y las variables adicionales.
	// EN: Configure the executable, its working directory, and additional environment variables.
	command := exec.Command(binary)
	command.Dir = d.Root
	command.Env = append(os.Environ(), env...)
	return command
}

// ES: FakeKubernetes valida recursos minimos de un manifiesto YAML y ejecuta probes HTTP locales sin requerir un API server real.
// EN: FakeKubernetes validates minimal YAML manifest resources and runs local HTTP probes without requiring a real API server.
type FakeKubernetes struct{}

// ES: Apply comprueba las secciones requeridas del manifiesto y devuelve la URL HTTP local del Service.
// EN: Apply checks required manifest sections and returns the local HTTP URL for the Service.
func (FakeKubernetes) Apply(manifestPath, localAddress string, requiredFields []string) (string, error) {
	// ES: Cargamos el manifiesto YAML y verificamos cada campo obligatorio.
	// EN: Load the YAML manifest and verify each mandatory field.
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

// ES: Probe consulta el endpoint de salud configurado en el manifiesto.
// EN: Probe queries the health endpoint configured in the manifest.
func (FakeKubernetes) Probe(ctx context.Context, serviceURL, healthPath string) error {
	// ES: Construimos y enviamos la peticion GET con un timeout acotado de readiness.
	// EN: Build and send the GET request with a bounded readiness timeout.
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, serviceURL+healthPath, nil)
	if err != nil {
		return err
	}
	response, err := (&http.Client{Timeout: 250 * time.Millisecond}).Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()

	// ES: Drenamos el cuerpo para reutilizar conexiones y exigimos estado HTTP 200 OK.
	// EN: Drain the body to allow connection reuse and require an HTTP 200 OK status.
	_, _ = io.Copy(io.Discard, response.Body)
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("probe status = %d", response.StatusCode)
	}
	return nil
}

// ES: FakeNginx valida directivas clave de nginx.conf y emula el reenvio con httputil.ReverseProxy.
// EN: FakeNginx validates key nginx.conf directives and emulates forwarding with httputil.ReverseProxy.
type FakeNginx struct{}

// ES: Proxy crea un reverse proxy HTTP en memoria que inyecta cabeceras de correlacion y protocolo.
// EN: Proxy creates an in-memory HTTP reverse proxy that injects correlation and protocol headers.
func (FakeNginx) Proxy(configPath, upstreamURL, traceID string, requiredDirectives []string) (http.Handler, error) {
	// ES: Leemos nginx.conf y verificamos la presencia de todas las directivas esperadas.
	// EN: Read nginx.conf and verify the presence of all expected directives.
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

	// ES: Parseamos el upstream y personalizamos el Director para inyectar X-Trace-ID y X-Forwarded-Proto.
	// EN: Parse the upstream URL and customize the Director to inject X-Trace-ID and X-Forwarded-Proto.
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
