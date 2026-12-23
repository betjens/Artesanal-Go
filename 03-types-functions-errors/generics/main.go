// ES: Genericos en Go: restricciones con aproximacion de tipo subyacente (~), funciones genericas y Set[T comparable].
// EN: Go generics: underlying-type approximation constraints (~), generic functions, and Set[T comparable].
package main

import "fmt"

// ES: Number restringe el parametro de tipo a enteros y flotantes, incluyendo tipos definidos subyacentes (~).
// EN: Number constrains the type parameter to integers and floats, including defined underlying types (~).
type Number interface {
	~int | ~int64 | ~float64
}

// ES: Cents es un tipo definido sobre int64 que satisface Number gracias al operador de aproximacion ~int64.
// EN: Cents is a defined type over int64 that satisfies Number via the ~int64 approximation token.
type Cents int64

// ES: SumNumbers acumula cualquier slice cuyo tipo satisfaga Number con seguridad estatica y sin reflection.
// EN: SumNumbers sums any slice whose element type satisfies Number with static type safety and no reflection.
func SumNumbers[N Number](values []N) N {
	var total N
	for _, value := range values {
		total += value
	}
	return total
}

// ES: Filter devuelve un nuevo slice con los elementos que cumplen predicate preservando el tipo concreto T.
// EN: Filter returns a new slice containing elements matching predicate while preserving the concrete type T.
func Filter[T any](items []T, predicate func(T) bool) []T {
	result := make([]T, 0)
	for _, item := range items {
		if predicate(item) {
			result = append(result, item)
		}
	}
	return result
}

// ES: Set implementa un conjunto generico en memoria para cualquier tipo comparable con == y !=.
// EN: Set implements an in-memory generic set for any type comparable with == and !=.
type Set[T comparable] struct {
	// ES: members usa struct{} de cero bytes para almacenar claves unicas sin sobrecarga de valor.
	// EN: members uses zero-byte struct{} values to store unique keys without value overhead.
	members map[T]struct{}
}

// ES: NewSet crea un conjunto con los elementos iniciales deduplicados.
// EN: NewSet creates a set populated with deduplicated initial elements.
func NewSet[T comparable](initial ...T) *Set[T] {
	set := &Set[T]{members: make(map[T]struct{}, len(initial))}
	for _, item := range initial {
		set.Add(item)
	}
	return set
}

// ES: Add inserta un elemento en el conjunto.
// EN: Add inserts an element into the set.
func (set *Set[T]) Add(item T) {
	set.members[item] = struct{}{}
}

// ES: Contains informa si el elemento pertenece al conjunto en tiempo constante esperado O(1).
// EN: Contains reports whether the element belongs to the set in expected O(1) constant time.
func (set *Set[T]) Contains(item T) bool {
	_, ok := set.members[item]
	return ok
}

// ES: Len devuelve la cardinalidad actual del conjunto.
// EN: Len returns the current cardinality of the set.
func (set *Set[T]) Len() int {
	return len(set.members)
}

// ES: main ejecuta SumNumbers, Filter y Set sobre tipos definidos y strings.
// EN: main runs SumNumbers, Filter, and Set across defined types and strings.
func main() {
	// ES: Filtramos precios en centavos, deduplicamos etiquetas e imprimimos los agregados.
	// EN: Filter prices in cents, deduplicate tags, and print the aggregated results.
	prices := []Cents{250, 500, 150}
	expensive := Filter(prices, func(c Cents) bool { return c >= 200 })
	tags := NewSet("go", "generics", "go")
	fmt.Printf("total=%d expensive=%v unique-tags=%d\n", SumNumbers(prices), expensive, tags.Len())
}
