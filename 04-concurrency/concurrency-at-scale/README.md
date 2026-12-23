# Concurrencia a escala: propagación de errores, Heartbeats, Hedging y Rate Limiting (`concurrency-at-scale`)

> 🌐 **Idioma / Language:** **Español** | [English](README.en.md)

## 1. Definición y por qué existe

En sistemas concurrentes de producción no basta con intercambiar mensajes: las goroutines fallan, se quedan colgadas esperando dependencias lentas (*tail latency*) o reciben picos de tráfico superiores a la capacidad aguas abajo. **Libro 02 (*Concurrency in Go*, Cap. 07)** reúne cuatro patrones operativos para mantener sistemas concurrentes sanos bajo fallos y carga real.

## 2. Modelo mental y cómo funciona

En [main.go](main.go):
1. **Grupo estructurado de tareas y errores (`TaskGroup`):**
   - Implementa en biblioteca estándar pura el patrón `errgroup`: agrupa subtareas bajo un `context.WithCancel` derivado. En cuanto **la primera subtarea devuelve un `error`**, `sync.Once` registra ese error raíz y cancela inmediatamente el contexto de todas las goroutines hermanas para no desperdiciar recursos.
2. **Heartbeats no bloqueantes (`WorkWithHeartbeat`):**
   - El worker envía un pulso por un canal con buffer `1` usando `select { case heartbeats <- struct{}{}: default: }` al iniciar cada unidad de trabajo.
   - El `default` es vital: si ningún monitor está escuchando los latidos en ese instante, el worker **jamás se bloquea** por culpa de su propia telemetría.
3. **Solicitudes replicadas / *Hedging* (`HedgedRequest`):**
   - Mitiga la latencia de cola ($p_{99}$) consultando $N$ réplicas idempotentes en paralelo, devolviendo la primera respuesta exitosa e invocando `defer cancel()` al salir.
   - El canal `outcomes` se dimensiona a `len(replicas)` para garantizar que las réplicas perdedoras depositen su retorno sin bloquearse jamás.
4. **Rate Limiting continuo por *Token Bucket* (`TokenBucket`):**
   - Mantiene una cubeta de capacidad `capacity` (*burst* máximo) que se recarga continuamente a razón de `refillRate` tokens/segundo según el delta temporal `now.Sub(lastRefill)`. Recibir `now time.Time` explícito permite verificar ráfagas y recargas sub-segundo con precisión matemática y sin `time.Sleep`.

## 3. Casos de uso

- **`TaskGroup`:** handlers BFF/agregadores que disparan 3 consultas paralelas y deben abortar las otras 2 si una consulta obligatoria falla.
- **`Heartbeats`:** workers de larga duración cuyos supervisores deben distinguir entre "trabajo legítimamente largo que sigue avanzando" y "goroutine muerta en un bloqueo".
- **`HedgedRequest`:** lecturas críticas de baja latencia sobre réplicas sin estado o almacenes clave-valor replicados.
- **`TokenBucket`:** protección de clientes y servidores frente a ráfagas abusivas respetando un caudal sostenido.

## 4. Pensamiento arquitectónico y trade-offs

- **Coste del *Hedging*:** consultar siempre 3 réplicas triplica la carga total del clúster. En producción suele aplicarse *hedging diferido* (enviar la segunda petición solo cuando la primera supera el percentil $p_{95}$) y únicamente sobre **lecturas u operaciones estrictamente idempotentes**.
- **Concurrencia estructurada:** `TaskGroup.Wait()` garantiza que ninguna goroutine hija sobreviva al ámbito que la creó, eliminando fugas de contexto y carreras sobre variables locales tras el retorno.

## 5. Incorrecto vs Correcto (*Bad vs Good*)

```go
// INCORRECTO 1: enviar heartbeats de forma bloqueante `heartbeats <- struct{}{}`:
// si el monitor falla o deja de leer, ¡el propio mecanismo de monitoreo congela al worker!

// INCORRECTO 2: HedgedRequest con `outcomes := make(chan outcome)` sin buffer:
// tras recibir al ganador y retornar, las N-1 goroutines lentas quedan fugadas intentando escribir en `outcomes`.

// CORRECTO: `select { case heartbeats <- struct{}{}: default: }` y `make(chan outcome, len(replicas))`.
```

### Errores frecuentes
- Aplicar `HedgedRequest` sobre operaciones no idempotentes sin `Idempotency-Key`, multiplicando efectos secundarios.
- Implementar rate limiting reiniciando contadores enteros en bordes fijos de minuto (permite el doble del límite justo en la frontera `00:59` -> `01:00`, problema que el *Token Bucket* continuo evita).

## 6. Cuándo usarlo / Cuándo evitarlo

- **Usar `TaskGroup`:** siempre que lances un conjunto acotado de goroutines que cooperan para producir una única respuesta compuesta.
- **Usar `TokenBucket`:** en clientes hacia APIs con cuota por segundo y en middlewares de entrada de alta frecuencia.

## 7. Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
go run ./04-concurrency/concurrency-at-scale
go test -v -cover ./04-concurrency/concurrency-at-scale
```

Salida esperada:

```text
winner=replica-fast allow1=true allow2=true allow3=false
```

## 8. Relacionado y referencias bibliográficas

- **Prerrequisito:** [Composición avanzada de canales](../channel-composition/README.md).
- **Siguiente paso:** [Planificador de Go y `GOMAXPROCS`](../scheduler-runtime/README.md) y [API resiliente](../../13-resilience-scalability/resilient-api/README.md).
- **Libros de referencia ([catálogo](../../references/books.md)):**
  - **Libro 02 — *Concurrency in Go***: Cap. 07 (*Error propagation, Heartbeats, Replicated requests, Rate limiting, Healing unhealthy goroutines*).
  - **Libro 06 — *100 Go Mistakes***: Cap. 08 (*#64 Channel buffer sizing, #66 `errgroup` coordination*).
  - **Libro 07 — *Cloud Native Go***: Cap. 4 (*Throttle & stability patterns*).
