# Flujo de pruebas y calidad (`quality-workflow`)

> 🌐 **Idioma / Language:** **Español** | [English](README.en.md)

## 1. Definición y por qué existe

La biblioteca estándar de Go integra en un único binario (`go test` / `go vet`) capacidades que en otros ecosistemas requieren múltiples frameworks externos: **pruebas unitarias dirigidas por tablas (*table-driven tests*) con subtests**, **fuzzing guiado por cobertura** y **microbenchmarks con conteo de asignaciones**. Esta unidad reúne el flujo completo sobre una función determinista (`normalizeLabel`).

## 2. Modelo mental y cómo funciona

En [main.go](main.go) y [main_test.go](main_test.go):
- **Table-driven tests + `t.Run`:** cada fila de la tabla define `name`, `input` y `want`. Ejecutar cada caso con `t.Run(test.name, ...)` aísla fallos, mejora los mensajes diagnósticos y permite filtrar un solo escenario con `go test -run TestNormalizeLabel/empty`.
- **Fuzzing basado en propiedades (`FuzzNormalizeLabel`):** en lugar de adivinar todas las cadenas UTF-8 o espacios raros a mano, el motor muta semillas (`f.Add`) guiado por instrumentación de cobertura y verifica una **invariante matemática**: idempotencia (`normalizeLabel(normalizeLabel(x)) == normalizeLabel(x)`).
- **Benchmark (`BenchmarkNormalizeLabel`):** el runtime ajusta dinámicamente `b.N` hasta obtener una ventana temporal estable y reporta `ns/op`, `B/op` y `allocs/op`.

## 3. Casos de uso

- **Tablas de decisión con subtests (`t.Run`):** validación sistemática de normalizadores de etiquetas/slugs, calculadoras de tarifas y máquinas de estado pudiendo reejecutar un único caso fallido con `go test -run TestX/caso`.
- **Fuzzing de invariantes sobre entradas no confiables (`f.Fuzz`):** verificación de propiedades de idempotencia y ausencia de `panic` en sanitizadores de texto usuario, parsers de cabeceras HTTP y decodificadores binarios.
- **Presupuestos de asignaciones con microbenchmarks (`-benchmem`):** medición de `ns/op`, `B/op` y `allocs/op` en funciones críticas de librería para detectar escapes accidentales al heap antes de fusionar un PR.
- **Puertas de calidad automatizadas en CI (`gofmt`, `go vet`, `go test -race -cover`):** bloqueo temprano de errores estáticos, formatos inconsistentes y condiciones de carrera concurrentes en cada integración continua.

## 4. Pensamiento arquitectónico y trade-offs

- **Cobertura != Corrección:** un `100%` de cobertura de sentencias solo demuestra qué líneas se ejecutaron, no que todas las entradas posibles o condiciones concurrentes sean seguras. Por eso se combinan tests de tabla (casos conocidos), fuzzing (entradas inesperadas) y `-race` (intercalados concurrentes).
- **Aislamiento para medibilidad:** funciones puras sin efectos secundarios globales se pueden fuzzear y medir millones de veces por segundo sin preparar fixtures complejos.

## 5. Incorrecto vs Correcto (*Bad vs Good*)

```go
// INCORRECTO: fuzz test sin propiedad verificable (solo comprueba que no hace panic,
// dejando pasar resultados semánticamente rotos) o tabla sin t.Run.
f.Fuzz(func(t *testing.T, input string) {
    _ = normalizeLabel(input)
})

// CORRECTO: verificar propiedades e invariantes del dominio (ej. idempotencia).
f.Fuzz(func(t *testing.T, input string) {
    got := normalizeLabel(input)
    if normalizeLabel(got) != got {
        t.Fatalf("normalizeLabel(%q) is not idempotent", got)
    }
})
```

### Errores frecuentes
- Tratar un porcentaje alto de `-cover` como garantía de ausencia de bugs.
- Comparar benchmarks ejecutados en máquinas o estados térmicos distintos sin múltiples repeticiones (`-count`).
- Olvidar que `go test -race` requiere `CGO_ENABLED=1` y un compilador C (cubierto automáticamente en [GitHub Actions CI](../../.github/workflows/ci.yml)).

## 6. Cuándo usarlo / Cuándo evitarlo

- **Table-driven tests:** cuando varios escenarios comparten exactamente la misma lógica de preparación y aserción; evítalos si obligan a meter `if/switch` complejos dentro del propio test.
- **Fuzzing:** úsalo en parsers, normalizadores, codecs y validadores; evítalo en pruebas lentas con E/S pesada.
- **Benchmarks:** úsalos solo cuando exista una pregunta concreta de rendimiento o asignaciones.

## 7. Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
go run ./05-testing-quality/quality-workflow
go test -v -cover ./05-testing-quality/quality-workflow
go test -run '^$' -fuzz FuzzNormalizeLabel -fuzztime 2s ./05-testing-quality/quality-workflow
go test -run '^$' -bench . -benchmem ./05-testing-quality/quality-workflow
```

Salida esperada de `go run`:

```text
artesanal go
```

## 8. Relacionado y referencias bibliográficas

- **Siguiente paso:** [Pruebas HTTP en memoria](../http-testing/README.md) y [Experimentos de rendimiento](../../06-performance/experiments/README.md).
- **Libros de referencia ([catálogo](../../references/books.md)):**
  - **Libro 01 — *Learning Go***: Cap. 11 (*Static analysis*) y Cap. 15 (*Table-driven tests, Code coverage, Fuzz testing, Benchmarks, Race detector*).
  - **Libro 04 — *Efficient Go***: Cap. 06 y Cap. 07 (*Functional testing vs performance testing, Microbenchmarks*).
  - **Libro 06 — *100 Go Mistakes***: Cap. 10 (*Table-driven tests, Race detector, Benchmark correctness, Code coverage*).
