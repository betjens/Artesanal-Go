# Modelo de memoria y patologías concurrentes (`memory-model-hazards`)

> 🌐 **Idioma / Language:** **Español** | [English](README.en.md)

## 1. Definición y por qué existe

Escribir código sin *data races* no basta para que un sistema concurrente sea correcto y progrese. Según **Libro 02 (*Concurrency in Go*, Cap. 01)**, todo diseño concurrente debe comprender la garantía *happens-before* del **Go Memory Model** y defenderse frente a cuatro patologías clásicas:
- **Data race vs Race condition lógica:** puedes envolver cada paso individual con un mutex (cero *data races* de memoria) y seguir teniendo una condición de carrera lógica si el orden entre dos operaciones viola una invariante del negocio.
- **Deadlock (interbloqueo):** dos o más goroutines esperan circularmente recursos que la otra retiene; ninguna avanza jamás.
- **Livelock:** las goroutines consumen CPU activamente reaccionando a las acciones de las demás de forma simétrica (como dos personas cediéndose el paso al mismo lado en un pasillo) sin lograr progreso útil.
- **Starvation (inanición):** una o más goroutines acaparan el recurso compartido impidiendo que otras goroutines reciban tiempo de servicio.

## 2. Modelo mental y cómo funciona

En [main.go](main.go):
1. **Prevención matemática de Deadlocks por orden total de cerrojos (`TransferOrdered`):**
   - Una de las 4 condiciones de Coffman para que exista un deadlock es la **espera circular** (`G1` bloquea `A` y pide `B`, mientras `G2` bloquea `B` y pide `A`).
   - Al imponer un orden global estricto por identificador (`first.ID < second.ID`), tanto `TransferOrdered(A, B)` como `TransferOrdered(B, A)` intentan adquirir **primero `A` y después `B`**, haciendo físicamente imposible el ciclo.
2. **Ruptura de Livelock mediante asimetría (`SimulateHallwayLivelock` vs `SimulateHallwayAsymmetric`):**
   - Cuando dos competidores aplican exactamente la misma política determinista ante una colisión, oscilan en fase eternamente. Introducir **prioridad asimétrica** (por ID/rango) o *jitter* aleatorio en reintentos rompe la simetría de inmediato.
3. **Mitigación de Starvation (`FairTicketScheduler`):**
   - Si un worker "codicioso" mantiene un mutex durante secciones críticas enormes mientras otro pide turnos breves, el segundo sufre inanición. Acotar la granularidad del trabajo y encolar unidades justas garantiza progreso equitativo.

## 3. Casos de uso

- **Orden total de cerrojos contra *Deadlocks* (`TransferOrdered`):** transferencias de saldo entre dos cuentas en memoria, reasignación atómica de inventario entre dos almacenes o movimientos de claves entre dos *shards* locales.
- **Ruptura asimétrica de *Livelocks* (`SimulateHallwayAsymmetric`):** reintentos con *jitter* ante conflictos de concurrencia optimista (`409`), contención en buses compartidos y protocolos de elección de líder donde dos nodos empatados deben evitar ceder y reintentar al unísono.
- **Planificación justa contra *Starvation* (`FairTicketScheduler`):** motores multi-inquilino (*multi-tenant*) donde un cliente que lanza consultas pesadas de reporte no debe bloquear ni dejar sin turnos a cientos de peticiones transaccionales cortas.
- **Prevención de *Race Conditions* lógicas frente a *Data Races*:** diseño de operaciones atómicas de un solo paso (consulta la taxonomía completa de los 6 tipos de *race conditions* en [04 — Concurrencia](../README.md#condiciones-de-carrera-race-conditions-y-sus-tipos)).

## 4. Pensamiento arquitectónico y trade-offs

- **Go Memory Model (*happens-before*):** el compilador y la CPU pueden reordenar lecturas y escrituras dentro de una goroutine siempre que no alteren su comportamiento secuencial. Otra goroutine **solo** tiene garantía de observar una escritura previa si media un borde explícito de sincronización: envío/recepción/cierre de canal, `sync.Mutex`/`RWMutex`, `sync.WaitGroup`, `sync.Once` o `sync/atomic`.
- **Simplicidad ante múltiples cerrojos:** siempre que sea viable, prefiere que una única estructura o goroutine propietaria coordine el estado en vez de adquirir múltiples mutexes anidados.

## 5. Incorrecto vs Correcto (*Bad vs Good*)

```go
// INCORRECTO: adquirir cerrojos en el orden arbitrario de los argumentos recibidos.
func TransferDeadlockBad(from, to *SafeAccount, amount int) {
    from.mu.Lock() // G1 toma A; simultáneamente G2 toma B en TransferDeadlockBad(B, A).
    defer from.mu.Unlock()
    to.mu.Lock()   // G1 espera B y G2 espera A -> DEADLOCK permanente.
    defer to.mu.Unlock()
}

// CORRECTO: ordenar siempre first.ID < second.ID antes de llamar Lock().
if first.ID > second.ID {
    first, second = second, first
}
```

### Errores frecuentes
- Confiar en que "en mi portátil pasó 10 veces" demuestra ausencia de carreras o deadlocks sin razonar sobre el grafo de bloqueos ni activar `go test -race`.
- Reintentar inmediatamente en bucle cerrado (`for { if try() { break } }`) ante contención, convirtiendo un conflicto temporal en un livelock con CPU al 100 %.

## 6. Cuándo usarlo / Cuándo evitarlo

- **Usar orden total de cerrojos:** únicamente cuando sea imprescindible mutar dos recursos independientes de forma atómica bajo mutexes separados.
- **Evitar:** adquirir un segundo mutex llamando a funciones externas o callbacks desconocidos mientras ya mantienes un mutex tomado.

## 7. Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
go run ./04-concurrency/memory-model-hazards
go test -v -cover ./04-concurrency/memory-model-hazards
```

Salida esperada:

```text
balances=(80,120) livelock-crossed=false asymmetric-crossed=true(step=2)
```

## 8. Relacionado y referencias bibliográficas

- **Prerrequisito:** [Contador sincronizado](../safe-counter/README.md).
- **Siguiente paso:** [Primitivas `sync` avanzadas](../sync-primitives/README.md).
- **Libros de referencia ([catálogo](../../references/books.md)):**
  - **Libro 02 — *Concurrency in Go***: Cap. 01 (*Concurrency vs Parallelism, Race conditions, Atomicity, Memory synchronization, Deadlocks, Livelocks, Starvation*).
  - **Libro 06 — *100 Go Mistakes***: Cap. 07 (*#55 Concurrency vs parallelism, #58 Data races vs race conditions, Go memory model*).
