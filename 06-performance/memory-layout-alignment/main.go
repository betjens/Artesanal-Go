package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

// OrderAoS (Array of Structs) mezcla un campo caliente (`AmountCents`) con 120 bytes de metadatos frios.
// En una linea de cache de 64 bytes cabe solo 1 campo caliente por cada ~2 lineas de cache leidas.
type OrderAoS struct {
	AmountCents int64
	ColdNotes   [120]byte
}

// OrdersSoA (Struct of Arrays) agrupa todos los `Amounts` contiguamente en memoria:
// cada linea de cache de 64 bytes carga 8 montos int64 consecutivos sin arrastrar metadatos frios.
type OrdersSoA struct {
	Amounts   []int64
	ColdNotes [][120]byte
}

// SumAoS suma el campo caliente recorriendo el slice de structs anchos.
func SumAoS(orders []OrderAoS) int64 {
	var total int64
	for i := range orders {
		total += orders[i].AmountCents
	}
	return total
}

// SumSoA suma el slice contiguo de montos en OrdersSoA.
func SumSoA(orders OrdersSoA) int64 {
	var total int64
	for _, amount := range orders.Amounts {
		total += amount
	}
	return total
}

// SharedLineCounters ubica dos contadores atomicos adyacentes en la MISMA linea de cache de 64 bytes,
// provocando invalidacion cruzada (false sharing) cuando dos nucleos los incrementan simultaneamente.
type SharedLineCounters struct {
	a atomic.Uint64
	b atomic.Uint64
}

// PaddedCounters separa ambos contadores con 56 bytes de relleno (8B + 56B = 64B),
// garantizando que `a` y `b` residan en lineas de cache independientes.
type PaddedCounters struct {
	a   atomic.Uint64
	pad [56]byte
	b   atomic.Uint64
}

// RunSharedCounters incrementa `a` y `b` en dos goroutines concurrentes.
func RunSharedCounters(iterations int) uint64 {
	var counters SharedLineCounters
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for i := 0; i < iterations; i++ {
			counters.a.Add(1)
		}
	}()
	go func() {
		defer wg.Done()
		for i := 0; i < iterations; i++ {
			counters.b.Add(1)
		}
	}()
	wg.Wait()
	return counters.a.Load() + counters.b.Load()
}

// RunPaddedCounters ejecuta exactamente el mismo trabajo sin false sharing entre lineas de cache.
func RunPaddedCounters(iterations int) uint64 {
	var counters PaddedCounters
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for i := 0; i < iterations; i++ {
			counters.a.Add(1)
		}
	}()
	go func() {
		defer wg.Done()
		for i := 0; i < iterations; i++ {
			counters.b.Add(1)
		}
	}()
	wg.Wait()
	return counters.a.Load() + counters.b.Load()
}

func main() {
	aos := []OrderAoS{{AmountCents: 100}, {AmountCents: 250}}
	soa := OrdersSoA{Amounts: []int64{100, 250}}
	fmt.Printf("aos=%d soa=%d padded-counts=%d\n", SumAoS(aos), SumSoA(soa), RunPaddedCounters(1000))
}
