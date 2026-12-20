# Configuración y despliegue

- [Servicio observable](../14-observability/observable-api/README.md): variables `.env`, feature flag y versión de compilación.
- [Dockerfile](Dockerfile): imagen mínima compilada con Go.
- [Manifiesto Kubernetes](kubernetes.yaml): Deployment, Service, configuración y probes.
- [Proxy inverso Nginx](nginx.conf): reenvío HTTP con cabeceras de origen y correlación.

## Contenedor

Desde la raíz del repositorio:

```powershell
docker build --build-arg APP_VERSION=1.0.0 -f 15-configuration-deployment/Dockerfile -t artesanal-go/observable-api:local .
docker run --rm -p 8084:8084 artesanal-go/observable-api:local
```

La imagen contiene un binario estático y se ejecuta como usuario sin privilegios.

## Kubernetes

Carga primero la imagen en el clúster local (por ejemplo, con el comando de carga propio de Minikube o Kind) y aplica el manifiesto:

```powershell
kubectl apply -f 15-configuration-deployment/kubernetes.yaml
kubectl port-forward service/observable-api 8084:8084
```

La readiness probe y la liveness probe consultan `/healthz`. `ConfigMap` controla la dirección y el feature flag.

## Verificación sin Docker ni clúster

```powershell
go test ./15-configuration-deployment
```

La prueba usa `fakeDaemon` para revisar los pasos principales del Dockerfile, compilar y arrancar el binario real. `fakeKubernetes` comprueba los recursos y probes esperados y consulta el servicio local. `fakeNginx` revisa las directivas de proxy y simula el reenvío HTTP con `httputil.ReverseProxy`. Es una prueba de integración local; no construye una imagen, valida el manifiesto con un API server Kubernetes ni ejecuta Nginx.

## Proxy inverso

`nginx.conf` muestra cómo reenviar solicitudes al Service `observable-api` y preservar la IP, el esquema y un identificador de solicitud. El proxy debe ejecutarse en una red donde resuelva ese nombre de servicio.
