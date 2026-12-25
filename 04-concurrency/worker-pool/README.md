# Worker pool y cancelación (`worker-pool`)

> 🌐 **Idioma / Language:** **Español** | [English](README.en.md)

## 1. Definición y por qué existe

Aunque las goroutines son ligeras (~2 KB de pila inicial), lanzar una goroutine sin límite por cada tarea entrante puede agotar memoria, descriptores de archivo o conexiones hacia una base de datos aguas abajo. Un **worker pool** acota el grado máximo de concurrencia mediante un conjunto fijo de goroutines que consumen trabajos de un canal de entrada, publican resultados en un canal de salida y responden inmediatamente a señales de cancelación vía **`context.Context`**.

## 2. Modelo mental y cómo funciona

En [main.go](main.go), `workerPool(ctx, workerCount, jobs)`:
1. **Direccionalidad en tipos:** recibe `jobs <-chan int` (solo lectura) y devuelve `<-chan int` (solo lectura para el consumidor), haciendo que el compilador impida que el consumidor cierre el canal de salida por error.
2. **Doble guarda de cancelación (`select`):** cada worker verifica `<-ctx.Done()` tanto al **esperar un trabajo** como al **intentar enviar el resultado** (`results <- job * 2`). Sin el segundo `select`, si el consumidor aborta y deja de leer `results`, los workers quedarían bloqueados eternamente al enviar (*goroutine leak*).
3. **Cierre coordinado de salida:** una goroutine coordinadora espera `workers.Wait()` y ejecuta `close(results)` una única vez cuando todos los workers han salido.
4. **Runtime y `GOMAXPROCS`:** el planificador M:P:G de Go multiplexa las goroutines sobre hilos del sistema operativo; `GOMAXPROCS` limita cuántos procesadores lógicos ejecutan código Go en paralelo, no cuántas goroutines pueden coexistir esperando E/S.

## 3. Casos de uso

- **Despacho asíncrono con concurrencia acotada (`workerCount` fijo):** envío de correos transaccionales, notificaciones push o webhooks (implementado en [Background Email Worker](../../projects/background-email-worker/README.md)) sin saturar el servidor SMTP ni agotar descriptores TCP.
- **Protección de bases de datos y APIs con cuota (*Backpressure* por canal):** procesos de migración o enriquecimiento masivo de registros donde limitar a p. ej. 8 workers evita agotar el pool de conexiones SQL o disparar `429 Too Many Requests` en un proveedor externo.
- **Cancelación inmediata de lotes en vuelo (`context.Context` en lectura y envío):** abortar limpiamente decenas de tareas pendientes cuando el cliente HTTP cierra la conexión, vence el SLA global o se recibe `SIGTERM` durante un despliegue.

## 4. Pensamiento arquitectónico y trade-offs

- **Propiedad del canal:** quien escribe en un canal es el único responsable de cerrarlo (`main` cierra `jobs`; el pool cierra `results`).
- **Backpressure:** usar canales sin buffer o con buffer acotado frena naturalmente al productor cuando los workers están saturados, haciendo explícita la presión de carga en lugar de acumular memoria sin control hasta un OOM (*Out Of Memory*).
- **Trade-off:** añade complejidad de coordinación; si el trabajo es puramente en memoria y muy breve, la sincronización del canal puede costar más que procesarlo secuencialmente (ver [06 — Rendimiento](../../06-performance/README.md)).

## 5. Incorrecto vs Correcto (*Bad vs Good*)

```go
// INCORRECTO: enviar al canal de salida sin escuchar ctx.Done() provoca fuga de goroutines
// cuando el consumidor deja de leer tras el primer error.
for job := range jobs {
    results <- process(job) // Bloqueo permanente si nadie lee results.
}

// CORRECTO: respetar ctx.Done() también en la operación de envío.
select {
case results <- process(job):
case <-ctx.Done():
    return
}
```

### Errores frecuentes
- Olvidar `close(jobs)` cuando el productor termina, dejando a los workers esperando indefinidamente.
- Cerrar `results` desde uno de los workers mientras otro worker aún intenta escribir (provoca `panic: send on closed channel`).

## 6. Cuándo usarlo / Cuándo evitarlo

- **Usarlo:** cuando necesitas limitar concurrencia hacia recursos finitos (CPU, BD, APIs externas) y cancelar en bloque trabajos en vuelo.
- **Evitarlo:** cuando un bucle secuencial ya cumple el presupuesto de latencia o cuando una única operación síncrona por solicitud HTTP (ya gestionada por el servidor `net/http`) es suficiente.

## 7. Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
go run ./04-concurrency/worker-pool
go test -v ./04-concurrency/worker-pool
```

*(Verificado también sin sleeps arbitrarios y con `-race` en [CI](../../.github/workflows/ci.yml)).*

Salida esperada:

```text
jobs: 4 result-sum: 20
```

*(El orden individual de procesamiento entre workers es no determinista, pero la cardinalidad y suma total son invariantes).*

## 8. Relacionado y referencias bibliográficas

- **Prerrequisito:** [Contador sincronizado](../safe-counter/README.md).
- **Siguiente paso:** [Procesamiento batch y stream](../../08-data-systems/batch-stream/README.md) y [Background Email Worker](../../projects/background-email-worker/README.md).
- **Libros de referencia ([catálogo](../../references/books.md)):**
  - **Libro 02 — *Concurrency in Go***: Cap. 04 (*Channels & Select*), Cap. 05 (*Goroutine leak prevention, Pipelines, Fan-out*), Cap. 06 (*Context & Lifecycle*) y Cap. 08 (*Go scheduler*).
  - **Libro 01 — *Learning Go***: Cap. 12 (*Concurrency*) y Cap. 14 (*Context*).
  - **Libro 06 — *100 Go Mistakes***: Cap. 08 (*Goroutine lifecycle & termination*).
