package main

import (
	"fmt"
	"hash/fnv"
	"sort"
	"strconv"
)

func hash32(text string) uint32 {
	h := fnv.New32a()
	_, _ = h.Write([]byte(text))
	return h.Sum32()
}

// ModuloNode elige nodo mediante `hash(key) % len(nodes)`: simple, pero mueve ~(N-1)/N claves al cambiar N!
func ModuloNode(nodes []string, key string) string {
	if len(nodes) == 0 {
		return ""
	}
	return nodes[int(hash32(key)%uint32(len(nodes)))]
}

type ringEntry struct {
	point uint32
	node  string
}

// ConsistentHashRing distribuye nodos virtuales (vnodes) en un anillo de 32 bits para minimizar rebalanceo.
type ConsistentHashRing struct {
	vnodes int
	ring   []ringEntry
}

// NewConsistentHashRing construye un anillo con `vnodes` puntos virtuales por nodo fisico.
func NewConsistentHashRing(vnodes int, nodes ...string) *ConsistentHashRing {
	if vnodes < 1 {
		vnodes = 64
	}
	r := &ConsistentHashRing{vnodes: vnodes}
	for _, n := range nodes {
		r.AddNode(n)
	}
	return r
}

// AddNode inserta los nodos virtuales del nuevo miembro y reordena el anillo.
func (r *ConsistentHashRing) AddNode(node string) {
	for v := 0; v < r.vnodes; v++ {
		point := hash32(node + "#" + strconv.Itoa(v))
		r.ring = append(r.ring, ringEntry{point: point, node: node})
	}
	sort.Slice(r.ring, func(i, j int) bool {
		if r.ring[i].point == r.ring[j].point {
			return r.ring[i].node < r.ring[j].node
		}
		return r.ring[i].point < r.ring[j].point
	})
}

// NodeFor busca en sentido horario el primer vnode con `point >= hash(key)`, envolviendo al indice 0 al final.
func (r *ConsistentHashRing) NodeFor(key string) string {
	if len(r.ring) == 0 {
		return ""
	}
	target := hash32(key)
	idx := sort.Search(len(r.ring), func(i int) bool { return r.ring[i].point >= target })
	if idx == len(r.ring) {
		idx = 0
	}
	return r.ring[idx].node
}

// HotKeySplitter mitiga hotspots (celebrity keys) dividiendo escrituras en `shards` subclaves `key#0..key#(k-1)`
// y sumando todas las subclaves al leer (DDIA Cap. 07 — Skewed Workloads and Relieving Hot Spots).
type HotKeySplitter struct {
	shards int
	counts map[string]int64
}

// NewHotKeySplitter inicializa un contador sharded para claves muy calientes.
func NewHotKeySplitter(shards int) *HotKeySplitter {
	if shards < 1 {
		shards = 4
	}
	return &HotKeySplitter{shards: shards, counts: make(map[string]int64)}
}

// AddIncrement reparte escrituras de una misma clave caliente usando `writerSeed` (p. ej. ID de peticion).
func (splitter *HotKeySplitter) AddIncrement(hotKey string, writerSeed int, delta int64) string {
	slot := writerSeed % splitter.shards
	if slot < 0 {
		slot = -slot
	}
	shardedKey := hotKey + "#" + strconv.Itoa(slot)
	splitter.counts[shardedKey] += delta
	return shardedKey
}

// ReadTotal reconstruye el valor total agregando las `shards` subclaves de la clave caliente.
func (splitter *HotKeySplitter) ReadTotal(hotKey string) int64 {
	var total int64
	for slot := 0; slot < splitter.shards; slot++ {
		total += splitter.counts[hotKey+"#"+strconv.Itoa(slot)]
	}
	return total
}

func main() {
	n4 := []string{"n1", "n2", "n3", "n4"}
	n5 := []string{"n1", "n2", "n3", "n4", "n5"}
	ring4 := NewConsistentHashRing(64, n4...)
	ring5 := NewConsistentHashRing(64, n5...)

	modMoved, ringMoved := 0, 0
	const totalKeys = 1000
	for i := 0; i < totalKeys; i++ {
		k := "user:" + strconv.Itoa(i)
		if ModuloNode(n4, k) != ModuloNode(n5, k) {
			modMoved++
		}
		if ring4.NodeFor(k) != ring5.NodeFor(k) {
			ringMoved++
		}
	}
	fmt.Printf("moved(4->5 of %d): modN=%d ring=%d\n", totalKeys, modMoved, ringMoved)
}
