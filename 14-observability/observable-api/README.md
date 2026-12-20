# Servicio observable

Servidor Go sin dependencias externas con logs JSON, contadores HTTP, health check, versión y feature flag.

Desde la raíz del repositorio:

```powershell
Copy-Item .env.example .env
go run ./14-observability/observable-api
```

Escucha en `OBSERVABILITY_ADDR` (por defecto `:8084`). Rutas: `/healthz`, `/metrics`, `/version` y `/feature`. La feature responde cuando `FEATURE_GREETING=true`. `APP_VERSION` puede fijar la versión local; al compilar, `-ldflags "-X main.version=1.0.0"` establece la versión inicial.

Cada solicitud recibe un `X-Trace-ID` y un log JSON con método, ruta, estado, duración e identificador. Se conserva un identificador hexadecimal entrante válido. `/metrics` expone contadores Prometheus de solicitudes y errores. El identificador sirve para correlacionar logs, no es una traza distribuida ni un reemplazo de OpenTelemetry.

Para contenedor, Kubernetes y proxy inverso, sigue [Configuración y despliegue](../../15-configuration-deployment/README.md).
