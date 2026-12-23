// ES: Primitivas clásicas del paquete sync: RWMutex para lecturas frecuentes, Once para carga perezosa y Cond para difusión.
// EN: Classic sync package primitives: RWMutex for read-heavy maps, Once for lazy initialization, and Cond for broadcast signaling.
package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

// ES: FeatureTable usa sync.RWMutex para permitir múltiples lectores simultáneos con escrituras infrecuentes.
// EN: FeatureTable uses sync.RWMutex to allow concurrent readers alongside infrequent writes.
type FeatureTable struct {
	mu    sync.RWMutex
	flags map[string]bool
}

// ES: NewFeatureTable construye una tabla de indicadores de funcionalidad lista para uso concurrente.
// EN: NewFeatureTable constructs an initialized feature-flag table ready for concurrent access.
func NewFeatureTable() *FeatureTable {
	return &FeatureTable{flags: make(map[string]bool)}
}

// ES: Enabled consulta un flag adquiriendo un cerrojo compartido de solo lectura (RLock).
// EN: Enabled queries a flag by acquiring a shared read lock (RLock).
func (table *FeatureTable) Enabled(name string) bool {
	table.mu.RLock()
	defer table.mu.RUnlock()
	return table.flags[name]
}

// ES: Set actualiza un flag adquiriendo un cerrojo exclusivo de escritura (Lock).
// EN: Set updates a flag by acquiring an exclusive write lock (Lock).
func (table *FeatureTable) Set(name string, enabled bool) {
	table.mu.Lock()
	defer table.mu.Unlock()
	table.flags[name] = enabled
}

// ES: LazyCatalog garantiza con sync.Once que la inicialización costosa se ejecute exactamente una vez.
// EN: LazyCatalog uses sync.Once to guarantee expensive initialization runs at most once.
type LazyCatalog struct {
	once      sync.Once
	loadCalls atomic.Int32
	items     []string
}

// ES: Items inicializa el catálogo en la primera llamada y reutiliza el slice cargado en invocaciones posteriores.
// EN: Items initializes the catalog on the first call and reuses the loaded slice on subsequent calls.
func (catalog *LazyCatalog) Items() []string {
	catalog.once.Do(func() {
		catalog.loadCalls.Add(1)
		catalog.items = []string{"stdlib", "concurrency", "testing"}
	})
	return catalog.items
}

// ES: LoadCount devuelve cuántas veces se ejecutó realmente la función de carga interna.
// EN: LoadCount returns how many times the underlying load callback actually executed.
func (catalog *LazyCatalog) LoadCount() int32 {
	return catalog.loadCalls.Load()
}

// ES: ReadyGate emplea sync.Cond para despertar a todas las goroutines en espera mediante Broadcast.
// EN: ReadyGate uses sync.Cond to wake all waiting goroutines simultaneously via Broadcast.
type ReadyGate struct {
	mu    sync.Mutex
	cond  *sync.Cond
	ready bool
}

// ES: NewReadyGate enlaza una nueva variable de condición sync.Cond con el mutex interno de la compuerta.
// EN: NewReadyGate binds a new sync.Cond condition variable to the gate's internal mutex.
func NewReadyGate() *ReadyGate {
	gate := &ReadyGate{}
	gate.cond = sync.NewCond(&gate.mu)
	return gate
}

// ES: Wait suspende la goroutine liberando atómicamente el mutex y reevalúa el predicado en bucle al despertar.
// EN: Wait suspends the goroutine while atomically releasing the mutex and rechecks the predicate in a loop on wakeup.
func (gate *ReadyGate) Wait() {
	gate.mu.Lock()
	for !gate.ready {
		gate.cond.Wait()
	}
	gate.mu.Unlock()
}

// ES: Open marca la condición como lista bajo el mutex y despierta a todos los consumidores con Broadcast.
// EN: Open marks the condition ready under the mutex and wakes every waiting consumer via Broadcast.
func (gate *ReadyGate) Open() {
	// ES: Actualiza el estado compartido bajo bloqueo antes de emitir la notificación global.
	// EN: Mutate shared predicate state under the lock before broadcasting the global wakeup signal.
	gate.mu.Lock()
	gate.ready = true
	gate.mu.Unlock()
	gate.cond.Broadcast()
}

// ES: main ejercita FeatureTable, LazyCatalog y ReadyGate mostrando sus invariantes principales.
// EN: main exercises FeatureTable, LazyCatalog, and ReadyGate while printing their key invariants.
func main() {
	features := NewFeatureTable()
	features.Set("fast-path", true)

	// ES: Invoca Items dos veces para confirmar que sync.Once solo carga el catálogo una vez.
	// EN: Call Items twice to confirm sync.Once loads the catalog only a single time.
	var catalog LazyCatalog
	_ = catalog.Items()
	_ = catalog.Items()

	gate := NewReadyGate()
	gate.Open()
	gate.Wait()

	fmt.Printf("fast-path=%t loads=%d items=%d\n", features.Enabled("fast-path"), catalog.LoadCount(), len(catalog.Items()))
}
