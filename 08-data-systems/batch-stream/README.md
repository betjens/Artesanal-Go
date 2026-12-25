# Procesamiento batch y stream (`batch-stream`)

> 🌐 **Idioma / Language:** **Español** | [English](README.en.md)

## 1. Definición y por qué existe

Los sistemas de datos derivan estados agregados (contadores, vistas materializadas, métricas, saldos) a partir de secuencias de eventos mediante dos paradigmas complementarios:
- **Procesamiento Batch:** opera sobre un conjunto de datos **acotado (*bounded*)** y conocido de antemano, optimizando throughput total a cambio de mayor latencia hasta completar el lote.
- **Procesamiento Stream:** opera sobre un flujo **no acotado (*unbounded*)** de eventos a medida que ocurren, reduciendo la latencia de reacción a milisegundos o segundos.

## 2. Modelo mental y cómo funciona

En [main.go](main.go):
- Un `Event{Key, Delta}` representa un hecho inmutable.
- `processBatch(events []Event)` recorre el slice completo en una sola pasada síncrona.
- `streamEvents` publica los eventos por un canal `<-chan Event` desde una goroutine productora y lo cierra (`defer close(stream)`) al concluir; `processStream` consume incrementalmente con `for event := range events`.
- **Determinismo del estado derivado:** ante la misma secuencia ordenada de eventos deterministas, ambos motores convergen exactamente al mismo estado final (`orders: batch=5 stream=5`).

## 3. Casos de uso

- **Procesamiento Batch sobre conjuntos acotados (`processBatch`):** conciliaciones bancarias y cierres contables nocturnos, recálculo histórico tras corregir una regla de comisiones y reconstrucción completa de índices de búsqueda desde el log de eventos.
- **Procesamiento Stream continuo (`<-chan Event` con cierre del productor):** paneles operativos de ventas en vivo, contadores de velocidad antifraude y actualización incremental de proyecciones CQRS con latencia de milisegundos.
- **Verificación cruzada de convergencia (Batch == Stream):** auditorías automatizadas que comparan periódicamente el saldo acumulado por consumidores en *streaming* contra una pasada *batch* determinista sobre el mismo rango de eventos para detectar desviaciones.

## 4. Pensamiento arquitectónico, límites y trade-offs

- **Semántica de entrega y la falacia de *exactly-once*:** en un canal Go en memoria cada evento llega una sola vez mientras el proceso viva. En un sistema distribuido con red y fallos de nodos, los brokers reintentan entregas (*at-least-once*); lograr **efectos equivalentes a exactamente una vez (*effectively-once*)** exige operaciones idempotentes o deduplicación transaccional por identificador de evento (ver [API resiliente](../../13-resilience-scalability/resilient-api/README.md)).
- **Límites del ejemplo:** todo el estado vive en un `map` en RAM sin *checkpointing*, particionado por clave ni gestión de eventos tardíos (*event time* vs *processing time*, programado para el Hito 5).

## 5. Incorrecto vs Correcto (*Bad vs Good*)

```go
// INCORRECTO: productor de stream que olvida cerrar el canal bloquea para siempre al consumidor `range`.
func streamBad(events []Event) <-chan Event {
    ch := make(chan Event)
    go func() {
        for _, e := range events {
            ch <- e
        }
        // Falta close(ch): `for e := range ch` provocará deadlock o goroutine leak.
    }()
    return ch
}

// CORRECTO: el productor propietario garantiza `defer close(stream)` al salir.
go func() {
    defer close(stream)
    for _, event := range events {
        stream <- event
    }
}()
```

### Errores frecuentes
- Aplicar mutaciones no idempotentes (`state[k] += delta`) ante reintentos de red sin registrar qué `EventID` u `offset` ya fue procesado.
- No acotar memoria ni aplicar backpressure cuando el productor genera eventos más rápido que el consumidor.

## 6. Cuándo usarlo / Cuándo evitarlo

- **Usar Batch:** cuando los datos llegan en ventanas periódicas o necesitas reprocesar todo el historial con máxima simplicidad operativa.
- **Usar Stream:** cuando el negocio requiere visibilidad o acción continua de baja latencia sobre eventos entrantes.

## 7. Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
go run ./08-data-systems/batch-stream
go test -v -cover ./08-data-systems/batch-stream
```

Salida esperada:

```text
orders: batch=5 stream=5
```

## 8. Relacionado y referencias bibliográficas

- **Prerrequisito:** [Worker pool y cancelación](../../04-concurrency/worker-pool/README.md) y [Log JSON append-only](../../07-data-models-storage/append-log/README.md).
- **Siguiente paso:** [Particionado y replicación](../partition-replication/README.md).
- **Libros de referencia ([catálogo](../../references/books.md)):**
  - **Libro 05 — *Designing Data-Intensive Applications***: Cap. 11 (*Batch Processing*), Cap. 12 (*Stream Processing*) y Cap. 13 (*Batch vs stream processing, Derived state, End-to-end correctness*).
  - **Libro 02 — *Concurrency in Go***: Cap. 04 y Cap. 05 (*Generators & Pipelines*).
