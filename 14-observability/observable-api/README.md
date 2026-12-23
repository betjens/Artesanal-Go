# Servicio observable (`observable-api`)

> 🌐 **Idioma / Language:** **Español** | [English](README.en.md)

## 1. Definición y por qué existe

Operar un servicio en producción sin telemetría obliga a adivinar por qué falla o qué versión exacta está corriendo. Esta unidad demuestra cómo instrumentar un servicio HTTP con la biblioteca estándar de Go combinando **logs estructurados JSON (`log/slog`)**, **correlación de solicitudes (`X-Trace-ID`)**, **contadores atómicos de métricas HTTP (`/metrics`)**, **sonda de salud (`/healthz`)**, **versión inyectada en compilación (`/version`)** y **feature flags por configuración (`/feature`)**.

## 2. Modelo mental y cómo funciona

En [main.go](main.go):
1. **Captura fiable del código HTTP (`statusWriter`):** envuelve `http.ResponseWriter` interceptando tanto `WriteHeader(status)` explícito como el `200 OK` implícito del primer `Write(body)`, permitiendo registrar estado real y contabilizar errores (`status >= 400`).
2. **Contadores atómicos aislados por instancia:** `requestCount` y `errorCount` (`atomic.Uint64`) viven encapsulados dentro de `newHandler`, evitando cerrojos en la ruta crítica y eliminando estado global mutable compartido entre tests.
3. **Saneamiento y propagación de `X-Trace-ID`:** `validTraceID` acepta únicamente cadenas hexadecimales de 16 a 64 caracteres (evitando inyección de cabeceras o logs gigantes desde el exterior); si falta o es inválido, `newTraceID()` genera 128 bits aleatorios con `crypto/rand`.
4. **Metadatos de build y flags:** la variable `version` puede fijarse en tiempo de compilación con `-ldflags "-X main.version=1.0.0"` o sobreescribirse con `APP_VERSION`; `FEATURE_GREETING` activa o apaga `/feature`.

## 3. Casos de uso

- Plantilla base de observabilidad, health checks y metadatos operativos para microservicios Go contenedorizados (utilizada directamente en [15 — Configuración y despliegue](../../15-configuration-deployment/README.md)).

## 4. Pensamiento arquitectónico, límites y trade-offs

- **Correlación de logs vs Trazado distribuido real:** `X-Trace-ID` permite filtrar todos los logs de una petición, pero **no** sustituye un árbol jerárquico de *spans* con tiempos padre-hijo ni el protocolo W3C Trace Context / OpenTelemetry.
- **Formato Prometheus sin SDK:** exponer contadores básicos en formato texto `version=0.0.4` con `atomic.Uint64` tiene coste casi nulo y cero dependencias; cuando se requieren histogramas complejos de percentiles y etiquetas multidimensionales dinámicas, debe vigilarse la explosión de cardinalidad de etiquetas.

## 5. Incorrecto vs Correcto (*Bad vs Good*)

```go
// INCORRECTO: reflejar X-Trace-ID entrante sin validar formato/longitud (riesgo de log injection)
// o declarar contadores de métricas como variables globales mutables que contaminan tests paralelos.
traceID := r.Header.Get("X-Trace-ID") // Un atacante puede enviar miles de bytes o saltos de línea.

// CORRECTO: validar longitud [16..64] y formato hexadecimal antes de aceptar el identificador externo.
traceID := validTraceID(r.Header.Get("X-Trace-ID"))
if traceID == "" {
    traceID = newTraceID()
}
```

### Errores frecuentes
- No envolver `ResponseWriter` y registrar siempre `200` en los logs aunque el handler haya devuelto `404` o `500`.
- Registrar secretos, contraseñas o tokens Bearer completos en campos de `slog`.

## 6. Cuándo usarlo / Cuándo evitarlo

- **Usarlo:** en todo servicio HTTP desde su primer despliegue.
- **Evitar:** registrar cuerpos completos de petición/respuesta en cada línea de log bajo alta carga (degrada rendimiento y expone PII).

## 7. Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
Copy-Item .env.example .env
go test -v -cover ./14-observability/observable-api
go run -ldflags "-X main.version=1.0.0" ./14-observability/observable-api
```

Escucha en `OBSERVABILITY_ADDR` (por defecto `:8084`). Rutas disponibles: `GET /healthz`, `GET /version`, `GET /metrics` y `GET /feature` (activa con `FEATURE_GREETING=true`).

## 8. Relacionado y referencias bibliográficas

- **Siguiente paso:** [15 — Configuración y despliegue](../../15-configuration-deployment/README.md) y [Cloud Native Key-Value Store](../../projects/cloud-native-kv/README.md).
- **Libros de referencia ([catálogo](../../references/books.md)):**
  - **Libro 07 — *Cloud Native Go***: Cap. 10 (*Configuration & Feature flags*) y Cap. 11 (*Observability: logs, metrics, tracing*).
  - **Libro 03 — *Distributed Services with Go***: Cap. 06 (*Observability & Telemetry*).
  - **Libro 04 — *Efficient Go***: Cap. 05 (*Performance Observability & metric semantics*).
  - **Libro 09 — *Let's Go Further***: Cap. 7 (*Structured JSON logs*), Cap. 15 (*Request-level metrics*) y Cap. 16 (*Build versioning with `-ldflags`*).
