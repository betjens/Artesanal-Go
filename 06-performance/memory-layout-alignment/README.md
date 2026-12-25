# Layout de memoria en CPU: AoS vs SoA y False Sharing (`memory-layout-alignment`)

> 🌐 **Idioma / Language:** **Español** | [English](README.en.md)

## 1. Definición y por qué existe

Las CPUs modernas no leen ni invalidan bytes sueltos de la memoria RAM: transfieren bloques contiguos llamados **líneas de caché (*cache lines*)**, cuyo tamaño estándar en arquitecturas x86-64 y ARM64 habituales es de **64 bytes**. Ignorar esa unidad física produce dos cuellos de botella invisibles a nivel de complejidad Big-O:
1. **Desperdicio de ancho de banda de caché (*AoS vs SoA*):** cargar 128 bytes en caché para leer un único campo `int64` de 8 bytes.
2. **Invalidación cruzada entre núcleos (*False Sharing*):** dos goroutines en distintos núcleos modifican variables atómicas independientes que casualmente comparten la misma línea de caché de 64 bytes, obligando al protocolo de coherencia de caché (MESI/MOESI) a rebotar la línea continuamente entre núcleos.

## 2. Modelo mental y cómo funciona

En [main.go](main.go) y [main_test.go](main_test.go):
1. **Array of Structs (`[]OrderAoS`) vs Struct of Arrays (`OrdersSoA`):**
   - `OrderAoS` ocupa `128 bytes` (`AmountCents int64` + `ColdNotes [120]byte`). Al ejecutar `SumAoS` sobre 4 096 órdenes, cada línea de caché de 64 bytes contiene como máximo **1** monto útil; el 93 % de los bytes cargados en L1/L2 son notas frías que la operación ni siquiera toca.
   - `OrdersSoA` almacena `Amounts []int64` en un slice contiguo separado de `ColdNotes`: cada línea de 64 bytes entrega **8 montos útiles consecutivos** al prefetcher de hardware.
2. **False Sharing (`SharedLineCounters` vs `PaddedCounters`):**
   - En `SharedLineCounters{a, b atomic.Uint64}`, `a` (bytes `0..7`) y `b` (bytes `8..15`) viven en la misma línea de 64 bytes. Aunque la Goroutine 1 solo toca `a` y la Goroutine 2 solo toca `b`, cada `Add(1)` invalida la línea completa en la caché L1 del otro núcleo.
   - En `PaddedCounters`, insertar `pad [56]byte` (`8 + 56 = 64 bytes`) empuja `b` a una línea de caché distinta, eliminando toda contención de hardware entre ambos núcleos.

## 3. Casos de uso

- **Disposición columnar en memoria (*Struct of Arrays*, SoA):** motores analíticos OLAP en tiempo real, agregadores de ticks financieros y *downsampling* de métricas que barren millones de montos contiguos (8 valores `int64` por línea de caché de 64 B) sin cargar campos fríos en L1/L2.
- **Cohesión transaccional (*Array of Structs*, AoS):** repositorios y cachés CRUD de negocio donde el patrón dominante accede o actualiza todos los atributos de una entidad `Order` o `User` completa localizada por su identificador primario.
- **Padding de línea de caché (64 bytes) contra *False Sharing*:** contadores atómicos *sharded* por worker en colectores de métricas de altísima frecuencia, cursores `head`/`tail` de *ring buffers* concurrentes y limitadores de tasa multi-núcleo sin invalidación cruzada MESI.

## 4. Pensamiento arquitectónico y trade-offs

- **Legibilidad y cohesión de AoS vs velocidad de escaneo de SoA:** en el 95 % del código de dominio transaccional (CRUD donde recuperas o actualizas una entidad `Order` completa por ID), **AoS (`[]Order`) es muy superior** en cohesión, mantenibilidad y localidad por entidad. Usa **SoA** solo en subsistemas analíticos o *hot loops* que barren repetidamente 1 o 2 columnas sobre miles de filas.
- **Coste del padding:** añadir `[56]byte` desperdicia memoria deliberadamente. Solo tiene sentido en un puñado de estructuras concurrentes intensivamente escritas en paralelo, jamás en entidades de negocio ordinarias.

## 5. Incorrecto vs Correcto (*Bad vs Good*)

```go
// INCORRECTO: ubicar contadores atómicos calientes de distintos workers pegados en un slice o struct.
type HotWorkerStatsBad struct {
    worker0 atomic.Uint64 // Offset 0
    worker1 atomic.Uint64 // Offset 8 -> ¡Misma línea de caché de 64B! Rebote constante entre CPUs.
}

// CORRECTO: separar contadores concurrentes de alta frecuencia en líneas de 64B (o acumular en pila local primero).
type HotWorkerStatsPadded struct {
    worker0 atomic.Uint64
    _       [56]byte
    worker1 atomic.Uint64
}
```

### Errores frecuentes
- Aplicar padding de 64 bytes sin medir antes con `go test -bench` (o cuando aún mejor podrías acumular localmente en una variable en pila y sumar al final, como en [scheduler-runtime](../../04-concurrency/scheduler-runtime/README.md)).
- Transformar todo un modelo de dominio legible a SoA sin tener recorridos columnares demostrados como cuello de botella.

## 6. Evidencia empírica medida

Entorno: `go1.27.5 windows/amd64`, CPU `AMD Ryzen 9 5900HX` (4 096 órdenes en AoS/SoA; 20 000 incrementos atómicos por goroutine en False Sharing):

| Experimento | Variante | Tiempo medido | Asignaciones / op | Factor de mejora |
|---|---|---|---|---|
| `DataLayoutAoSVsSoA` | `AoS-fat-struct` | `2,223 ns/op` | `0 allocs/op` | Línea base |
| `DataLayoutAoSVsSoA` | `SoA-contiguous-field` | **`1,013 ns/op`** | `0 allocs/op` | **2.19× más rápido** (misma complejidad $O(n)$) |
| `FalseSharing` | `shared-cache-line` | `349,447 ns/op` | `4 allocs/op` | Penalizado por invalidación cruzada de caché |
| `FalseSharing` | `padded-cache-lines` | **`43,833 ns/op`** | `4 allocs/op` | **7.97× más rápido** eliminando *false sharing* |

## 7. Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
go run ./06-performance/memory-layout-alignment
go test -v -cover ./06-performance/memory-layout-alignment
go test -run '^$' -bench . -benchmem ./06-performance/memory-layout-alignment
```

Salida esperada de `go run`:

```text
aos=350 soa=350 padded-counts=2000
```

## 8. Relacionado y referencias bibliográficas

- **Relacionado con:** [Alineación de campos en structs (`03/reflection-unsafe-notes`)](../../03-types-functions-errors/reflection-unsafe-notes/README.md), [Planificador y bloques CPU-bound (`04/scheduler-runtime`)](../../04-concurrency/scheduler-runtime/README.md) y [Experimentos de rendimiento](../experiments/README.md).
- **Libros de referencia ([catálogo](../../references/books.md)):**
  - **Libro 06 — *100 Go Mistakes***: Cap. 11 (*#91 Not understanding CPU caches: AoS vs SoA, #92 Writing concurrent code that leads to false sharing*).
  - **Libro 04 — *Efficient Go***: Cap. 03 (*CPU and memory wall, Cache hierarchy*) y Cap. 09 (*Concurrency-based optimization*).
