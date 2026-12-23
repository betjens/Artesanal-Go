// ES: Paquete main que implementa un registro concurrente de descubrimiento de servicios con rotacion round-robin.
// EN: Package main implementing a concurrent service discovery registry with round-robin endpoint rotation.
package main

import (
	"errors"
	"fmt"
	"slices"
	"sync"
)

// ES: errEmptyEndpoint indica que no se permite registrar una direccion de servicio vacia.
// EN: errEmptyEndpoint indicates that registering an empty service endpoint string is rejected.
var errEmptyEndpoint = errors.New("endpoint must not be empty")

// ES: Registry mantiene una lista deduplicada de endpoints activos y un cursor round-robin protegido por mutex.
// EN: Registry maintains a deduplicated list of active endpoints and a mutex-guarded round-robin cursor.
type Registry struct {
	mu        sync.Mutex
	endpoints []string
	next      int
}

// ES: Register agrega un endpoint no vacio al registro ignorando duplicados de forma idempotente.
// EN: Register adds a non-empty endpoint to the registry while idempotently ignoring duplicates.
func (registry *Registry) Register(endpoint string) error {
	if endpoint == "" {
		return errEmptyEndpoint
	}

	// ES: Protegemos la verificacion de existencia y la insercion bajo exclusion mutua.
	// EN: Guard both the duplicate check and slice append under mutual exclusion.
	registry.mu.Lock()
	defer registry.mu.Unlock()
	if slices.Contains(registry.endpoints, endpoint) {
		return nil
	}
	registry.endpoints = append(registry.endpoints, endpoint)
	return nil
}

// ES: Remove da de baja un endpoint existente ajustando el cursor next para no saltar ni desbordar indices.
// EN: Remove deregisters an existing endpoint while adjusting the next cursor to avoid skipping or out-of-bounds access.
func (registry *Registry) Remove(endpoint string) {
	registry.mu.Lock()
	defer registry.mu.Unlock()
	// ES: Localizamos el endpoint eliminado y reajustamos el cursor circular segun su posicion relativa.
	// EN: Locate the removed endpoint and readjust the circular cursor based on its relative position.
	for index, current := range registry.endpoints {
		if current == endpoint {
			registry.endpoints = append(registry.endpoints[:index], registry.endpoints[index+1:]...)
			if len(registry.endpoints) == 0 {
				registry.next = 0
				return
			}
			if index < registry.next {
				registry.next--
			}
			if registry.next >= len(registry.endpoints) {
				registry.next = 0
			}
			return
		}
	}
}

// ES: Next devuelve el siguiente endpoint disponible en orden circular o false si el registro esta vacio.
// EN: Next returns the next available endpoint in circular order or false when the registry is empty.
func (registry *Registry) Next() (string, bool) {
	registry.mu.Lock()
	defer registry.mu.Unlock()
	// ES: Si hay instancias registradas, devolvemos la actual y avanzamos el indice modulo N.
	// EN: When instances are registered, return the current one and advance the index modulo N.
	if len(registry.endpoints) == 0 {
		return "", false
	}
	endpoint := registry.endpoints[registry.next]
	registry.next = (registry.next + 1) % len(registry.endpoints)
	return endpoint, true
}

// ES: main registra dos instancias de servicio y muestra tres resoluciones consecutivas en turno round-robin.
// EN: main registers two service instances and prints three consecutive round-robin resolutions.
func main() {
	// ES: Damos de alta dos nodos y consultamos tres rutas seguidas.
	// EN: Register two nodes and resolve three routes in a row.
	var registry Registry
	_ = registry.Register("service-a")
	_ = registry.Register("service-b")
	for range 3 {
		if endpoint, found := registry.Next(); found {
			fmt.Println("route:", endpoint)
		}
	}
}
