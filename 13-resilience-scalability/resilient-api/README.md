# API resiliente (`resilient-api`)

> 🌐 **Idioma / Language:** **Español** | [English](README.en.md)

## 1. Definición y por qué existe

En redes y entornos distribuidos los fallos transitorios (cortes breves, timeouts, reinicios de réplicas) son inevitables. Sin mecanismos coordinados de estabilidad, un fallo menor dispara reintentos ciegos que duplican cobros o saturan una dependencia hasta tumbar todo el sistema (*cascading failure*). Esta unidad implementa en Go estándar cuatro patrones esenciales: **idempotencia por clave (`Idempotency-Key`)**, **reintentos con retroceso exponencial cancelable (`retry`)**, **cortacircuitos (`circuitBreaker`)** y **conmutación por error (`failover`)**.

## 2. Modelo mental y cómo funciona

En [main.go](main.go) y [main_test.go](main_test.go):
1. **Idempotencia en el receptor (`POST /payments`):** exige la cabecera `Idempotency-Key`. La primera ejecución asigna ID, persiste la respuesta asociada a esa clave y responde `201 Created`; cualquier reintento posterior con la misma clave devuelve exactamente el mismo cuerpo con `200 OK` e `Idempotency-Replayed: true`, sin duplicar el pago.
2. **Retry con exponential backoff y liberación limpia de timer:** `retry(ctx, attempts, delay, op)` duplica la espera en cada fallo (`delay << attempt`), utiliza `time.NewTimer` (deteniéndolo y drenándolo si `ctx.Done()` ocurre antes) y aborta de inmediato si el contexto se cancela.
3. **Circuit Breaker determinista:** `breaker.call(now, op)` recibe `now time.Time` como parámetro para probar transiciones sin `time.Sleep`. Tras `threshold` fallos consecutivos, abre el circuito hasta `openUntil` rechazando llamadas instantáneamente con `errCircuitOpen`; pasado el periodo de enfriamiento, permite probar la recuperación.
4. **Failover secuencial:** intenta destinos en orden de prioridad respetando `ctx.Err()` y retorna en cuanto el primero responde con éxito.

## 3. Casos de uso

- **Deduplicación de cobros y órdenes ante reintentos de red (`POST /payments` + `Idempotency-Key`):** APIs de checkout y recepción de webhooks donde un corte de conexión tras procesar el cargo devuelve la respuesta original cacheada (`200 OK` + `Idempotency-Replayed: true`) en lugar de cobrar dos veces al cliente.
- **Reintentos acotados con retroceso exponencial cancelable (`retry` + `time.NewTimer`):** clientes HTTP/RPC internos que absorben parpadeos breves (`503`, resets TCP) abortando de inmediato y liberando timers en cuanto vence el `context.Context` de la petición entrante.
- **Corte rápido de fallos en cascada (`circuitBreaker` determinista):** llamadas hacia pasarelas externas de antifraude, correo o KYC que al acumular fallos consecutivos abren el circuito (`errCircuitOpen`) para no agotar el pool de goroutines esperando timeouts inútiles.
- **Conmutación secuencial entre proveedores o réplicas (`failover`):** consultas de lectura multi-zona o envío de notificaciones que prueban un proveedor secundario automáticamente cuando el primario falla dentro del presupuesto de tiempo del contexto.

## 4. Pensamiento arquitectónico, límites y trade-offs

- **Idempotencia + Retry son inseparables:** un cliente solo puede usar `retry` con seguridad sobre `POST` si el servidor garantiza idempotencia por clave.
- **Riesgo de tormentas de reintentos (*Retry Storms*):** si 1 000 clientes reintentan al mismo milisegundo exacto (`delay << attempt`), golpean en oleadas sincronizadas a la dependencia al recuperarse; en clientes de alto tráfico conviene añadir *jitter* aleatorio y envolver las llamadas dentro de un `circuitBreaker`.
- **Límites del ejemplo:** `paymentStore` vive en memoria sin TTL de claves ni verificación de que el cuerpo de la segunda petición coincida con el de la primera.

## 5. Incorrecto vs Correcto (*Bad vs Good*)

```go
// INCORRECTO: usar time.Sleep fijo en retry ignorando cancelación de context,
// o usar time.After dentro de un bucle largo reteniendo timers en el heap.
for i := 0; i < attempts; i++ {
    if op() == nil { return nil }
    time.Sleep(time.Second) // Ignora ctx.Done(): la goroutine sigue bloqueada aunque el cliente ya colgó.
}

// CORRECTO: esperar con select entre ctx.Done() y un time.NewTimer detenido explícitamente.
timer := time.NewTimer(delay << attempt)
select {
case <-ctx.Done():
    if !timer.Stop() { <-timer.C }
    return ctx.Err()
case <-timer.C:
}
```

### Errores frecuentes
- Reintentar errores permanentes de validación (`400 Bad Request`, `401 Unauthorized`) que jamás tendrán éxito al repetirse.
- No limitar `attempts` (reintentos infinitos que agotan todas las goroutines del servidor).

## 6. Cuándo usarlo / Cuándo evitarlo

- **Usar Idempotency-Key:** en toda operación mutadora no naturalmente idempotente (`POST`) expuesta a clientes de red.
- **Usar Retry + Circuit Breaker:** ante fallos transitorios de red/503 acotados por el deadline del `context.Context`.
- **Evitar Retry:** cuando el presupuesto restante del deadline del contexto ya es insuficiente para completar un nuevo intento.

## 7. Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
go test -v -cover ./13-resilience-scalability/resilient-api
go run ./13-resilience-scalability/resilient-api
```

Escucha en `:8083` (`GET /health` y `POST /payments` con cabecera `Idempotency-Key`).

## 8. Relacionado y referencias bibliográficas

- **Relacionado con:** [Descubrimiento y round-robin](../../09-distributed-systems/service-discovery/README.md) y [Worker pool y cancelación](../../04-concurrency/worker-pool/README.md).
- **Libros de referencia ([catálogo](../../references/books.md)):**
  - **Libro 07 — *Cloud Native Go***: Cap. 4 (*Stability patterns: Circuit breaker, Retry, Timeout*), Cap. 5 (*Idempotence*) y Cap. 9 (*Cascading failures, Backoff algorithms, Health checks*).
  - **Libro 06 — *100 Go Mistakes***: Cap. 09 (`time.After` y gestión de timers) y Cap. 10 (*Time-dependent testing without sleeps*).
  - **Libro 05 — *Designing Data-Intensive Applications***: Cap. 08 y Cap. 09 (*Idempotency & network timeouts*).
