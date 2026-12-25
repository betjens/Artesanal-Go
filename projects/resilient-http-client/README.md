# Resilient HTTP Client

> 🌐 **Idioma / Language:** **Español** | [English](README.en.md)

## Alcance y Requisitos

Cliente HTTP resiliente construido **100 % con la biblioteca estándar de Go (Go 1.27)**, sin dependencias externas ni estado global mutable. Envuelve `*http.Client` con límite estricto de reintentos, backoff exponencial cancelable mediante `context.Context`, disyuntor (*Circuit Breaker*) con reloj inyectable determinista y propagación automática de correlación W3C `traceparent` junto con `Idempotency-Key`.

- **Requisitos:** Go 1.27 (`module artesanal-go`). Cero paquetes de terceros y cero esperas arbitrarias en pruebas.

## Arquitectura

`ResilientClient` intercepta cada operación saliente antes de delegar al transporte `*http.Client`:

```text
Solicitud HTTP + Context
   │
   ├─► Correlación: preserva/genera Idempotency-Key + W3C traceparent (00-<trace>-<span>-01)
   ├─► Bucle acotado de intentos (1..MaxAttempts)
   │      ├─► Circuit Breaker (Closed / Open / Half-Open gobernado por now func() time.Time)
   │      ├─► *http.Client.Do (reproducción segura del cuerpo y drenado de respuestas transitorias)
   │      └─► Clasificador de fallos:
   │             • Red / 429 / 502 / 503 / 504 -> registra fallo transitorio + backoff con select/ctx.Done()
   │             • 400 / 401 / 404             -> retorno inmediato sin reintento ni apertura del circuito
   └─► ClientMetrics (contadores atómicos encapsulados por instancia)
```

## Decisiones de diseño

1. **Clasificación selectiva de errores:** reintentar un `400 Bad Request`, `401 Unauthorized` o `404 Not Found` desperdicia recursos y puede abrir falsamente el disyuntor por entradas inválidas del usuario. Solo los errores de red y códigos `429`, `502`, `503` y `504` alimentan el backoff y el contador de fallos del *Circuit Breaker*.
2. **Reloj inyectable (`Now func() time.Time`) y backoff cancelable:** las transiciones `Closed -> Open -> Half-Open -> Closed` se evalúan comparando marcas temporales inyectadas; el backoff utiliza `time.NewTimer` combinado con `select` sobre `<-ctx.Done()`, liberando inmediatamente el timer al cancelar el contexto sin bloqueos residuales.
3. **Idempotencia estable entre reintentos:** si el llamador no define `Idempotency-Key`, el cliente genera una clave criptográfica de 128 bits antes del primer intento y reutiliza **exactamente la misma clave** (y el mismo `traceID` con un nuevo `spanID` hijo por intento) en todas las retransmisiones de la operación lógica.
4. **Drenado y cierre de cuerpos intermedios:** antes de cada reintento se drena y cierra `resp.Body` para permitir que `http.Transport` reutilice la conexión TCP subyacente (*keep-alive*).

## Conceptos combinados

- [API HTTP y JSON](../../10-networking-communication/http-json/README.md)
- [Patrones de resiliencia: Retry, Circuit Breaker e Idempotencia](../../13-resilience-scalability/resilient-api/README.md)
- [Control de sobrecarga y presupuestos de llamadas](../../13-resilience-scalability/throttle-debounce-shedding/README.md)
- [Propagación W3C Traceparent y métricas locales](../../14-observability/tracing-expvar/README.md)

## Casos de uso

- **Integración con pasarelas de pago y APIs bancarias (`Idempotency-Key` + Retry selectivo):** reintentar automáticamente ante `502`/`503`/`504` reutilizando la misma clave de idempotencia para evitar cobros duplicados, abortando sin reintentar ante errores `400`/`401`/`404`.
- **Prevención de fallos en cascada entre microservicios (*Circuit Breaker*):** cortar llamadas en memoria (`ErrCircuitOpen`) cuando un servicio aguas abajo entra en degradación severa, dándole tiempo para recuperarse antes de probar en estado *Half-Open*.
- **SDKs internos corporativos con trazabilidad extremo a extremo (`traceparent` + `context.Context`):** propagar el `traceID` distribuido en cada intento y cancelar al instante esperas de *backoff* cuando vence el timeout de la petición original del usuario.

## Ejecución

Desde la raíz del repositorio:

```powershell
go run ./projects/resilient-http-client
```

`main.go` inicia un `http.Server` local efímero (`127.0.0.1:0`) configurado con timeouts defensivos (`ReadHeaderTimeout: 5s`, `ReadTimeout: 10s`, `WriteTimeout: 10s`, `IdleTimeout: 60s`) y parada ordenada mediante `signal.NotifyContext`. El servidor simula un fallo transitorio `503 Service Unavailable` en el primer intento y responde `201 Created` en el reintento verificando `Idempotency-Key` y `traceparent`.

Salida esperada (los identificadores hexadecimales varían en cada ejecución):

```text
status=201 attempts=2 retries=1 body={"attempt":2,"idempotency_key":"idem-...","status":"confirmed","traceparent":"00-...-...-01"}
```

## Pruebas

```powershell
go test -v -race -cover ./projects/resilient-http-client
```

Escenarios verificados en `client_test.go` sin esperas bloqueantes:
- Recuperación completa tras dos `503 Service Unavailable` seguidos de `200 OK`, comprobando reenvío íntegro del payload JSON e invariancia de `Idempotency-Key`.
- No-reintento ante `400 Bad Request`, `401 Unauthorized` y `404 Not Found` (`hits == 1`).
- Apertura rápida del *Circuit Breaker* (`ErrCircuitOpen`) tras superar `FailureThreshold`, rechazo en memoria sin golpear al servidor y recuperación *half-open* avanzando el reloj inyectable.
- Cancelación instantánea de `context.Context` en mitad de una ventana larga de backoff.
- Conservación del `traceID` entrante y generación de un nuevo `spanID` hijo bajo formato W3C `00-<trace>-<span>-01`.

## Observabilidad y Seguridad

- **Métricas encapsuladas (`ClientMetrics`):** cada instancia expone `Snapshot()` con `AttemptsTotal`, `RetriesTotal`, `SuccessTotal`, `CircuitShortTotal` y `TransientFailTotal` usando `sync/atomic`.
- **Trazabilidad:** generación de entropía con `crypto/rand` evitando identificadores nulos prohibidos por la especificación W3C Trace Context.
- **Timeouts explícitos:** tanto el `*http.Client` por defecto como el `http.Server` de demostración imponen límites estrictos de lectura, escritura y cabeceras para mitigar agotamiento de descriptores (*Slowloris*).

## Límites explícitos del modo local/fake

- El estado del *Circuit Breaker* vive en la memoria de cada instancia de `ResilientClient` (por destino lógico); no comparte estado entre procesos ni ajusta presupuestos adaptativos globales.
- El reintento reproduce cuerpos en memoria (`bufferBody`), adecuado para cargas JSON de control/API pero no para *streaming* de archivos de varios gigabytes.
- La cabecera `Idempotency-Key` solo garantiza ausencia de efectos duplicados si el servidor receptor implementa almacenamiento transaccional de claves idempotentes.

## Bibliografía

Consultar el [Catálogo bibliográfico](../../references/books.md):
- **Libro 07 — *Cloud Native Go* (Matthew A. Titmus):** Cap. 4 (*Stability Patterns: Circuit Breaker, Retry*) y Cap. 11 (*Observability & Telemetry*).
- **Libro 06 — *100 Go Mistakes and How to Avoid Them* (Teiva Harsanyi):** Cap. 08 (*Concurrency*), Cap. 09 (*Standard Library: net/http resource leaks & timeouts*) y Cap. 10 (*Testing without arbitrary waits*).
- **Libro 01 — *Learning Go* (Jon Bodner):** Cap. 13 (*Standard Library: net/http*) y Cap. 14 (*Context*).
