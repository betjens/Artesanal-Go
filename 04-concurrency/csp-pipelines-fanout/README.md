# Pipelines CSP, Confinement, Fan-out/Fan-in y Future (`csp-pipelines-fanout`)

> 🌐 **Idioma / Language:** **Español** | [English](README.en.md)

## 1. Definición y por qué existe

La máxima derivada de *Communicating Sequential Processes* (CSP) en Go —*"No te comuniques compartiendo memoria; comparte memoria comunicándote"*— alcanza su mayor expresividad al conectar etapas independientes mediante canales de solo lectura (`<-chan T`). Esta unidad implementa cuatro patrones estructurales de **Libro 02 (*Concurrency in Go*)** y **Libro 07 (*Cloud Native Go*)**:
- **Confinamiento léxico (*Confinement*):** restringir el alcance de escritura de los datos y del canal a una única goroutine propietaria, eliminando la necesidad de mutexes.
- **Generators y Pipelines:** funciones que transforman un flujo `<-chan A` en `<-chan B` con cancelación uniforme.
- **Fan-out / Fan-in:** distribuir una etapa costosa entre varias goroutines (*fan-out*) y volver a unificar sus salidas en un solo canal (*fan-in*).
- **Future (`Async` / `Await`):** lanzar una operación asíncrona de resultado único desacoplando el instante de inicio del instante en que se necesita su valor.

## 2. Modelo mental y cómo funciona

En [main.go](main.go):
1. **Confinamiento en `generateConfined`:** clona defensivamente el slice de entrada (`ownedCopy`) y crea `out := make(chan int)` dentro de la función. El exterior solo recibe `<-chan int`: nadie fuera de esa goroutine puede escribir ni cerrar `out`.
2. **Etapa composable (`squareStage`):** lee de `in`, calcula `v * v` y publica en `out`, verificando `<-ctx.Done()` tanto al recibir como al enviar, y garantizando `defer close(out)` al salir.
3. **Multiplexado seguro (`fanIn`):** lanza una goroutine reenviadora por cada canal del *fan-out*, espera a todas con `sync.WaitGroup` en una goroutine coordinadora y cierra `merged` una sola vez.
4. **Canal con buffer `1` en `Future` (`Async`):** `make(chan futureResult[T], 1)` es un detalle arquitectónico crucial: si el llamador de `Await` cancela su contexto y se marcha antes de que `fn` termine, la goroutine de `Async` podrá depositar su único resultado en el buffer de tamaño `1` y terminar sin quedarse bloqueada para siempre (*goroutine leak prevention*).

## 3. Casos de uso

- **Confinamiento léxico (`generateConfined`):** ingesta de eventos o lectura de archivos de log donde una única goroutine es dueña del buffer y emite valores inmutables por `<-chan T`, eliminando cerrojos y carreras de memoria.
- **Pipelines por etapas (`squareStage`) + *Fan-out / Fan-in*:** flujos de procesamiento de documentos, facturación o telemetría (parsear → validar/enriquecer contra API externa o comprimir en $N$ workers paralelos → consolidar en disco) donde solo el cuello de botella intermedio se escala horizontalmente.
- **Patrón `Future` (`Async` / `Await` con canal de capacidad `1`):** endpoints BFF o GraphQL/REST que lanzan en paralelo la consulta de perfil de usuario, saldo de billetera e historial reciente, esperando los resultados dentro del timeout del request sin filtrar goroutines si una rama falla temprano.

## 4. Pensamiento arquitectónico y trade-offs

- **Orden de elementos:** un pipeline lineal de 1 goroutine por etapa preserva el orden FIFO; introducir **fan-out / fan-in rompe el orden relativo** de los elementos salvo que adjuntes un número de secuencia y reordenes en destino.
- **Sobrecarga por elemento:** pasar enteros diminutos por 4 canales encadenados cuesta cientos de nanosegundos por cruce de canal; en cargas intensivas de CPU conviene enviar **lotes (*batches*/slices inmutables)** por el canal en lugar de escalares individuales.

## 5. Incorrecto vs Correcto (*Bad vs Good*)

```go
// INCORRECTO: Future con canal sin buffer `make(chan result)` (tamaño 0).
ch := make(chan result)
go func() {
    ch <- compute() // Si el consumidor canceló su espera y nunca lee `ch`, esta goroutine se filtra de por vida!
}()

// CORRECTO: canal de capacidad 1 `make(chan futureResult[T], 1)` para productores de resultado único.
```

### Errores frecuentes
- Compartir el mismo slice mutable con la goroutine generadora mientras el llamador sigue modificándolo fuera (*violación del confinamiento*).
- Cerrar `merged` dentro de cada worker de `fanIn` en lugar de esperar `wg.Wait()` en una única goroutine coordinadora.

## 6. Cuándo usarlo / Cuándo evitarlo

- **Usar Pipelines + Fan-out/Fan-in:** cuando las etapas tienen tasas de procesamiento distintas, requieren aislamiento de estado y operan sobre flujos de elementos de grano medio/grueso.
- **Usar `Future`:** para disparar 2 o 3 operaciones de E/S concurrentes con tipos de retorno distintos.

## 7. Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
go run ./04-concurrency/csp-pipelines-fanout
go test -v -cover ./04-concurrency/csp-pipelines-fanout
```

Salida esperada:

```text
squares-sum=30 future=40
```

## 8. Relacionado y referencias bibliográficas

- **Prerrequisito:** [Worker pool y cancelación](../worker-pool/README.md).
- **Siguiente paso:** [Composición avanzada de canales (`or`, `tee`, `bridge`)](../channel-composition/README.md).
- **Libros de referencia ([catálogo](../../references/books.md)):**
  - **Libro 02 — *Concurrency in Go***: Cap. 02 (*CSP philosophy*) y Cap. 05 (*Confinement, Pipelines, Generators, Fan-out, Fan-in*).
  - **Libro 07 — *Cloud Native Go***: Cap. 4 (*Concurrency patterns: Fan-in, Fan-out, Future*).
  - **Libro 06 — *100 Go Mistakes***: Cap. 08 (*#64 Channel capacity=1 for single-result goroutines*).
