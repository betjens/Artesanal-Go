# Experimentos de rendimiento

## Objetivo

Este paquete compara complejidad, construccion de strings, acceso a memoria y retorno de valores. Los benchmarks comprueban alternativas equivalentes con la misma entrada; sus medidas dependen del equipo y de la version de Go.

## Ejecucion y verificacion

```sh
go run ./06-performance/experiments
go test ./06-performance/experiments
go test -run='^$' -bench=. -benchmem -count=5 ./06-performance/experiments
```

Salida del programa:

```text
duplicate: true true
```

## Como funciona

- `hasDuplicateQuadratic` compara pares y tiene complejidad O(n^2).
- `hasDuplicateMap` usa un map y tiene complejidad esperada O(n), con coste de memoria adicional.
- Los benchmarks de strings comparan concatenacion repetida, `strings.Join` y `strings.Builder` con reserva previa. Observa asignaciones y tiempo, ya que el costo depende de cantidad y tamano de las partes.
- Los benchmarks de matriz comparan el recorrido por filas con el recorrido por columnas.
- Las funciones `Point` se usan para leer decisiones de escape. El compilador puede cambiarlas por inlining y version; la salida de `-gcflags=-m` es la evidencia para este ejemplo.

## Perfiles de CPU y memoria

Ejecuta cada perfil por separado:

```sh
go test -run='^$' -bench=BenchmarkDuplicateDetection -cpuprofile=cpu.prof ./06-performance/experiments
go tool pprof cpu.prof
go test -run='^$' -bench=BenchmarkStringBuild -memprofile=mem.prof ./06-performance/experiments
go tool pprof -alloc_space mem.prof
go tool pprof -inuse_space mem.prof
```

Los perfiles ayudan a localizar tiempo y memoria; no demuestran por si solos que una alternativa sea mejor en otra carga.

## Escape analysis y GC

```sh
go test -gcflags=-m ./06-performance/experiments
```

El compilador informa si los valores escapan. La decision puede cambiar por inlining y version del compilador; no infieras que todo puntero implica heap allocation.

En PowerShell, habilita temporalmente el resumen del GC mientras ejecutas un benchmark:

```powershell
$env:GODEBUG = "gctrace=1"
go test -run='^$' -bench=BenchmarkStringBuild -benchtime=3s ./06-performance/experiments
Remove-Item Env:GODEBUG
```

## Execution trace

```sh
go test -run='^$' -bench=BenchmarkCacheTraversal -trace=trace.out ./06-performance/experiments
go tool trace trace.out
```

La traza muestra eventos de runtime y planificacion. Usa perfiles de CPU o memoria para investigar hotspots concretos.

## Uso y arquitectura

Benchmarkea despues de definir una carga representativa. Compara alternativas que preservan el resultado, ejecuta varias repeticiones en el mismo entorno y conserva los comandos junto con los datos del sistema.

## Errores comunes

- Optimizar sin identificar primero un cuello de botella.
- Comparar operaciones que hacen trabajo distinto.
- Leer una unica ejecucion como evidencia estable.
- Ajustar GC sin medir tiempo, asignaciones y presion de memoria.
- Interpretar el coste de profiling como coste normal de ejecucion.

## Relacionado

- [Flujo de pruebas y calidad](../../05-testing-quality/quality-workflow/README.md)

## Referencias

- [Diagnostics de Go: perfiles y trazas](https://go.dev/doc/diagnostics)
- [Testing y benchmarks](https://pkg.go.dev/testing)
- [Go test](https://pkg.go.dev/cmd/go#hdr-Test_packages)
