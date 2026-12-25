# Metodología y trampas de Benchmarks (`benchmark-pitfalls`)

> 🌐 **Idioma / Language:** **Español** | [English](README.en.md)

## 1. Definición y por qué existe

Un benchmark mal escrito es peor que no tener ningún benchmark: induce a tomar decisiones arquitectónicas complejas basándose en números falsos. Según **Libro 04 (*Efficient Go*, Cap. 06 y 07)** y **Libro 06 (*100 Go Mistakes*, Cap. 10)**, antes de optimizar es imprescindible distinguir niveles de evaluación y evitar las trampas clásicas de medición en Go.

## 2. Niveles de evaluación y modelo mental

1. **Jerarquía de pruebas de rendimiento (*Efficient Go Cap. 07*):**
   - **Microbenchmarks (`testing.B`):** miden una función o algoritmo aislado en nanosegundos/microsegundos para comparar asignaciones y CPU; no capturan red, contención real de sistema operativo ni latencia percibida por el usuario.
   - **Macrobenchmarks:** ejercitan varios componentes integrados en proceso (p. ej. handler HTTP + serializador + almacén fake/local).
   - **Benchmarks End-to-End:** evalúan el servicio desplegado bajo tráfico realista en un entorno equivalente a producción.
2. **Trampas reproducibles en [main_test.go](main_test.go):**
   - **Incluir el coste de preparación (`BenchmarkSetupIncludedBad`):** generar `dataset` dentro del bucle `for i := 0; i < b.N` suma el coste del generador pseudoaleatorio al de la función medida.
   - **Mutación *in-place* de la entrada (`BenchmarkInPlaceMutationBad`):** llamar `sort.Ints(dataset)` sobre el mismo slice compartido ordena los datos en la iteración `0` y en las restantes `b.N - 1` iteraciones **mide cuánto tarda `sort.Ints` sobre un slice ya ordenado** (produciendo un resultado falsamente 5× más rápido).
   - **Diseño controlado (`BenchmarkFilterAndSortControlled`):** genera datos deterministas (`MakeDeterministicDataset`), llama `b.ResetTimer()` una sola vez fuera del bucle, clona antes de ordenar, parametriza tamaños con sub-benchmarks (`size=64`, `256`, `1024`) y asigna el resultado a `benchmarkSink`.

## 3. Casos de uso

- **Aislamiento de fixtures pesados (`b.ResetTimer`):** medición exacta de motores de validación criptográfica, compiladores de plantillas o planificadores de consultas sin contaminar el tiempo por operación con la generación inicial de datos de prueba.
- **Protección contra mutación *in-place* del insumo:** evaluación honesta de rutinas de ordenamiento, compactación de buffers o particionado clonando los datos de entrada para no medir erróneamente el coste sobre un slice ya ordenado tras la primera iteración.
- **Curvas de escalabilidad multi-tamaño (`b.Run("size=...")`):** determinación empírica del punto de cruce donde un índice hash supera a una búsqueda lineal en slices pequeños (p. ej. cabeceras HTTP de 16 entradas frente a lotes de 10 000 registros).
- **Puertas contra regresiones en CI (`benchmarkSink` + `-count`):** prevención de eliminación de código muerto por el compilador en funciones puras y comparación estadísticamente estable de `B/op` y `allocs/op` entre versiones de una biblioteca crítica.

## 4. Pensamiento arquitectónico y trade-offs

- **Efecto observador y `StopTimer`/`StartTimer`:** llamar `b.StopTimer()` y `b.StartTimer()` *dentro* de cada vuelta de un microbenchmark rápido de pocos cientos de nanosegundos introduce más sobrecarga y varianza de reloj que la propia función medida. Prefiere pregenerar un lote inmutable fuera del bucle y usar `b.ResetTimer()` una única vez.
- **Requisitos primero (*TFBO*):** define siempre objetivos concretos de latencia o memoria antes de complicar un algoritmo legible.

## 5. Incorrecto vs Correcto (*Bad vs Good*)

```go
// INCORRECTO: mutar el slice de entrada en cada iteración del bucle b.N.
dataset := MakeDeterministicDataset(256)
b.ResetTimer()
for i := 0; i < b.N; i++ {
    sort.Ints(dataset) // Iteraciones 1..b.N-1 reciben un slice ya ordenado!
}

// CORRECTO: preservar inmutabilidad del insumo, aislar setup con b.ResetTimer() y anclar sink.
dataset := MakeDeterministicDataset(256)
b.ReportAllocs()
b.ResetTimer()
var local []int
for i := 0; i < b.N; i++ {
    local = FilterAndSortPositive(dataset)
}
benchmarkSink = local
```

### Errores frecuentes
- Comparar una sola ejecución (`-count=1`) ignorando ruido térmico o procesos en segundo plano del sistema operativo (ejecuta al menos `-count=5` o `-count=10` al tomar decisiones reales).
- Extrapolar una mejora de 100 ns en `size=64` a cargas de `size=1_000_000` sin parametrizar tamaños en `b.Run`.

## 6. Evidencia empírica medida

Entorno de medición: `go1.27.5 windows/amd64`, CPU `AMD Ryzen 9 5900HX` (16 hilos lógicos):

| Benchmark (`size=256` salvo indicación) | Tiempo medido | Memoria / op | Asignaciones / op | Observación técnica |
|---|---|---|---|---|
| `BenchmarkSetupIncludedBad` | `1,167 ns/op` | `2,048 B/op` | `1 allocs/op` | Inflado un ~37 % por el generador dentro del bucle |
| `BenchmarkInPlaceMutationBad` | `161.5 ns/op` | `0 B/op` | `0 allocs/op` | **Falso positivo (5.3× menor)** por medir datos ya ordenados |
| `FilterAndSortControlled/size=64` | `176.2 ns/op` | `512 B/op` | `1 allocs/op` | Escala real controlada ($n=64$) |
| `FilterAndSortControlled/size=256` | `852.6 ns/op` | `2,048 B/op` | `1 allocs/op` | Escala real controlada ($n=256$, crecimiento $O(n \log n)$) |
| `FilterAndSortControlled/size=1024` | `4,525 ns/op` | `8,192 B/op` | `1 allocs/op` | Escala real controlada ($n=1024$) |

## 7. Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
go run ./06-performance/benchmark-pitfalls
go test -v -cover ./06-performance/benchmark-pitfalls
go test -run '^$' -bench . -benchmem -count 3 ./06-performance/benchmark-pitfalls
```

## 8. Relacionado y referencias bibliográficas

- **Prerrequisito:** [Experimentos de rendimiento](../experiments/README.md).
- **Siguiente paso:** [Optimización *Three Rs* y `sync.Pool`](../three-rs-optimization/README.md).
- **Libros de referencia ([catálogo](../../references/books.md)):**
  - **Libro 04 — *Efficient Go***: Cap. 01 (*Efficiency workflow*), Cap. 06 (*Benchmark reliability & reproducibility*) y Cap. 07 (*Microbenchmarks, macrobenchmarks, inputs, variance & correctness*).
  - **Libro 06 — *100 Go Mistakes***: Cap. 10 (*#89 Writing inaccurate benchmarks: timer management, compiler optimizations, observer effect*).
