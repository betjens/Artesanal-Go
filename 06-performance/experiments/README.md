# Experimentos de rendimiento (`experiments`)

> 🌐 **Idioma / Language:** **Español** | [English](README.en.md)

## 1. Definición y por qué existe

Las intuiciones sobre rendimiento suelen fallar si no se contrastan con el coste real de CPU, memoria caché y Garbage Collector. Este paquete demuestra con experimentos reproducibles cuatro pilares de la ingeniería de rendimiento en Go: **complejidad algorítmica vs asignaciones**, **construcción eficiente de strings**, **localidad espacial en cachés de CPU** y **escape analysis del compilador**.

## 2. Modelo mental y cómo funciona

En [main.go](main.go) y [benchmark_test.go](benchmark_test.go) ($n$ = número de elementos o dimensión de matriz):
1. **Complejidad vs Memoria (`hasDuplicateQuadratic` vs `hasDuplicateMap`):**
   - El doble bucle anidado tiene coste temporal $O(n^2)$ en el peor caso, pero memoria auxiliar $O(1)$ (`0 allocs/op`).
   - El conjunto basado en `map[int]struct{}` reduce el tiempo esperado a $O(n)$, pagando memoria auxiliar $O(n)$ en el heap. Para $n$ muy pequeños, $O(n^2)$ sin asignaciones puede ganar; a partir de decenas/cientos de elementos, $O(n)$ domina claramente.
2. **Inmutabilidad de `string` y asignaciones (`BenchmarkStringBuild`):**
   - Como `string` en Go es inmutable, `result += part` dentro de un bucle aloja y copia una cadena nueva en cada iteración ($O(k^2)$ bytes copiados para $k$ partes).
   - `strings.Builder` con `builder.Grow(length)` preasigna un único buffer exacto (`1 alloc/op`).
3. **Jerarquía de caché de CPU (`sumRows` vs `sumColumns`):**
   - Ambos algoritmos ejecutan exactamente $N \times N$ sumas ($O(N^2)$), pero `sumRows` recorre memoria contigua aprovechando líneas de caché del procesador (64 bytes), mientras que `sumColumns` salta entre filas provocando fallos de caché (*cache misses*) que lo vuelven 2×–3× más lento.
4. **Sinks contra eliminación de código muerto y Escape Analysis:**
   - Los benchmarks asignan sus resultados a variables globales de paquete (`benchmarkBool`, `benchmarkString`, `benchmarkTotal`) para impedir que el compilador optimice y elimine llamadas cuyo retorno no se observa.
   - `makePointValue` vs `makePointPointer` permite comprobar con `-gcflags=-m` cuándo un valor permanece en la pila y cuándo escapa al heap.

## 3. Casos de uso

- **Selección por escala entre $O(n^2)$ sin allocs y $O(n)$ con `map`:** búsqueda lineal sobre listas pequeñas de cabeceras HTTP o claims JWT ($n \le 16$, `0 allocs/op`) frente a conjuntos `map[ID]struct{}` para deduplicar lotes de miles de eventos en workers de ingesta.
- **Ensamblaje preasignado de texto (`strings.Builder` + `Grow`):** generación de consultas SQL dinámicas `IN (...)`, exposición de métricas en formato texto Prometheus o exportación CSV/NDJSON en una única asignación de memoria.
- **Localidad espacial en cachés de CPU (recorrido contiguo por filas):** agregación numérica sobre series temporales, matrices de características (*feature vectors*) o píxeles aprovechando líneas de caché de 64 bytes del procesador sin sufrir *cache misses* constantes.
- **Diagnóstico con `pprof` y *Escape Analysis* (`-gcflags=-m`):** diseño de constructores y DTOs por valor que permanecen en la pila de la goroutine en servicios de decenas de miles de RPS, reduciendo pausas y ciclos de barrido del Garbage Collector.

## 4. Pensamiento arquitectónico y trade-offs

- **No extrapoles un microbenchmark directamente a producción:** un cambio que gana 200 ns en un microbenchmark aislado puede ser irrelevante frente a una consulta de red de 5 ms, o por el contrario crítica si se ejecuta $10^6$ veces por segundo reduciendo presión sobre el GC.
- **Mide antes y vuelve a ejecutar tests funcionales después:**[main_test.go](main_test.go) verifica que `hasDuplicateQuadratic` y `hasDuplicateMap`, así como `buildWithConcat`, `buildWithJoin` y `buildWithBuilder`, son funcionalmente equivalentes antes de comparar sus tiempos.

## 5. Incorrecto vs Correcto (*Bad vs Good*)

```go
// INCORRECTO: concatenar con += en bucle y descartar el resultado en el benchmark.
func BenchmarkBad(b *testing.B) {
    for i := 0; i < b.N; i++ {
        _ = buildWithConcat(parts) // Riesgo de optimización distorsionada + O(k) allocs/op.
    }
}

// CORRECTO: preasignar con strings.Builder.Grow y anclar el resultado en variable observable.
func BenchmarkGood(b *testing.B) {
    b.ReportAllocs()
    for i := 0; i < b.N; i++ {
        benchmarkString = buildWithBuilder(parts)
    }
}
```

### Errores frecuentes
- Asumir que devolver un puntero `*T` es siempre más rápido que devolver un struct pequeño `T` por valor (el escape al heap suele costar mucho más que copiar unas pocas palabras en registros/pila).
- Leer una única corrida sin `-count` ni control de carga del sistema como prueba definitiva.

## 6. Cuándo usarlo / Cuándo evitarlo

- **Usar profiling y benchmarks:** cuando exista un requisito medible de latencia, throughput o presupuesto de memoria/GC.
- **Evitar:** sacrificar claridad arquitectónica sin haber localizado primero el cuello de botella real con `pprof`.

## 7. Ejecución, diagnóstico y resultados de referencia

Desde la raíz del repositorio (sintaxis compatible con PowerShell y bash):

```powershell
go run ./06-performance/experiments
go test -v ./06-performance/experiments
go test -run '^$' -bench . -benchmem -count 3 ./06-performance/experiments
```

Medición representativa verificada en entorno Windows (`go1.27.5 windows/amd64`, AMD Ryzen 9 5900HX, entradas $n=256$ / 64 partes / matriz $256 \times 256$):

| Benchmark | Tiempo medido | Memoria / op | Asignaciones / op |
|---|---|---|---|
| `DuplicateDetection/quadratic` | ~10.4 µs/op | `0 B/op` | `0 allocs/op` |
| `DuplicateDetection/map` | ~5.8 µs/op | `9,512 B/op` | `3 allocs/op` |
| `StringBuild/concat` | ~2,546 ns/op | `4,528 B/op` | `63 allocs/op` |
| `StringBuild/join` | ~526 ns/op | `128 B/op` | `1 allocs/op` |
| `StringBuild/builder` | ~276 ns/op | `128 B/op` | `1 allocs/op` |
| `CacheTraversal/rows` | ~35.4 µs/op | `0 B/op` | `0 allocs/op` |
| `CacheTraversal/columns` | ~91.4 µs/op | `0 B/op` | `0 allocs/op` |

*(Los números absolutos varían según hardware y carga; las proporciones de asignaciones y localidad de caché son las observaciones clave).*

### Comandos de `pprof`, Escape Analysis, GC y Execution Trace

```powershell
# Perfiles de CPU y Heap por separado
go test -run '^$' -bench BenchmarkDuplicateDetection -cpuprofile cpu.prof ./06-performance/experiments
go tool pprof -top cpu.prof

go test -run '^$' -bench BenchmarkStringBuild -memprofile mem.prof ./06-performance/experiments
go tool pprof -alloc_space -top mem.prof

# Decisiones de escape del compilador
go test -gcflags=-m ./06-performance/experiments

# Traza del runtime y GC en PowerShell
$env:GODEBUG = "gctrace=1"
go test -run '^$' -bench BenchmarkStringBuild -benchtime 1s ./06-performance/experiments
Remove-Item Env:GODEBUG

go test -run '^$' -bench BenchmarkCacheTraversal -trace trace.out ./06-performance/experiments
go tool trace trace.out
```

## 8. Relacionado y referencias bibliográficas

- **Prerrequisito:** [Flujo de pruebas y calidad](../../05-testing-quality/quality-workflow/README.md) y [Arrays, slices y maps](../../02-data-structures-memory/collections/README.md).
- **Libros de referencia ([catálogo](../../references/books.md)):**
  - **Libro 04 — *Efficient Go***: Cap. 03 (*CPU caching*), Cap. 04 (*Go memory allocator & GC*), Cap. 06 (*Practical complexity analysis*), Cap. 07 (*Benchmarking*), Cap. 08 (*Profiling with `pprof`*) y Cap. 09–10 (*String & allocation optimization*).
  - **Libro 06 — *100 Go Mistakes***: Cap. 04 (*Efficient string concatenation*), Cap. 10 (*Compiler optimizations in benchmarks*) y Cap. 11 (*CPU caches, Stack vs heap, Escape analysis, Diagnostics*).
