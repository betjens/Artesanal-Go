# 15 — Configuration and Deployment (`15-configuration-deployment`)

> 🌐 **Language / Idioma:** [Español](README.md) | **English**

## Pedagogical Goal

Package, configure, and verify Go services following *Twelve-Factor* principles and operational security best practices: static builds without `cgo`, minimal unprivileged `FROM scratch` container images, Kubernetes manifests with probes and hardened security contexts, and reverse-proxy forwarding — **all locally verifiable through Go fakes without requiring Docker, Kubernetes, or Nginx to be installed**.

## Included Artifacts and Units

| Artifact | Level | Purpose |
|---|---|---|
| [Dockerfile](Dockerfile) | Deep Dive | Multi-stage build on `golang:1.27-alpine`, version stamping via `-ldflags`, and static execution on `scratch` as `USER 65532:65532` |
| [kubernetes.yaml](kubernetes.yaml) | Deep Dive | `ConfigMap`, `Deployment` (with `readinessProbe`, `livenessProbe`, and hardened `securityContext`), and `Service` for `observable-api` |
| [nginx.conf](nginx.conf) | Deep Dive | HTTP reverse proxy preserving `Host`, `X-Forwarded-For`, `X-Forwarded-Proto`, and injecting `X-Trace-ID` |
| [fake_platform_test.go](fake_platform_test.go) | Advanced | Local integration test backed by `internal/platformfake` that validates contracts, builds/runs the real binary, and simulates probes and reverse proxying |

## Prerequisites

- [14 — Observability (`observable-api`)](../14-observability/observable-api/README.en.md).

## Real-World Use Cases

- **Minimal unprivileged production container images (multi-stage `FROM scratch` `Dockerfile`):** static Go binaries (`CGO_ENABLED=0`) stamped with `-ldflags` build versions running as `USER 65532:65532` with no shell, package manager, or extraneous OS attack surface.
- **Hardened *Twelve-Factor* Kubernetes workloads (`kubernetes.yaml`):** cluster deployments wiring runtime configuration via `ConfigMap`, enforcing restrictive `securityContext` policies (`runAsNonRoot`, read-only root filesystem), and binding `readinessProbe`/`livenessProbe` checks to `/healthz`.
- **Edge reverse-proxy forwarding and trace injection (`nginx.conf`):** Nginx ingress proxies fronting Go services while preserving client context (`Host`, `X-Forwarded-For`, `X-Forwarded-Proto`) and injecting `X-Trace-ID` correlation headers upstream.
- **Daemon-free CI verification of deployment contracts (`internal/platformfake`):** fast integration tests (`FakeDaemon`, `FakeKubernetes`, `FakeNginx`) compiling the real Go binary and asserting Dockerfile hardening rules, env wiring, HTTP probes, and proxy headers on runners without Docker, Kubernetes, or Nginx installed.

## Architectural Thinking

Go excels in cloud-native environments thanks to **static linking (`CGO_ENABLED=0`)** and instant startup. However, infrastructure artifacts (`Dockerfile`, Kubernetes YAML, `nginx.conf`) are **external operational adapters**, not substitutes for clean Go design: the application must be configurable via environment variables, start and shut down cleanly as a native OS process, and expose explicit health endpoints before being containerized.

## Local Verification Without Docker, Kubernetes, or Nginx (Primary Path)

From the repository root:

```powershell
go test -v ./15-configuration-deployment ./internal/platformfake
```

### How the Fakes Work (`internal/platformfake`)

- **`FakeDaemon`:** inspects mandatory `Dockerfile` directives (`CGO_ENABLED=0`, `FROM scratch`, non-root user) and compiles/runs the real `observable-api` binary on a local ephemeral port (`127.0.0.1:0`).
- **`FakeKubernetes`:** verifies required resources, environment variables, and probes in `kubernetes.yaml`, then executes the real HTTP `readinessProbe` against `/healthz`.
- **`FakeNginx`:** validates header directives in `nginx.conf` and emulates request forwarding with Go's standard `net/http/httputil.ReverseProxy`.
- **Explicit boundaries:** these fakes verify the Go service's observable contract and essential deployment directives, but they do **not** build real OCI images, validate schemas against a Kubernetes API server, or execute the Nginx binary.

## Optional Execution With Real External Tooling

If you have Docker and a local Kubernetes cluster (Kind / Minikube) installed:

```powershell
docker build --build-arg APP_VERSION=1.0.0 -f 15-configuration-deployment/Dockerfile -t artesanal-go/observable-api:local .
docker run --rm -p 8084:8084 artesanal-go/observable-api:local
```

```powershell
kubectl apply -f 15-configuration-deployment/kubernetes.yaml
kubectl port-forward service/observable-api 8084:8084
```

## Related Sections and References

- Also applied in: [Cloud Native Key-Value Store](../projects/cloud-native-kv/README.en.md).
- **Bibliography:** [Book 07 — *Cloud Native Go*](../references/books.en.md) (Ch. 2, 5, 6, and 10); [Book 03 — *Distributed Services with Go*](../references/books.en.md) (Ch. 10); [Book 06 — *100 Go Mistakes*](../references/books.en.md) (Ch. 11: Go in Docker/Kubernetes); [Book 09 — *Let's Go Further*](../references/books.en.md) (Ch. 16 and 17).
