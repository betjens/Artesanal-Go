# Optimización "Three Rs": Streaming, Reutilización y `sync.Pool` (`three-rs-optimization`)

> 🌐 **Idioma / Language:** **Español** | [English](README.en.md)

## 1. Definición y por qué existe

En servicios Go intensivos en datos, la presión sobre el asignador de memoria y el Garbage Collector suele dominar la latencia y el consumo de RAM. **Libro 04 (*Efficient Go*, Cap. 09 y 10)** sistematiza la optimización de recursos mediante el método de las **Tres Erres (*Three Rs*)**:
1. **Reduce (Reducir trabajo y asignaciones):** procesar en *streaming* sobre `[]byte` evitando cargar archivos enteros y evitando conversiones innecesarias `[]byte -> string`.
2. **Reuse (Reutilizar memoria local):** pasar o conservar un buffer de trabajo (`scratchBuf[:0]`) entre iteraciones de un mismo flujo.
3. **Recycle (Reciclar entre solicitudes concurrentes con `sync.Pool`):** amortizar objetos temporales de corta vida cuando no pertenecen a un único bucle local.

## 2. Modelo mental y cómo funciona

En [main.go](main.go) y [main_test.go](main_test.go):
- **Baseline (`SummarizeLogsNaive`):** llama `io.ReadAll`, convierte todo el lote a `string`, aloja un slice con `strings.Split` y un slice nuevo por cada línea con `strings.Fields`. En un lote de 200 líneas realiza **211 asignaciones en el heap (`33,280 B/op`)**.
- **Reduce + Reuse (`SummarizeLogsStreaming`):** lee incrementalmente con `bufio.Scanner` apoyado en un `scratchBuf` preasignado e inspecciona `scanner.Bytes()` directamente (parseando código HTTP y bytes en ASCII sin convertir a `string`). Realiza **`0 allocs/op` (`0 B/op`)** con equivalencia funcional idéntica verificada por tests.
- **Recycle (`SummaryFormatter` con `sync.Pool`):** obtiene un `*bytes.Buffer` temporal con `pool.Get()`, lo limpia obligatoriamente con `buf.Reset()`, escribe usando `strconv.AppendInt` sobre un array local `[20]byte` en pila, copia el resultado final desacoplado y devuelve el buffer al pool **solo si `buf.Cap() <= 16 KiB`**.

## Casos de uso

- **Reduce (streaming sobre `[]byte` sin `io.ReadAll` ni conversiones a `string`):** agentes recolectores de logs, pipelines ETL de CSV/NDJSON y validadores de cargas multiparte que procesan flujos de varios gigabytes con consumo constante de RAM y `0 allocs/op` por registro.
- **Reuse (buffer `scratchBuf[:0]` reutilizado por flujo):** bucles consumidores de larga duración (lectores de particiones Kafka, sockets TCP o escáneres de WAL) que reciclan el mismo bloque de memoria local entre millones de mensajes consecutivos.
- **Recycle (`sync.Pool` con `Reset()` y tope de capacidad):** serializadores JSON en handlers HTTP de alta concurrencia, middlewares de compresión `gzip` y motores de renderizado de plantillas que amortizan `*bytes.Buffer` temporales descartando buffers atípicos (`> 16 KiB`) para evitar fugas por retención en el pool.
- **Comparación diferencial de perfiles (`pprof -diff_base`):** validación cuantitativa antes/después en revisiones de ingeniería para demostrar cuánto volumen de asignaciones (`-alloc_space`) elimina realmente una optimización en rutas calientes.

## 3. Reglas críticas de `sync.Pool`

> **Advertencia fundamental:** `sync.Pool` **NO es una caché persistente, NO es un pool de conexiones y NO ofrece ninguna garantía de reutilización**.

1. **El Garbage Collector vacía `sync.Pool` automáticamente:** los elementos almacenados en un `sync.Pool` pueden ser eliminados por el runtime en cualquier ciclo de GC sin notificación previa (demostrado en `TestSummaryFormatterSurvivesGarbageCollection` forzando `runtime.GC()`). Nunca guardes estado único ni conexiones con cierre obligatorio (sockets, archivos, transacciones) en un `sync.Pool`.
2. **Limpia siempre antes de usar (`buf.Reset()`):** nunca asumas que el objeto devuelto por `Get()` está vacío, ni leas el buffer después de haber llamado `Put(buf)` (*use-after-put data race*).
3. **Descarta buffers gigantes (`buf.Cap() <= maxPooledBufferCap`):** si una petición excepcional de 50 MiB hace crecer un `bytes.Buffer` y lo devuelves al pool sin límite, esos 50 MiB quedarán retenidos en RAM durante peticiones pequeñas posteriores (*pool pinning leak*).

## 4. Flujo de comparación de perfiles Antes vs Después (`pprof -base`)

Antes y después de aplicar las *Three Rs*, captura perfiles separados y compáralos con `-diff_base` (o `-base`):

```powershell
# 1. Capturar perfil de asignaciones del Baseline
go test -run '^$' -bench 'BenchmarkLogSummarization/baseline-naive' -memprofile base_mem.prof ./06-performance/three-rs-optimization

# 2. Capturar perfil de asignaciones de la versión optimizada
go test -run '^$' -bench 'BenchmarkLogSummarization/optimized-streaming-reuse' -memprofile opt_mem.prof ./06-performance/three-rs-optimization

# 3. Comparar el delta de memoria asignada entre ambos perfiles
go tool pprof -alloc_space -diff_base base_mem.prof -top opt_mem.prof
```

## 5. Evidencia empírica medida

Entorno: `go1.27.5 windows/amd64`, CPU `AMD Ryzen 9 5900HX` (lote de 200 líneas de access log):

| Experimento | Variante | Tiempo medido | Memoria / op | Asignaciones / op | Mejora observada |
|---|---|---|---|---|---|
| `LogSummarization` | `baseline-naive` | `19,542 ns/op` | `33,280 B/op` | `211 allocs/op` | Línea base |
| `LogSummarization` | `optimized-streaming-reuse` | `7,897 ns/op` | **`0 B/op`** | **`0 allocs/op`** | **2.47× más rápido y -100 % allocs** |
| `SummaryFormatterPool` | `fresh-fmt-sprintf` | `136.2 ns/op` | `72 B/op` | `4 allocs/op` | Línea base de formateo |
| `SummaryFormatterPool` | `pooled-buffer-recycle` | `92.7 ns/op` | `48 B/op` | `1 allocs/op` | **1.47× más rápido** (solo aloja el slice devuelto) |

*(Trade-off documentado: `SummarizeLogsStreaming` requiere ~55 líneas de escaneo manual de tokens ASCII frente a ~25 líneas de `strings.Fields`; esa complejidad extra solo se justifica en rutas calientes donde el perfil de heap demuestra presión real).*

## 6. Cuándo usarlo / Cuándo evitarlo

- **Usar *Streaming + Reuse*:** al procesar archivos, cuerpos HTTP grandes o líneas de telemetría de alto caudal.
- **Usar `sync.Pool`:** solo para buffers temporales homogéneos de alta frecuencia concurrente tras confirmar con `pprof -alloc_space` que esas asignaciones son dominantes.
- **Evitar `sync.Pool`:** para objetos con ciclo de vida determinista (conexiones SQL/TCP) o structs pequeños que el compilador ya aloja en la pila.

## 7. Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
go run ./06-performance/three-rs-optimization
go test -v -cover ./06-performance/three-rs-optimization
go test -run '^$' -bench . -benchmem ./06-performance/three-rs-optimization
```

Salida esperada de `go run`:

```text
summary={"requests":3,"errors":1,"bytes":592}
```

## 8. Relacionado y referencias bibliográficas

- **Prerrequisito:** [Metodología y trampas de Benchmarks](../benchmark-pitfalls/README.md).
- **Siguiente paso:** [Layout en memoria: AoS vs SoA y False Sharing](../memory-layout-alignment/README.md).
- **Libros de referencia ([catálogo](../../references/books.md)):**
  - **Libro 04 — *Efficient Go***: Cap. 08 (*Profile comparison*), Cap. 09 (*Streaming, byte manipulation & scanner optimization*) y Cap. 10 (*Three Rs optimization method: Reduce, Reuse, Recycle, `sync.Pool`*).
  - **Libro 06 — *100 Go Mistakes***: Cap. 11 (*#95–#97 Allocation reduction & `sync.Pool` caveats*).
