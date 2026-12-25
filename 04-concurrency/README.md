# 04 — Concurrencia (`04-concurrency`)

> 🌐 **Idioma / Language:** **Español** | [English](README.en.md)

## Objetivo pedagógico

Diseñar código concurrente seguro, acotado, componible y cancelable en Go dominando tanto la sincronización por memoria compartida (`sync.Mutex`, `RWMutex`, `Once`, `Cond`, `sync/atomic` y modelo de memoria) como la composición estilo CSP (pipelines, confinamiento, `fan-out`/`fan-in`, `Future`, `or`, `orDone`, `tee`, `bridge`), los patrones de resiliencia concurrente a escala (grupos de error, *heartbeats*, *hedging*, *token bucket*) y el planificador M:P:G del runtime.

## Conceptos y orden recomendado

| Orden | Concepto | Nivel | Estado |
|---|---|---|---|
| 1 | [Contador sincronizado (`safe-counter`)](safe-counter/README.md) | Fundamentos | Implementado y probado |
| 2 | [Modelo de memoria y patologías (`memory-model-hazards`)](memory-model-hazards/README.md) | Fundamentos / Profundización | Implementado y probado |
| 3 | [Primitivas `sync` avanzadas y `atomic` (`sync-primitives`)](sync-primitives/README.md) | Profundización | Implementado y probado |
| 4 | [Worker pool y cancelación (`worker-pool`)](worker-pool/README.md) | Profundización | Implementado y probado |
| 5 | [Pipelines CSP, Confinement, Fan-out/Fan-in y Future (`csp-pipelines-fanout`)](csp-pipelines-fanout/README.md) | Profundización | Implementado y probado |
| 6 | [Composición avanzada de canales: `or`, `orDone`, `tee` y `bridge` (`channel-composition`)](channel-composition/README.md) | Avanzado | Implementado y probado |
| 7 | [Concurrencia a escala: TaskGroup, Heartbeats, Hedging y Token Bucket (`concurrency-at-scale`)](concurrency-at-scale/README.md) | Avanzado | Implementado y probado |
| 8 | [Planificador de Go (M:P:G), Work Stealing y `GOMAXPROCS` (`scheduler-runtime`)](scheduler-runtime/README.md) | Avanzado | Implementado y probado |

## Prerrequisitos

- [02 — Estructuras de datos y memoria](../02-data-structures-memory/README.md) y [03 — Tipos, funciones y errores](../03-types-functions-errors/README.md).

## Casos de uso

- **Contadores y estado compartido (`safe-counter`):** métricas en memoria, sesiones activas, limitadores por IP y particiones clave-valor consultadas por cientos de goroutines HTTP simultáneas.
- **Coordinación multi-recurso sin bloqueos (`memory-model-hazards`):** transferencias atómicas entre dos cuentas o *shards* en memoria (orden total de cerrojos), resolución asimétrica de colisiones (*livelock*) y colas justas contra inanición (*starvation*).
- **Configuración en caliente e inicialización perezosa (`sync-primitives`):** tablas de *feature flags* y rutas leídas masivamente (`RWMutex`), carga única de plantillas o certificados (`Once`), barreras reutilizables (`Cond`) y telemetría sin cerrojos (`atomic`).
- **Ingesta y despacho con límite de recursos (`worker-pool`):** envío de correos, webhooks o redimensionado de imágenes acotando el número de conexiones simultáneas hacia bases de datos o APIs externas con cancelación limpia por `context.Context`.
- **Transformación por etapas y agregación paralela (`csp-pipelines-fanout`):** pipelines ETL en memoria con confinamiento léxico, *fan-out/fan-in* sobre etapas costosas y consultas paralelas independientes en un endpoint BFF mediante `Future` (`Async`/`Await`).
- **Enrutamiento y bifurcación de flujos de eventos (`channel-composition`):** cancelación compuesta ante múltiples señales (`or`), lectura cancelable limpia (`orDone`), duplicación de un stream hacia almacenamiento y auditoría (`tee`) y aplanado de páginas asíncronas (`bridge`).
- **Microservicios de baja latencia de cola (`concurrency-at-scale`):** cancelación *fail-fast* de subtareas hermanas al primer fallo (`TaskGroup`), monitoreo de workers largos (*heartbeats*), peticiones replicadas contra réplicas lentas (*hedging* $p_{99}$) y control de ráfagas (*Token Bucket*).
- **Cómputo intensivo en CPU y ajuste en contenedores (`scheduler-runtime`):** agregaciones numéricas particionadas en `GOMAXPROCS` bloques sin *false sharing* y dimensionamiento correcto de `GOMAXPROCS` frente a cuotas de CPU en Kubernetes.

## Condiciones de carrera (*Race Conditions*) y sus tipos

En ingeniería concurrente es fundamental distinguir entre una **carrera de datos (*Data Race*)** y una **condición de carrera lógica (*Race Condition*)**:
- **Data Race (nivel memoria):** ocurre cuando dos o más goroutines acceden simultáneamente a la misma dirección de memoria, al menos una escribe y no media ninguna operación de sincronización (*happens-before*). Es comportamiento indefinido o inseguro.
- **Race Condition (nivel semántico/negocio):** ocurre cuando la corrección del resultado depende del orden o temporización no determinista en que se intercalan las operaciones. **Un programa puede tener `0` *data races* en `go test -race` y aun así sufrir graves *race conditions* lógicas.**

### Taxonomía práctica de Race Conditions en Go y Backend

| Tipo de condición de carrera | ¿La detecta `go test -race`? | Mecánica y síntoma real en producción | Solución idiomática en Go |
|---|---|---|---|
| **1. Data Race escalar (*Read-Modify-Write*)** | **Sí** (si esa ruta se ejecuta en el test) | Dos goroutines ejecutan `counter++` o actualizan un flag `bool` sin sincronización; se pierden incrementos o un bucle nunca observa el cambio de estado por registros/caché de CPU. | `sync/atomic` (`atomic.Int64`, `atomic.Bool`) para valores aislados, o `sync.Mutex` si forma parte de una invariante multi-campo ([`safe-counter`](safe-counter/README.md)). |
| **2. Data Race estructural (*Torn Reads / Map Crash*)** | **Sí** | Lectura/escritura concurrente sobre un `map` aborta todo el proceso con `fatal error: concurrent map read and map write` (no recuperable con `recover`). Sobre `slice` (`ptr,len,cap`), `string` o `interface` (`itab,data`) produce cabeceras desgarradas (*torn headers*) y corrupción de memoria. | Encapsular el `map` o `slice` detrás de `sync.Mutex` / `sync.RWMutex`, o confinarlo a una única goroutine propietaria ([`csp-pipelines-fanout`](csp-pipelines-fanout/README.md)). |
| **3. Carrera lógica *Check-Then-Act* / TOCTOU (*Time-of-Check to Time-of-Use*)** | **No** (cada paso individual usa su propio `Lock/Unlock`) | Goroutine A y B llaman `if store.GetBalance(id) >= 100` (ambas ven `100`) y luego ambas llaman `store.Withdraw(id, 100)`, dejando saldo `-100` (doble gasto, sobrerreserva de stock o doble canje de un token). | Unificar validación y mutación dentro de **una sola operación atómica bajo el mismo cerrojo** (ej. `Consume` de un paso en [`token-activation-reset`](../12-security/token-activation-reset/README.md)). |
| **4. Violación de orden (*Order Violation*)** | **Parcial** (solo si coincide acceso a memoria sin barrera) | Un consumidor lee un recurso asumiendo que una goroutine de arranque ya terminó de inicializarlo (sin esperar confirmación); provoca `nil pointer dereference` esporádicos bajo carga alta o distinto `GOMAXPROCS`. | Establecer bordes explícitos *happens-before*: `sync.Once`, `WaitGroup.Wait()` o cierre/recepción de un canal `ready` ([`sync-primitives`](sync-primitives/README.md)). |
| **5. Carrera de ciclo de vida, canales y cancelación** | **A veces** (`WaitGroup` / cierre concurrente) | Llamar `wg.Add(1)` dentro de la goroutine hija después de `wg.Wait()`, cerrar un canal desde varios workers (`panic: send on closed channel`) o vencer un timeout mientras el productor intenta enviar en un canal sin buffer (fuga permanente de goroutine). | Usar `wg.Go(...)` (Go 1.25+), un único propietario que cierra el canal tras `wg.Wait()`, `select` con `<-ctx.Done()` al enviar y canales de capacidad `1`/`N` en `Future` y *hedging* ([`worker-pool`](worker-pool/README.md), [`concurrency-at-scale`](concurrency-at-scale/README.md)). |
| **6. Carrera distribuida entre procesos o transacciones** | **No** (ocurre entre llamadas HTTP o nodos distintos) | Dos peticiones HTTP leen la versión `1` de un recurso y guardan cambios pisándose (*Lost Update*), toman decisiones incompatibles sobre instantáneas (*Write Skew*) o un líder pausado por GC escribe tarde (*split-brain*). | *Optimistic Concurrency Control* (`expected_version` → `409 Conflict` en [`notes-api`](../11-web-development/notes-api/README.md)), aislamiento SSI ([`mvcc-isolation-anomalies`](../08-data-systems/mvcc-isolation-anomalies/README.md)) y *Fencing Tokens* ([`logical-clocks-leases`](../09-distributed-systems/logical-clocks-leases/README.md)). |

> **Regla operativa sobre `-race`:** el detector de carreras instrumenta accesos reales observados durante la ejecución (con coste aproximado de `2×–10×` CPU y `5×–10×` RAM, por lo que se ejecuta en pruebas/CI y pruebas de carga, no en todos los binarios productivos). Si una rama concurrente no es ejercitada por ningún test, `-race` no podrá reportarla: combina siempre `go test -race` con pruebas concurrentes deterministas y revisión de invariantes de cerrojos.

## Pensamiento de arquitectura

Toda goroutine debe tener un **propietario claro, una condición de terminación garantizada y un presupuesto de memoria/concurrencia**:
1. Usa primitivas `sync` cuando la responsabilidad sea proteger invariantes internas de un struct o coordinar señales de estado repetibles.
2. Usa canales, confinamiento léxico y `context.Context` cuando necesites transferir propiedad de flujos de datos o acoplar etapas cancelables sin cerrojos compartidos.
3. Dimensiona buffers deliberadamente (p. ej. capacidad `1` en `Future` o `N` en `HedgedRequest`) para que ninguna goroutine quede bloqueada si el consumidor se retira antes.

## Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
go test -v -cover ./04-concurrency/...
```

*(En entornos con `CGO_ENABLED=1` y compilador C —como el pipeline [CI](../.github/workflows/ci.yml)— se ejecuta `go test -race -cover ./04-concurrency/...`).*

## Dependencias externas y fakes

- **Dependencias externas:** Ninguna (100 % biblioteca estándar).
- **Determinismo:** Ninguna prueba de las 8 unidades utiliza `time.Sleep`; la coordinación temporal o de concurrencia se verifica con canales, `WaitGroup`, barreras y relojes explícitos (`AllowAt(now)`).

## Secciones relacionadas y referencias

- Aplicado en: [Background Email Worker](../projects/background-email-worker/README.md), [Cloud Native KV](../projects/cloud-native-kv/README.md), [06 — Rendimiento](../06-performance/README.md) y [13 — Resiliencia y escalabilidad](../13-resilience-scalability/README.md).
- **Bibliografía:** [Libro 02 — *Concurrency in Go*](../references/books.md) (Cap. 01–08 completo); [Libro 01 — *Learning Go*](../references/books.md) (Cap. 12 y 14); [Libro 04 — *Efficient Go*](../references/books.md) (Cap. 03); [Libro 06 — *100 Go Mistakes*](../references/books.md) (Cap. 07, 08, 10 y 11); [Libro 07 — *Cloud Native Go*](../references/books.md) (Cap. 4).
