# Planificador de Go (M:P:G), Work Stealing y `GOMAXPROCS` (`scheduler-runtime`)

> 🌐 **Idioma / Language:** **Español** | [English](README.en.md)

## 1. Definición y por qué existe

Crear hilos del sistema operativo cuesta varios megabytes de pila fija y cambios de contexto en modo kernel lentos. El runtime de Go incluye su propio **planificador cooperativo con desalojo asíncrono (*M:P:G scheduler*)** que multiplexa decenas de miles de goroutines ligeras sobre unos pocos hilos del sistema operativo utilizando **robo de trabajo (*work stealing*)**. Comprender cómo planifica Go evita dos errores opuestos: creer que "más concurrencia siempre es más rápido" y confundir el comportamiento actual del runtime con garantías del lenguaje.

## 2. Modelo mental: la arquitectura M:P:G

- **`G` (Goroutine):** unidad ligera de ejecución (~2 KB de pila inicial dinámica, puntero de instrucción y estado).
- **`M` (Machine):** hilo real del sistema operativo gestionado por el kernel.
- **`P` (Processor):** contexto lógico de recursos necesario para ejecutar código Go. La cantidad de `P` es exactamente **`runtime.GOMAXPROCS(0)`** (por defecto igual al número de CPUs lógicas visibles).
- **Colas locales y *Work Stealing* (*Libro 02 Cap. 08*):**
  1. Cada `P` posee una cola local (*Local Run Queue*, LRQ) sin bloqueo global en el camino común, además de una cola global (*Global Run Queue*, GRQ) y el *netpoller* asíncrono.
  2. Cuando un `P` vacía su cola local, intenta **robar la mitad de las goroutines listas** de la cola local de otro `P` al azar (*work stealing*), manteniendo todos los núcleos ocupados.
  3. Cuando una goroutine realiza una llamada de red o canal que se bloquea, se aparca sin bloquear al hilo `M`; si realiza una *syscall* bloqueante de sistema operativo, `P` se desacopla (*handoff*) hacia otro `M` para que las demás goroutines no se detengan.

## 3. Tipo de carga y dimensionamiento (`ParallelChunkSum`)

Según **Libro 04 (Cap. 03)** y **Libro 06 (#56 y #59)**:
- **Carga limitada por E/S (*I/O-bound*):** las goroutines pasan el 99 % del tiempo aparcadas en el *netpoller* esperando red; tener cientos o miles de goroutines activas sobre `GOMAXPROCS = 8` tiene pleno sentido (acotadas por la capacidad del servicio aguas abajo).
- **Carga limitada por CPU (*CPU-bound*):** ningún algoritmo puramente en CPU irá más rápido con 10 000 goroutines que con `GOMAXPROCS` goroutines; al contrario, añadir miles de goroutines introduce sobrecarga de planificación y empeora la localidad de caché.
- En [main.go](main.go), `ParallelChunkSum` reparte el slice en `GOMAXPROCS` bloques contiguos y **acumula en `localSum` en la pila local** antes de escribir una sola vez en `partials[slot]`, evitando *false sharing* (que ocurriría si todas las goroutines hicieran `partials[slot] += v` en cada vuelta del bucle sobre elementos adyacentes de la misma línea de caché de 64 bytes!).

## 4. Casos de uso

- **Gateways y servidores HTTP de alta concurrencia (*I/O-bound* sobre el *netpoller*):** sostener decenas de miles de conexiones WebSocket/HTTP abiertas en unos pocos hilos del sistema operativo gracias al aparcamiento no bloqueante de goroutines (`G`) sobre `M:P`.
- **Agregaciones analíticas y cálculo por lotes en memoria (`ParallelChunkSum`):** dividir grandes vectores de precios, métricas o matrices en `GOMAXPROCS` bloques contiguos acumulando en variables locales para saturar todos los núcleos sin sufrir *false sharing* entre líneas de caché de 64 B.
- **Ajuste de pods Go en Kubernetes y contenedores Linux (`GOMAXPROCS`):** alinear el número de procesadores lógicos `P` con el límite real de CPU (`limits.cpu`) del contenedor para evitar pausas por *CFS CPU throttling* y picos artificiales en latencia $p_{99}$.

## 5. Pensamiento arquitectónico: Abstracción vs Garantía

- **El orden de planificación NO es una garantía del lenguaje:** nunca escribas código cuya corrección dependa de qué goroutine ejecuta primero o de llamar `runtime.Gosched()`. Si necesitas orden, usa canales, `WaitGroup` o mutexes.
- **`GOMAXPROCS` en contenedores (*Libro 06 Cap. 11*):** asegúrate de que `GOMAXPROCS` refleje la cuota real de CPU asignada al contenedor; sobredimensionar `GOMAXPROCS` en un pod limitado a 1 vCPU provoca estrangulamiento (*CPU throttling* de CFS en Linux) y mayor latencia de cola.

## 5. Incorrecto vs Correcto (*Bad vs Good*)

```go
// INCORRECTO 1: lanzar 1 goroutine por elemento para trabajo CPU-bound diminuto y escribir en slice compartido en cada paso.
for i := range partials {
    go func(slot int) {
        for _, v := range chunk {
            partials[slot] += v // False sharing: invalida continuamente la línea de caché de 64B entre núcleos!
        }
    }(i)
}

// CORRECTO: limitar workers a GOMAXPROCS y acumular en variable local `localSum` antes de guardar `partials[slot] = localSum`.
```

### Errores frecuentes
- Creer que `runtime.GOMAXPROCS(1)` elimina las *race conditions* lógicas (el planificador sigue desalojando goroutines de forma asíncrona en puntos seguros, por lo que dos goroutines sobre un único `P` siguen intercalándose y corrompiendo invariantes no protegidas!).
- Modificar `runtime.GOMAXPROCS` repetidamente en caliente (detiene el mundo —*Stop-The-World*— para redimensionar los `P`).

## 6. Cuándo usarlo / Cuándo evitarlo

- **Paralelizar con bloques `GOMAXPROCS`:** solo cuando el conjunto de datos en CPU sea suficientemente grande para amortizar la creación y `WaitGroup` (mídelo siempre con `go test -bench`, como en [06 — Rendimiento](../../06-performance/experiments/README.md)).
- **Evitar paralelizar** slices pequeños (< pocos miles de enteros simples), donde un bucle secuencial en 1 núcleo es más rápido y asigna `0 B/op`.

## 7. Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
go run ./04-concurrency/scheduler-runtime
go test -v -cover ./04-concurrency/scheduler-runtime
```

Salida representativa (según núcleos lógicos del equipo):

```text
gomaxprocs=16 sum=5050
```

## 8. Relacionado y referencias bibliográficas

- **Prerrequisito:** [Concurrencia a escala](../concurrency-at-scale/README.md).
- **Siguiente paso:** [Experimentos de rendimiento y trazas (`go tool trace`)](../../06-performance/experiments/README.md).
- **Libros de referencia ([catálogo](../../references/books.md)):**
  - **Libro 02 — *Concurrency in Go***: Cap. 03 (`GOMAXPROCS`) y Cap. 08 (*Go Runtime & Scheduling: work stealing vs continuation stealing, M:P:G*).
  - **Libro 04 — *Efficient Go***: Cap. 03 (*OS scheduler vs Go runtime scheduler, Concurrency and CPU utilization*).
  - **Libro 06 — *100 Go Mistakes***: Cap. 07 (*#56 Thinking concurrency is always faster, #59 Not understanding the concurrency impacts of a workload type*) y Cap. 11 (*#92 Writing concurrent code that leads to false sharing, #99 Go in Docker/Kubernetes*).
