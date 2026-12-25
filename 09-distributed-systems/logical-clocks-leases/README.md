# Relojes Lógicos, Pausas de Proceso y Fencing Tokens (`logical-clocks-leases`)

> 🌐 **Idioma / Language:** **Español** | [English](README.en.md)

## 1. Definición y por qué existe

En un único programa Go damos por sentado que el tiempo avanza de forma uniforme y que un hilo con un `sync.Mutex` no lo pierde repentinamente. En un sistema distribuido (**Libro 05 — *DDIA*, Cap. 09 y 10**) ambas suposiciones son falsas:
1. **Relojes físicos imperfectos (*Wall-clock vs Monotonic*):** `time.Now()` sincronizado por NTP puede saltar hacia atrás o diferir decenas de milisegundos entre máquinas; en Go los cálculos de duración local usan el reloj **monotónico** embebido en `time.Time`, pero entre dos máquinas distintas se requieren **relojes lógicos (Lamport)** para rastrear causalidad.
2. **Pausas impredecibles y *Fencing Tokens*:** una goroutine que adquirió un *lease* (bloqueo distribuido con TTL de 5 segundos) puede sufrir una pausa de GC, paginación de disco o retraso TCP de 6 segundos y enviar una escritura **después** de que otro nodo ya adquirió legítimamente el mismo *lease*.

## 2. Modelo mental y cómo funciona

En [main.go](main.go):
1. **Reloj de Lamport (`LamportClock`):**
   - Cada nodo mantiene un entero `counter`. Lo incrementa en eventos locales/envíos (`Tick()`) y lo adjunta a cada mensaje saliente.
   - Al recibir un mensaje con `remote`, ejecuta `counter = max(counter, remote) + 1` (`Witness`), garantizando que si el evento $A$ causó $B$ ($A \to B$), siempre se cumple $L(A) < L(B)$ sin importar qué reloj físico esté desfasado.
2. **Coordinador de *Leases* + *Fencing Tokens* (`LeaseCoordinator` y `FencedStorage`):**
   - Cada vez que `LeaseCoordinator.Acquire` concede el *lease*, incrementa y entrega un entero estrictamente creciente `fencingSeq` (`1`, luego `2`, luego `3`...).
   - El servicio de almacenamiento **no confía ciegamente en quien dice tener el lock**: recuerda `maxToken` visto hasta ahora y **rechaza con `ErrStaleFencingToken` cualquier escritura con `token < maxToken`**.

## 3. Casos de uso

- **Coordinación de escritor único con *leases* y *fencing tokens* (`LeaseCoordinator` + `FencedStorage`):** trabajadores de facturación, liquidación de pagos o compactación sobre S3/PostgreSQL donde un líder antiguo pausado varios segundos por GC o red es rechazado con `ErrStaleFencingToken` por el almacenamiento al presentar un token menor al `maxToken` vigente.
- **Ordenación causal entre microservicios sin depender de NTP (`LamportClock`):** generación de marcas lógicas monotónicas (`Tick` / `Witness`) para ordenar eventos de auditoría multi-nodo, épocas de partición en brokers de mensajería y términos de elección en protocolos de consenso.
- **Medición segura de expiración local con reloj monotónico (`time.Since`):** cálculo de *timeouts*, *heartbeats* y presupuestos de latencia dentro de un proceso Go sin verse afectado cuando el demonio NTP salta o retrocede el reloj de pared (`time.Now()`).

## 4. Pensamiento arquitectónico y trade-offs

- **Lamport vs Vectores de Versión ([08/async-replication-conflicts](../../08-data-systems/async-replication-conflicts/README.md)):** Lamport define un **orden total** compacto con un solo `uint64` (si $A \to B \implies L(A) < L(B)$), pero el recíproco no es cierto: ver $L(A) < L(B)$ no te dice si $A$ causó $B$ o si fueron concurrentes. Si necesitas distinguir concurrencia exacta, necesitas *Version Vectors*; si necesitas ordenar eventos globalmente (p. ej. IDs únicos ordenables), Lamport basta.
- **Un lock distribuido para corrección exige cooperación del recurso protegido:** si el recurso final (S3, BD, API) no valida el *fencing token* (o versión condicional CAS), un lock con TTL solo sirve para **eficiencia** (evitar trabajo duplicado habitual), nunca para **corrección absoluta**.

## 5. Incorrecto vs Correcto (*Bad vs Good*)

```go
// INCORRECTO: comprobar `if time.Now().Before(myLocalLeaseExpiry)` antes de escribir en el almacenamiento!
// Una pausa de GC/red puede ocurrir JUSTO ENTRE el `if` y la llegada del paquete TCP al disco/BD.

// CORRECTO: adjuntar el `fencingToken` a la escritura y hacer que el almacenamiento rechace `token < maxToken`.
```

### Errores frecuentes
- Medir timeouts locales restando `time.Now().UnixNano() - startedUnixNano` (pierde el reloj monotónico de `time.Time` y falla si NTP reajusta la hora del sistema; en Go usa siempre `time.Since(started)`).

## 6. Cuándo usarlo / Cuándo evitarlo

- **Usar *Leases* simples:** para evitar que dos cron jobs ejecuten el mismo reporte pesado al mismo tiempo (*optimización*).
- **Exigir *Fencing Tokens* (o transacciones condicionales):** cuando una escritura zombie retrasada corrompería datos (*seguridad/corrección*).

## 7. Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
go run ./09-distributed-systems/logical-clocks-leases
go test -v -cover ./09-distributed-systems/logical-clocks-leases
```

Salida esperada:

```text
lamport=(1->2) value=from-worker-2 stale-rejected=true
```

## 8. Relacionado y referencias bibliográficas

- **Relacionado con:** [Vectores de versión (`08/async-replication-conflicts`)](../../08-data-systems/async-replication-conflicts/README.md) y [Consenso Raft](../raft-consensus-sim/README.md).
- **Libros de referencia ([catálogo](../../references/books.md)):**
  - **Libro 05 — *Designing Data-Intensive Applications***: Cap. 09 (*Unreliable Clocks: monotonic vs time-of-day, Process Pauses, Distributed Locks and Fencing*) y Cap. 10 (*Lamport timestamps & total order*).
  - **Libro 06 — *100 Go Mistakes***: Cap. 09 (*Monotonic clocks in Go `time.Time`*).
