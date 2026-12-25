# Contador sincronizado (`safe-counter`)

> 🌐 **Idioma / Language:** **Español** | [English](README.en.md)

## 1. Definición y por qué existe

Cuando dos o más goroutines acceden concurrentemente a la misma ubicación de memoria y al menos una realiza una escritura sin sincronización, se produce una **condición de carrera de datos (*data race*)** con resultados indefinidos o corruptos (`counter.value++` no es una operación atómica: lee, suma y escribe en pasos separados). Esta unidad demuestra cómo combinar **`sync.Mutex`** (exclusión mutua sobre el estado) y **`sync.WaitGroup`** (coordinación de finalización de goroutines).

## 2. Modelo mental y cómo funciona

- **`sync.Mutex` protege datos, no código:** en [main.go](main.go), `Counter` encapsula `mu sync.Mutex` junto al campo `value int` en el mismo struct. Tanto `Add()` (escritura) como `Value()` (lectura) adquieren el mismo cerrojo y garantizan su liberación con `defer counter.mu.Unlock()`, estableciendo una relación *happens-before* según el modelo de memoria de Go.
- **`sync.WaitGroup` coordina ciclo de vida:** `workers.Add(1)` se ejecuta **antes** de lanzar cada goroutine (`go func()`), `defer workers.Done()` se registra al inicio de la goroutine y `workers.Wait()` bloquea hasta que el contador llega a cero.

## 3. Casos de uso

- **Exclusión mutua sobre estado en memoria (`sync.Mutex`):** tablas de sesiones HTTP ([session-cookie](../../11-web-development/session-cookie/README.md)), registros dinámicos de instancias ([service-discovery](../../09-distributed-systems/service-discovery/README.md)), ventanas de *rate limiting* por cliente y particiones clave-valor ([cloud-native-kv](../../projects/cloud-native-kv/README.md)).
- **Sincronización de finalización por lotes (`sync.WaitGroup` / `wg.Go`):** esperar a que terminen $N$ workers de indexación, envío de notificaciones o validación paralela de fragmentos antes de consolidar el resumen final o cerrar recursos.

## 4. Pensamiento arquitectónico y trade-offs

- **Encapsulación de la sincronización:** el llamador nunca debe bloquear un mutex externo antes de invocar `counter.Add()`. El tipo propietario del estado debe ocultar su mutex privado para impedir olvidos o *deadlocks* por orden inconsistente de bloqueos.
- **`sync.Mutex` vs `sync/atomic` vs Canales:** para un único entero simple, `atomic.Int64` ofrece menor sobrecarga sin cerrojo; sin embargo, `sync.Mutex` es la herramienta indispensable en cuanto necesitas mantener invariantes coherentes entre **múltiples campos o un `map`**. Los canales se reservan para coordinar flujo de trabajo entre goroutines, no para envolver un simple contador.

## 5. Incorrecto vs Correcto (*Bad vs Good*)

```go
// INCORRECTO: llamar wg.Add(1) dentro de la goroutine y leer value sin tomar el mutex.
for i := 0; i < 4; i++ {
    go func() {
        workers.Add(1) // Carrera: Wait() en main puede ejecutarse antes de este Add(1).
        defer workers.Done()
        counter.Add()
    }()
}
fmt.Println(counter.value) // Data race si otra goroutine sigue escribiendo o sin sincronizar.

// CORRECTO: wg.Add(1) en la goroutine padre antes de `go` y lecturas protegidas por Value().
for i := 0; i < 4; i++ {
    workers.Add(1)
    go func() {
        defer workers.Done()
        counter.Add()
    }()
}
workers.Wait()
fmt.Println(counter.Value())
```

### Errores frecuentes
- Pasar `Counter` por valor (`func (c Counter) Add()`) copiando `sync.Mutex`: cada llamada bloquearía una copia distinta sin proteger nada (`go vet` detecta copias de `sync.Mutex`).
- Creer que `WaitGroup` por sí solo evita data races mientras las goroutines escriben simultáneamente sobre la misma variable.

## 6. Cuándo usarlo / Cuándo evitarlo

- **Usarlo:** siempre que varias goroutines muten y consulten una estructura compartida en memoria.
- **Evitarlo:** no mantengas un `Mutex` bloqueado mientras realizas llamadas lentas de red o disco; copia los datos necesarios bajo el cerrojo, libéralo y ejecuta la E/S fuera de la sección crítica.

## 7. Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
go run ./04-concurrency/safe-counter
go test -v ./04-concurrency/safe-counter
```

*(Con compilador C disponible o en [GitHub Actions CI](../../.github/workflows/ci.yml): `go test -race ./04-concurrency/safe-counter`).*

Salida esperada:

```text
counter: 400
```

## 8. Relacionado y referencias bibliográficas

- **Prerrequisito:** [Arrays, slices, maps y punteros](../../02-data-structures-memory/collections/README.md).
- **Siguiente paso:** [Worker pool y cancelación](../worker-pool/README.md).
- **Libros de referencia ([catálogo](../../references/books.md)):**
  - **Libro 02 — *Concurrency in Go***: Cap. 01 (*Race conditions, Atomicity, Memory synchronization*) y Cap. 03 (*WaitGroup, Mutex*).
  - **Libro 01 — *Learning Go***: Cap. 12 (*Mutexes, WaitGroups, Channels vs mutexes*).
  - **Libro 06 — *100 Go Mistakes***: Cap. 07 (*Data races, Go memory model*) y Cap. 08 (*WaitGroup misuse, Copying synchronization primitives*).
