package main

import (
	"errors"
	"fmt"
	"sync"
)

var errEmptyEndpoint = errors.New("endpoint must not be empty")

// Registry guarda endpoints y selecciona uno por turno bajo un mutex.
type Registry struct {
	mu        sync.Mutex
	endpoints []string
	next      int
}

// Register agrega un endpoint valido si aun no esta registrado.
func (registry *Registry) Register(endpoint string) error {
	if endpoint == "" {
		return errEmptyEndpoint
	}

	registry.mu.Lock()
	defer registry.mu.Unlock()
	for _, current := range registry.endpoints {
		if current == endpoint {
			return nil
		}
	}
	registry.endpoints = append(registry.endpoints, endpoint)
	return nil
}

// Remove elimina un endpoint y mantiene valido el proximo indice.
func (registry *Registry) Remove(endpoint string) {
	registry.mu.Lock()
	defer registry.mu.Unlock()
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

// Next devuelve el siguiente endpoint del ciclo o informa que no hay ninguno.
func (registry *Registry) Next() (string, bool) {
	registry.mu.Lock()
	defer registry.mu.Unlock()
	if len(registry.endpoints) == 0 {
		return "", false
	}
	endpoint := registry.endpoints[registry.next]
	registry.next = (registry.next + 1) % len(registry.endpoints)
	return endpoint, true
}

// main registra dos servicios y muestra el reparto round-robin.
func main() {
	var registry Registry
	_ = registry.Register("service-a")
	_ = registry.Register("service-b")
	for request := 0; request < 3; request++ {
		if endpoint, found := registry.Next(); found {
			fmt.Println("route:", endpoint)
		}
	}
}
