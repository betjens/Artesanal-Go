package main

import "fmt"

// Number restringe el parametro de tipo a enteros y flotantes, incluyendo tipos definidos subyacentes (~).
type Number interface {
	~int | ~int64 | ~float64
}

// Cents es un tipo definido sobre int64; satisface Number gracias al operador de aproximacion `~int64`.
type Cents int64

// SumNumbers acumula cualquier slice cuyo tipo satisfaga Number con seguridad estatica y sin reflection.
func SumNumbers[N Number](values []N) N {
	var total N
	for _, value := range values {
		total += value
	}
	return total
}

// Filter devuelve un nuevo slice con los elementos que cumplen predicate, preservando el tipo concreto T.
func Filter[T any](items []T, predicate func(T) bool) []T {
	result := make([]T, 0)
	for _, item := range items {
		if predicate(item) {
			result = append(result, item)
		}
	}
	return result
}

// Set implementa un conjunto generico en memoria para cualquier tipo comparable (`==` y `!=`).
type Set[T comparable] struct {
	members map[T]struct{}
}

// NewSet crea un conjunto con los elementos iniciales deduplicados.
func NewSet[T comparable](initial ...T) *Set[T] {
	set := &Set[T]{members: make(map[T]struct{}, len(initial))}
	for _, item := range initial {
		set.Add(item)
	}
	return set
}

// Add inserta un elemento en el conjunto.
func (set *Set[T]) Add(item T) {
	set.members[item] = struct{}{}
}

// Contains informa si el elemento pertenece al conjunto en O(1) esperado.
func (set *Set[T]) Contains(item T) bool {
	_, ok := set.members[item]
	return ok
}

// Len devuelve la cardinalidad actual del conjunto.
func (set *Set[T]) Len() int {
	return len(set.members)
}

func main() {
	prices := []Cents{250, 500, 150}
	expensive := Filter(prices, func(c Cents) bool { return c >= 200 })
	tags := NewSet("go", "generics", "go")
	fmt.Printf("total=%d expensive=%v unique-tags=%d\n", SumNumbers(prices), expensive, tags.Len())
}
