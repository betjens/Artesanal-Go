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

- Cachés, tablas de configuración y almacenes en memoria accedidos desde cientos de goroutines HTTP simultáneas.
- Pipelines asíncronos por etapas, agregadores BFF con cancelación al primer error y peticiones replicadas (*hedging*) para recortar latencia de cola ($p_{99}$).
- Particionado sin contención ni *false sharing* para algoritmos intensivos en CPU ajustados a `GOMAXPROCS`.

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
