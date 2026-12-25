# 15 — Configuración y despliegue (`15-configuration-deployment`)

> 🌐 **Idioma / Language:** **Español** | [English](README.en.md)

## Objetivo pedagógico

Empaquetar, configurar y verificar servicios Go siguiendo principios *Twelve-Factor* y buenas prácticas de seguridad operativa: compilación estática sin `cgo`, imágenes mínimas `FROM scratch` sin privilegios, manifiestos Kubernetes con sondas y restricciones de seguridad, y reenvío mediante proxy inverso — **todo verificable localmente mediante fakes en Go sin exigir Docker, Kubernetes ni Nginx instalados**.

## Artefactos y unidades incluidas

| Artefacto | Nivel | Propósito |
|---|---|---|
| [Dockerfile](Dockerfile) | Profundización | Build multi-stage en `golang:1.27-alpine`, inyección de versión con `-ldflags` y ejecución estática en `scratch` como `USER 65532:65532` |
| [kubernetes.yaml](kubernetes.yaml) | Profundización | `ConfigMap`, `Deployment` (con `readinessProbe`, `livenessProbe` y `securityContext` endurecido) y `Service` para `observable-api` |
| [nginx.conf](nginx.conf) | Profundización | Proxy inverso HTTP que preserva `Host`, `X-Forwarded-For`, `X-Forwarded-Proto` e inyecta `X-Trace-ID` |
| [fake_platform_test.go](fake_platform_test.go) | Avanzado | Prueba de integración local apoyada en `internal/platformfake` que valida contratos, compila/ejecuta el binario real y simula probes y reverse proxy |

## Prerrequisitos

- [14 — Observabilidad (`observable-api`)](../14-observability/observable-api/README.md).

## Casos de uso

- **Imágenes de producción ultramínimas y sin privilegios (`Dockerfile` multi-stage `FROM scratch`):** compilación estática (`CGO_ENABLED=0`) con versión estampada vía `-ldflags` ejecutándose como `USER 65532:65532` sin shell, gestor de paquetes ni superficie de ataque innecesaria en el contenedor.
- **Despliegues *Twelve-Factor* endurecidos en Kubernetes (`kubernetes.yaml`):** cargas productivas que inyectan configuración mediante `ConfigMap`, aplican `securityContext` restrictivo (`runAsNonRoot`, sistema de archivos de solo lectura) y conectan `readinessProbe`/`livenessProbe` contra `/healthz`.
- **Terminación y trazabilidad en proxy inverso de borde (`nginx.conf`):** pasarelas Nginx delante de servicios Go que preservan identidad de origen (`Host`, `X-Forwarded-For`, `X-Forwarded-Proto`) e inyectan `X-Trace-ID` para correlación extremo a extremo.
- **Validación hermética de contratos de plataforma en CI sin demonios externos (`internal/platformfake`):** pruebas automatizadas (`FakeDaemon`, `FakeKubernetes`, `FakeNginx`) que compilan el binario Go real y verifican directivas de seguridad, variables de entorno, sondas HTTP y cabeceras de proxy en máquinas sin Docker, Kubernetes ni Nginx instalados.

## Pensamiento de arquitectura

Go destaca en entornos cloud native por su **enlazado estático (`CGO_ENABLED=0`)** y arranque instantáneo. Sin embargo, los artefactos de infraestructura (`Dockerfile`, YAML de Kubernetes, `nginx.conf`) son **adaptadores operativos externos**, no sustitutos del diseño en Go: la aplicación debe ser configurable por variables de entorno, arrancar y detenerse limpiamente como proceso nativo y exponer endpoints de salud explícitos antes de contenedorizarse.

## Verificación local sin Docker, Kubernetes ni Nginx (Camino principal)

Desde la raíz del repositorio:

```powershell
go test -v ./15-configuration-deployment ./internal/platformfake
```

### Cómo funcionan los fakes (`internal/platformfake`)

- **`FakeDaemon`:** inspecciona las directivas obligatorias del `Dockerfile` (`CGO_ENABLED=0`, `FROM scratch`, usuario no root) y compila/ejecuta el binario real de `observable-api` en un puerto efímero local (`127.0.0.1:0`).
- **`FakeKubernetes`:** verifica la presencia de recursos, variables y sondas en `kubernetes.yaml` y ejecuta la `readinessProbe` HTTP real contra `/healthz`.
- **`FakeNginx`:** valida las directivas de cabecera en `nginx.conf` y emula el reenvío con `net/http/httputil.ReverseProxy` de la biblioteca estándar.
- **Límites explícitos:** estos fakes verifican el contrato observable del servicio Go y directivas esenciales, pero **no** construyen imágenes OCI reales, **no** validan esquemas contra un API server de Kubernetes ni ejecutan el binario de Nginx.

## Ejecución opcional con herramientas externas reales

Si dispones de Docker y un clúster Kubernetes local (Kind / Minikube):

```powershell
docker build --build-arg APP_VERSION=1.0.0 -f 15-configuration-deployment/Dockerfile -t artesanal-go/observable-api:local .
docker run --rm -p 8084:8084 artesanal-go/observable-api:local
```

```powershell
kubectl apply -f 15-configuration-deployment/kubernetes.yaml
kubectl port-forward service/observable-api 8084:8084
```

## Secciones relacionadas y referencias

- Aplicado también en: [Cloud Native Key-Value Store](../projects/cloud-native-kv/README.md).
- **Bibliografía:** [Libro 07 — *Cloud Native Go*](../references/books.md) (Cap. 2, 5, 6 y 10); [Libro 03 — *Distributed Services with Go*](../references/books.md) (Cap. 10); [Libro 06 — *100 Go Mistakes*](../references/books.md) (Cap. 11: Go en Docker/Kubernetes); [Libro 09 — *Let's Go Further*](../references/books.md) (Cap. 16 y 17).
