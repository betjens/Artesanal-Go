# Métricas con `expvar` y Trazado Distribuido W3C con Collector Fake (`tracing-expvar`)

> 🌐 **Idioma / Language:** **Español** | [English](README.en.md)

## 1. Definición y por qué existe

En [observable-api](../observable-api/README.md) introdujimos un `X-Trace-ID` plano para correlacionar líneas de log. Sin embargo, para saber *en qué etapa interna* se gastaron 480 ms de una petición de 500 ms (¿fue el middleware de auth, la consulta SQL o una llamada HTTP saliente?) se necesita un **árbol jerárquico de *spans* padre-hijo** propagado con el estándar **W3C Trace Context (`traceparent`)**, complementado con métricas en vivo del paquete estándar **`expvar`** (**Libro 09 — *Let's Go Further*, Cap. 15** y **Libro 07 — *Cloud Native Go*, Cap. 11**).

## 2. Modelo mental y cómo funciona

En [main.go](main.go):
1. **Estándar W3C `traceparent` (`ParseTraceparent` / `FormatTraceparent`):**
   - Formato `00-<32-hex-trace-id>-<16-hex-parent-span-id>-01`. Rechaza versiones desconocidas e identificadores compuestos enteramente por ceros.
   - Al entrar `GET /checkout` con `traceparent` de un servicio aguas arriba, el middleware crea el span servidor (`ParentSpanID = incomingParentSpan`) y lo guarda en `r.Context()`.
   - Cuando el handler ejecuta `collector.StartSpan(r.Context(), "db.load_cart")`, el span de base de datos hereda automáticamente el **mismo `TraceID`** y enlaza su **`ParentSpanID` al `SpanID` del handler HTTP**, formando un árbol causal exacto.
2. **Fake Collector local (`FakeTraceCollector`):**
   - Sigue la política de biblioteca estándar y fakes locales de la guía: permite ejecutar, probar y verificar árboles de spans, duraciones y propagación en `context.Context` con `0` dependencias externas y sin levantar un collector OpenTelemetry o Jaeger.
3. **Métricas estructuradas en JSON con `expvar` (`ExpvarStats`):**
   - Usa `expvar.Int` (total de solicitudes), `expvar.Map` (desglose concurrente seguro por código HTTP `"200"`, `"404"`, `"500"`) y `expvar.Func` (`runtime.NumGoroutine()` en tiempo real).
   - Instanciar `new(expvar.Int)` y `new(expvar.Map).Init()` por instancia de servidor en lugar de `expvar.NewInt("global_name")` evita pánicos por registro duplicado en tests paralelos.

## 3. Casos de uso

- **Desglose de cuellos de botella entre microservicios y bases de datos (W3C `traceparent`):** flujos críticos como `/checkout` que aceptan `traceparent` del API Gateway, abren spans hijos (`db.load_cart`) sobre `r.Context()` y propagan el contexto aguas abajo con `InjectTraceparent` para identificar qué etapa exacta degrada el percentil p99.
- **Pruebas unitarias de instrumentación sin colectores externos (`FakeTraceCollector`):** validación en CI de que los middlewares y repositorios encadenan correctamente `TraceID` y `ParentSpanID` sin levantar contenedores de Jaeger u OpenTelemetry Collector.
- **Diagnóstico en vivo de estado del runtime y códigos HTTP (`ExpvarStats` encapsulado):** endpoints internos de administración que exponen en JSON contadores por código de respuesta (`expvar.Map`) y conteo instantáneo de goroutines (`runtime.NumGoroutine()`) para detectar fugas sin colisiones globales en tests paralelos.

## 4. Pensamiento arquitectónico y seguridad operativa

- **Nunca expongas `/debug/vars` de `expvar` públicamente a Internet:** el registro global de `expvar` incluye por defecto `cmdline` (argumentos de arranque) y `memstats` detalladas del proceso. Sirve las métricas en un puerto interno de administración o protégelas con autenticación/proxy inverso.
- **Muestreo (*Sampling*) en producción:** recolectar el 100 % de los spans en un servicio de 50 000 req/s satura red y almacenamiento de trazas; los sistemas reales muestrean un porcentaje base (ej. 1 %–5 %) más el 100 % de las trazas con error o latencia alta (*tail-based sampling*).

## 5. Incorrecto vs Correcto (*Bad vs Good*)

```go
// INCORRECTO 1: llamar `expvar.NewInt("requests")` dentro de `newHandler()`:
// la segunda vez que un test llama `newHandler()`, `expvar.Publish` lanza `panic: Reuse of exported var name`!

// INCORRECTO 2: crear spans hijos con `context.Background()` en vez de `r.Context()`, rompiendo el árbol padre-hijo.

// CORRECTO: instanciar `new(expvar.Int)` encapsulado y propagar siempre el `ctx` enriquecido por `StartSpan`.
```

## 6. Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
go run ./14-observability/tracing-expvar
go test -v -cover ./14-observability/tracing-expvar
```

Salida representativa de `go run`:

```text
trace=01a2... spans=2
```

## 7. Relacionado y referencias bibliográficas

- **Prerrequisito:** [Servicio observable (`observable-api`)](../observable-api/README.md).
- **Siguiente paso:** [15 — Configuración y despliegue](../../15-configuration-deployment/README.md).
- **Libros de referencia ([catálogo](../../references/books.md)):**
  - **Libro 09 — *Let's Go Further***: Cap. 15 (*Exposing metrics with `expvar`, custom metrics & recording HTTP status codes*).
  - **Libro 07 — *Cloud Native Go***: Cap. 11 (*Observability: distributed tracing spans & context propagation*).
  - **Libro 03 — *Distributed Services with Go***: Cap. 06 (*Observability: metrics, structured logs & traces*).
