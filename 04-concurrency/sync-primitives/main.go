package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

// FeatureTable usa sync.RWMutex para permitir multiples lectores simultaneos cuando las escrituras son poco frecuentes.
type FeatureTable struct {
	mu    sync.RWMutex
	flags map[string]bool
}

// NewFeatureTable construye una tabla de flags inicializada.
func NewFeatureTable() *FeatureTable {
	return &FeatureTable{flags: make(map[string]bool)}
}

// Enabled toma un cerrojo compartido de lectura (RLock).
func (table *FeatureTable) Enabled(name string) bool {
	table.mu.RLock()
	defer table.mu.RUnlock()
	return table.flags[name]
}

// Set toma un cerrojo exclusivo de escritura (Lock).
func (table *FeatureTable) Set(name string, enabled bool) {
	table.mu.Lock()
	defer table.mu.Unlock()
	table.flags[name] = enabled
}

// LazyCatalog garantiza con sync.Once que la carga costosa ocurra exactamente una vez bajo acceso concurrente.
type LazyCatalog struct {
	once      sync.Once
	loadCalls atomic.Int32
	items     []string
}

// Items inicializa el catalogo en la primera invocacion y reutiliza el resultado en todas las demas.
func (catalog *LazyCatalog) Items() []string {
	catalog.once.Do(func() {
		catalog.loadCalls.Add(1)
		catalog.items = []string{"stdlib", "concurrency", "testing"}
	})
	return catalog.items
}

// LoadCount informa cuantas veces se ejecuto realmente la funcion de carga.
func (catalog *LazyCatalog) LoadCount() int32 {
	return catalog.loadCalls.Load()
}

// ReadyGate usa sync.Cond para despertar a TODAS las goroutines en espera (`Broadcast`)
// cuando una condicion arbitraria de estado pasa a cumplirse.
type ReadyGate struct {
	mu    sync.Mutex
	cond  *sync.Cond
	ready bool
}

// NewReadyGate enlaza sync.Cond con el mutex interno del gate.
func NewReadyGate() *ReadyGate {
	gate := &ReadyGate{}
	gate.cond = sync.NewCond(&gate.mu)
	return gate
}

// Wait bloquea liberando atomicamente el mutex y reevalua la condicion en un bucle `for` al despertar.
func (gate *ReadyGate) Wait() {
	gate.mu.Lock()
	for !gate.ready {
		gate.cond.Wait()
	}
	gate.mu.Unlock()
}

// Open cambia el estado y notifica con Broadcast a todos los consumidores registrados.
func (gate *ReadyGate) Open() {
	gate.mu.Lock()
	gate.ready = true
	gate.mu.Unlock()
	gate.cond.Broadcast()
}

func main() {
	features := NewFeatureTable()
	features.Set("fast-path", true)

	var catalog LazyCatalog
	_ = catalog.Items()
	_ = catalog.Items()

	gate := NewReadyGate()
	gate.Open()
	gate.Wait()

	fmt.Printf("fast-path=%t loads=%d items=%d\n", features.Enabled("fast-path"), catalog.LoadCount(), len(catalog.Items()))
}
