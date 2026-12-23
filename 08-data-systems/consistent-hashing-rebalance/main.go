// ES: Paquete main que contrasta particionamiento `hash % N` frente a Consistent Hashing con vnodes y mitigacion de hot keys.
// EN: Package main contrasting `hash % N` partitioning against Consistent Hashing with vnodes and hot-key splitting.
package main

import (
	"fmt"
	"hash/fnv"
	"sort"
	"strconv"
)

// ES: hash32 calcula un hash FNV-1a determinista de 32 bits para cualquier cadena.
// EN: hash32 computes a deterministic 32-bit FNV-1a hash for any string.
func hash32(text string) uint32 {
	h := fnv.New32a()
	_, _ = h.Write([]byte(text))
	return h.Sum32()
}

// ES: ModuloNode selecciona nodo mediante hash(key) % len(nodes), provocando movimiento masivo al cambiar N.
// EN: ModuloNode picks a node via hash(key) % len(nodes), causing massive key movement whenever N changes.
func ModuloNode(nodes []string, key string) string {
	if len(nodes) == 0 {
		return ""
	}
	return nodes[int(hash32(key)%uint32(len(nodes)))]
}

// ES: ringEntry asocia una posicion de 32 bits en el anillo con el nodo fisico propietario.
// EN: ringEntry associates a 32-bit position on the ring with its owning physical node.
type ringEntry struct {
	point uint32
	node  string
}

// ES: ConsistentHashRing distribuye nodos virtuales (vnodes) en un anillo de 32 bits para minimizar el rebalanceo.
// EN: ConsistentHashRing distributes virtual nodes (vnodes) across a 32-bit ring to minimize rebalancing movement.
type ConsistentHashRing struct {
	vnodes int
	ring   []ringEntry
}

// ES: NewConsistentHashRing construye un anillo consistente con vnodes puntos virtuales por cada nodo fisico.
// EN: NewConsistentHashRing constructs a consistent hash ring with vnodes virtual points per physical node.
func NewConsistentHashRing(vnodes int, nodes ...string) *ConsistentHashRing {
	if vnodes < 1 {
		vnodes = 64
	}
	// ES: Inicializamos el anillo e insertamos cada nodo fisico recibido.
	// EN: Initialize the ring and insert every provided physical node.
	r := &ConsistentHashRing{vnodes: vnodes}
	for _, n := range nodes {
		r.AddNode(n)
	}
	return r
}

// ES: AddNode inserta los nodos virtuales del nuevo miembro y mantiene el anillo ordenado por posicion.
// EN: AddNode inserts the new member's virtual nodes and keeps the ring sorted by hash position.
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

// ES: NodeFor busca en sentido horario el primer vnode con point >= hash(key), envolviendo al indice 0 al final.
// EN: NodeFor searches clockwise for the first vnode with point >= hash(key), wrapping around to index 0 at the end.
func (r *ConsistentHashRing) NodeFor(key string) string {
	if len(r.ring) == 0 {
		return ""
	}
	// ES: Localizamos la posicion del vnode mediante busqueda binaria circular sobre el anillo.
	// EN: Locate the vnode position via circular binary search on the ring.
	target := hash32(key)
	idx := sort.Search(len(r.ring), func(i int) bool { return r.ring[i].point >= target })
	if idx == len(r.ring) {
		idx = 0
	}
	return r.ring[idx].node
}

// ES: HotKeySplitter mitiga hotspots dividiendo escrituras en subclaves saladas y agregandolas al leer.
// EN: HotKeySplitter mitigates hot spots by splitting writes across salted sub-keys and aggregating them on read.
type HotKeySplitter struct {
	shards int
	counts map[string]int64
}

// ES: NewHotKeySplitter inicializa un divisor de claves calientes con la cantidad indicada de shards.
// EN: NewHotKeySplitter initializes a hot-key splitter with the specified shard count.
func NewHotKeySplitter(shards int) *HotKeySplitter {
	if shards < 1 {
		shards = 4
	}
	return &HotKeySplitter{shards: shards, counts: make(map[string]int64)}
}

// ES: AddIncrement reparte escrituras concurrentes de una clave caliente entre shards usando writerSeed.
// EN: AddIncrement spreads concurrent writes for a hot key across shards using writerSeed.
func (splitter *HotKeySplitter) AddIncrement(hotKey string, writerSeed int, delta int64) string {
	// ES: Normalizamos el slot de shard y acumulamos el delta sobre la subclave salada.
	// EN: Normalize the shard slot and accumulate the delta on the salted sub-key.
	slot := writerSeed % splitter.shards
	if slot < 0 {
		slot = -slot
	}
	shardedKey := hotKey + "#" + strconv.Itoa(slot)
	splitter.counts[shardedKey] += delta
	return shardedKey
}

// ES: ReadTotal reconstruye el total logico sumando todas las subclaves pertenecientes a la clave caliente.
// EN: ReadTotal reconstructs the logical total by summing all sub-keys belonging to the hot key.
func (splitter *HotKeySplitter) ReadTotal(hotKey string) int64 {
	var total int64
	for slot := 0; slot < splitter.shards; slot++ {
		total += splitter.counts[hotKey+"#"+strconv.Itoa(slot)]
	}
	return total
}

// ES: main mide cuantas claves migran al escalar de 4 a 5 nodos con modulo N frente a Consistent Hashing.
// EN: main measures how many keys migrate when scaling from 4 to 5 nodes under modulo N versus Consistent Hashing.
func main() {
	// ES: Construimos topologias de 4 y 5 nodos para ambos esquemas de particionamiento.
	// EN: Build 4-node and 5-node topologies for both partitioning schemes.
	n4 := []string{"n1", "n2", "n3", "n4"}
	n5 := []string{"n1", "n2", "n3", "n4", "n5"}
	ring4 := NewConsistentHashRing(64, n4...)
	ring5 := NewConsistentHashRing(64, n5...)

	// ES: Contabilizamos cuantas de las 1000 claves cambian de nodo al agregar n5.
	// EN: Count how many out of 1000 keys change ownership when adding n5.
	modMoved, ringMoved := 0, 0
	const totalKeys = 1000
	for i := range totalKeys {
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
