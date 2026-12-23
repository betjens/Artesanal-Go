// ES: Diseño de memoria orientado a caché: Array of Structs (AoS) frente a Struct of Arrays (SoA) y relleno contra false sharing.
// EN: Cache-oriented memory layout: Array of Structs (AoS) versus Struct of Arrays (SoA) and cache-line padding against false sharing.
package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

// ES: OrderAoS mezcla un campo caliente de 8 bytes con 120 bytes fríos desperdiciando ancho de banda de caché.
// EN: OrderAoS mixes an 8-byte hot field with 120 cold bytes, wasting CPU cache-line bandwidth during scans.
type OrderAoS struct {
	AmountCents int64
	ColdNotes   [120]byte
}

// ES: OrdersSoA separa los montos calientes en un slice contiguo donde caben 8 int64 por línea de caché de 64 bytes.
// EN: OrdersSoA packs hot amounts into a contiguous slice fitting eight int64 values per 64-byte cache line.
type OrdersSoA struct {
	Amounts   []int64
	ColdNotes [][120]byte
}

// ES: SumAoS acumula el campo caliente recorriendo estructuras anchas con baja densidad en caché.
// EN: SumAoS accumulates the hot field by striding across wide structs with low cache density.
func SumAoS(orders []OrderAoS) int64 {
	var total int64
	for i := range orders {
		total += orders[i].AmountCents
	}
	return total
}

// ES: SumSoA acumula el slice contiguo de montos maximizando el aprovechamiento de cada línea de caché.
// EN: SumSoA accumulates the contiguous amounts slice, maximizing cache-line utilization.
func SumSoA(orders OrdersSoA) int64 {
	var total int64
	for _, amount := range orders.Amounts {
		total += amount
	}
	return total
}

// ES: SharedLineCounters coloca dos contadores atómicos adyacentes en la misma línea de caché provocando false sharing.
// EN: SharedLineCounters places two atomic counters next to each other on the same cache line, causing false sharing.
type SharedLineCounters struct {
	a atomic.Uint64
	b atomic.Uint64
}

// ES: PaddedCounters inserta 56 bytes de relleno (8B + 56B = 64B) para aislar cada contador en su propia línea de caché.
// EN: PaddedCounters inserts 56 bytes of padding (8B + 56B = 64B) to isolate each atomic counter on its own cache line.
type PaddedCounters struct {
	a atomic.Uint64
	// ES: Relleno explícito de 56 bytes para completar una línea de caché estándar de 64 bytes.
	// EN: Explicit 56-byte padding to complete a standard 64-byte CPU cache line.
	pad [56]byte
	b   atomic.Uint64
}

// ES: RunSharedCounters incrementa concurrentemente dos contadores que compiten por la misma línea de caché.
// EN: RunSharedCounters concurrently increments two atomic counters contending on the same cache line.
func RunSharedCounters(iterations int) uint64 {
	var counters SharedLineCounters
	var wg sync.WaitGroup
	// ES: Lanza dos goroutines actualizando campos adyacentes y espera su finalización.
	// EN: Launch two goroutines updating adjacent atomic fields and wait for both to finish.
	wg.Add(2)
	go func() {
		defer wg.Done()
		for range iterations {
			counters.a.Add(1)
		}
	}()
	go func() {
		defer wg.Done()
		for range iterations {
			counters.b.Add(1)
		}
	}()
	wg.Wait()
	return counters.a.Load() + counters.b.Load()
}

// ES: RunPaddedCounters ejecuta la misma carga atómica concurrente eliminando la invalidación cruzada de caché.
// EN: RunPaddedCounters executes the identical concurrent atomic workload without cross-core false sharing.
func RunPaddedCounters(iterations int) uint64 {
	var counters PaddedCounters
	var wg sync.WaitGroup
	// ES: Cada goroutine escribe en una línea de caché distinta gracias al campo pad de 56 bytes.
	// EN: Each goroutine writes to a separate cache line thanks to the 56-byte pad field.
	wg.Add(2)
	go func() {
		defer wg.Done()
		for range iterations {
			counters.a.Add(1)
		}
	}()
	go func() {
		defer wg.Done()
		for range iterations {
			counters.b.Add(1)
		}
	}()
	wg.Wait()
	return counters.a.Load() + counters.b.Load()
}

// ES: main verifica que AoS, SoA y los contadores con relleno produzcan resultados coherentes.
// EN: main verifies that AoS, SoA, and padded atomic counters produce consistent totals.
func main() {
	aos := []OrderAoS{{AmountCents: 100}, {AmountCents: 250}}
	soa := OrdersSoA{Amounts: []int64{100, 250}}
	fmt.Printf("aos=%d soa=%d padded-counts=%d\n", SumAoS(aos), SumSoA(soa), RunPaddedCounters(1000))
}
