# 04 — Concurrencia (`04-concurrency`)

## Objetivo pedagógico

Diseñar código concurrente seguro, acotado y cancelable en Go combinando sincronización por memoria compartida (`sync.Mutex`, `sync.WaitGroup`) y paso de mensajes estilo CSP (goroutines, canales y `context.Context`).

## Conceptos y orden recomendado

| Orden | Concepto | Nivel | Estado |
|---|---|---|---|
| 1 | [Contador sincronizado](safe-counter/README.md) | Fundamentos | Implementado y probado |
| 2 | [Worker pool y cancelación](worker-pool/README.md) | Profundización | Implementado y probado |
| 3 | Modelo de memoria, primitivas `sync` adicionales, pipelines CSP (`fan-in`/`out`, `or`, `tee`) y concurrencia a escala (heartbeats, rate limit, scheduler) | Avanzado | Planificado (Hito 3) |

## Prerrequisitos

- [02 — Estructuras de datos y memoria](../02-data-structures-memory/README.md) y [03 — Tipos, funciones y errores](../03-types-functions-errors/README.md).

## Casos de uso

- Contadores, cachés y almacenes en memoria accedidos desde múltiples handlers HTTP concurrentes.
- Procesamiento en segundo plano con concurrencia acotada, backpressure y apagado limpio cuando el cliente o el proceso cancelan la operación.

## Pensamiento de arquitectura

Toda goroutine debe tener un **propietario claro, una condición de terminación garantizada y un presupuesto de memoria/concurrencia**. Usa `sync.Mutex` cuando la responsabilidad sea proteger invariantes internas de un struct; usa canales y `context.Context` cuando necesites transferir propiedad de datos, coordinar etapas de un pipeline o propagar cancelación entre límites de subsistemas. Nunca lances goroutines ilimitadas por petición entrante sin control de backpressure.

## Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
go run ./04-concurrency/safe-counter
go run ./04-concurrency/worker-pool
go test -cover ./04-concurrency/...
```

*(En entornos con `CGO_ENABLED=1` y compilador C —como el pipeline [CI](../.github/workflows/ci.yml)— ejecuta `go test -race ./04-concurrency/...`).*

## Dependencias externas y fakes

- **Dependencias externas:** Ninguna.
- **Fakes requeridos:** No aplica; las pruebas coordinan goroutines de forma determinista con canales y `context`, sin `time.Sleep`.

## Secciones relacionadas y referencias

- Aplicado en: [Background Email Worker](../projects/background-email-worker/README.md), [Cloud Native KV](../projects/cloud-native-kv/README.md) y [13 — Resiliencia y escalabilidad](../13-resilience-scalability/README.md).
- **Bibliografía:** [Libro 02 — *Concurrency in Go*](../references/books.md) (Cap. 01–08); [Libro 01 — *Learning Go*](../references/books.md) (Cap. 12 y 14); [Libro 06 — *100 Go Mistakes*](../references/books.md) (Cap. 07 y 08); [Libro 07 — *Cloud Native Go*](../references/books.md) (Cap. 4).
