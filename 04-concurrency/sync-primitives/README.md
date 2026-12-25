# Primitivas `sync` avanzadas y `sync/atomic` (`sync-primitives`)

> 🌐 **Idioma / Language:** **Español** | [English](README.en.md)

## 1. Definición y por qué existe

Aunque los canales son la firma distintiva de Go, los paquetes estándar **`sync`** y **`sync/atomic`** ofrecen primitivas especializadas de memoria compartida que son más directas, legibles y eficientes cuando el problema no es transferir flujo de datos, sino **proteger estado interno, inicializar recursos perezosamente o difundir cambios de condición a múltiples observadores**.

## 2. Modelo mental y cómo funciona

En [main.go](main.go):
1. **`sync.RWMutex` (`FeatureTable`):** permite que $N$ lectores concurrentes avancen en paralelo bajo `RLock()`, serializando únicamente cuando entra un escritor (`Lock()`). Go prioriza escritores pendientes bloqueando nuevos `RLock()` para evitar que un flujo continuo de lectores provoque *starvation* al escritor.
2. **`sync.Once` (`LazyCatalog`):** garantiza que la función pasada a `once.Do(fn)` se ejecute **exactamente una vez**, haciendo que cualquier otra goroutine concurrente espere hasta que esa primera ejecución termine antes de leer `catalog.items`.
3. **`sync.Cond` (`ReadyGate`):** coordina goroutines que esperan a que un predicado booleano arbitrario sea verdadero. `cond.Wait()` libera atómicamente `gate.mu` y suspende la goroutine; al despertar la readquiere antes de retornar. `cond.Broadcast()` despierta a **todos** los consumidores en espera repetidamente (a diferencia de `close(ch)`, que es un evento irreversible de una sola vez).
4. **`sync/atomic` (`atomic.Int32` / `atomic.Uint64`):** ejecuta operaciones indivisibles a nivel de instrucciones de CPU sin bloqueo de mutex para contadores o flags individuales.

## 3. Casos de uso

- **`sync.RWMutex` (`FeatureTable`):** cachés en memoria de *feature flags*, certificados TLS activos, listas de control de acceso (ACL) o tablas de enrutamiento donde miles de peticiones por segundo leen en paralelo y solo un refresco periódico escribe.
- **`sync.Once` (`LazyCatalog`):** compilación diferida de plantillas HTML/expresiones regulares, carga única de claves públicas JWKS o apertura segura de un cliente compartido en el primer uso.
- **`sync.Cond` (`ReadyGate`):** buffers circulares productor-consumidor acotados, pools de conexiones que despiertan a un solicitante al liberarse un recurso (`Signal`) o pausas/reanudaciones globales de workers ante mantenimiento (`Broadcast`).
- **`sync/atomic`:** contadores de solicitudes/errores en middlewares de telemetría ([`observable-api`](../../14-observability/observable-api/README.md)) e interruptores booleanos de salud (`healthy`) consultados millones de veces sin contención de cerrojo.

## 4. Pensamiento arquitectónico: ¿Canales o `sync`?

Según **Libro 01 (Cap. 12)**, **Libro 02 (Cap. 03)** y **Libro 06 (#57)**:

| Necesidad de diseño | Primitiva recomendada |
|---|---|
| Transferir propiedad de un dato o repartir unidades de trabajo | Canal (`chan T`) |
| Coordinar etapas de un pipeline o cancelar operaciones con timeouts | Canal + `select` + `context.Context` |
| Proteger invariantes de los campos internos de un `struct` | `sync.Mutex` / `sync.RWMutex` |
| Contador o booleano simple de telemetría de alta frecuencia | `sync/atomic` (`atomic.Uint64`, `atomic.Bool`) |
| Señal única e irreversible de cierre/finalización hacia $N$ lectores | `close(doneChan)` |
| Señal repetible sobre condición mutable hacia 1 (`Signal`) o $N$ (`Broadcast`) lectores | `sync.Cond` |

## 5. Incorrecto vs Correcto (*Bad vs Good*)

```go
// INCORRECTO 1: usar `if` en lugar de `for` alrededor de cond.Wait()
// (vulnerable a despertares espurios o a que otra goroutine consuma el estado antes).
gate.mu.Lock()
if !gate.ready {
    gate.cond.Wait() // Al despertar, `gate.ready` podría haber cambiado de nuevo!
}
gate.mu.Unlock()

// INCORRECTO 2: copiar por valor un struct que contiene sync.Mutex, sync.Once o sync.Cond.

// CORRECTO: reevaluar siempre la condición en un bucle `for !gate.ready { gate.cond.Wait() }` y pasar punteros.
```

### Errores frecuentes
- Usar `sync.RWMutex` para secciones críticas diminutas con escrituras frecuentes: la contabilidad interna de lectores de `RWMutex` puede ser **más lenta** que un `sync.Mutex` simple si no predomina claramente la lectura concurrente.
- Llamar recursivamente a `RLock()` dentro de la misma goroutine: si un escritor llama `Lock()` entre el primer y el segundo `RLock()`, Go bloquea el segundo `RLock()` provocando un **deadlock inmediato**.

## 6. Cuándo usarlo / Cuándo evitarlo

- **Usar `sync.Once` (o `sync.OnceValue` / `sync.OnceValues`):** siempre en lugar de implementar *double-checked locking* manual propenso a errores de memoria.
- **Evitar `sync.Cond`:** si la señal ocurre una sola vez en toda la vida del objeto; cerrar un canal `chan struct{}` es más simple y se integra nativamente con `select` y `context.Done()`.

## 7. Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
go run ./04-concurrency/sync-primitives
go test -v -cover ./04-concurrency/sync-primitives
```

Salida esperada:

```text
fast-path=true loads=1 items=3
```

## 8. Relacionado y referencias bibliográficas

- **Prerrequisito:** [Contador sincronizado](../safe-counter/README.md) y [Modelo de memoria y patologías](../memory-model-hazards/README.md).
- **Siguiente paso:** [Pipelines CSP, Fan-out/Fan-in y Future](../csp-pipelines-fanout/README.md).
- **Libros de referencia ([catálogo](../../references/books.md)):**
  - **Libro 02 — *Concurrency in Go***: Cap. 03 (*Mutex, RWMutex, Cond, Once, Atomic operations*).
  - **Libro 01 — *Learning Go***: Cap. 12 (*Once, Mutexes, Atomic operations, Channels vs mutexes*).
  - **Libro 06 — *100 Go Mistakes***: Cap. 07 (*#57 Being puzzled about when to use channels or mutexes*) y Cap. 08 (*#67 Not using `sync.Cond` properly, #69 Copying a `sync` type*).
