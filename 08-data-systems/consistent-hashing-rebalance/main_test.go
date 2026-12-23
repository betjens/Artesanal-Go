// ES: Pruebas unitarias de rebalanceo minimo con Consistent Hashing y mitigacion de hotspots por key-salting.
// EN: Unit tests for minimal rebalancing with Consistent Hashing and hot-spot mitigation via key salting.
package main

import (
	"strconv"
	"testing"
)

// ES: TestConsistentHashingMovesFarFewerKeysThanModulo comprueba empiricamente la reduccion de movimiento al escalar nodos.
// EN: TestConsistentHashingMovesFarFewerKeysThanModulo empirically verifies reduced key movement when scaling nodes.
func TestConsistentHashingMovesFarFewerKeysThanModulo(t *testing.T) {
	// ES: Configuramos clusters de 4 y 5 nodos con 128 vnodes por nodo fisico.
	// EN: Configure 4-node and 5-node clusters with 128 vnodes per physical node.
	nodes4 := []string{"node-a", "node-b", "node-c", "node-d"}
	nodes5 := []string{"node-a", "node-b", "node-c", "node-d", "node-e"}

	ring4 := NewConsistentHashRing(128, nodes4...)
	ring5 := NewConsistentHashRing(128, nodes5...)

	// ES: Evaluamos 2000 claves midiendo relocalizaciones en ambos algoritmos.
	// EN: Evaluate 2000 keys measuring relocations across both algorithms.
	const total = 2000
	movedModulo := 0
	movedRing := 0
	for i := range total {
		key := "item-" + strconv.Itoa(i)
		if ModuloNode(nodes4, key) != ModuloNode(nodes5, key) {
			movedModulo++
		}
		if ring4.NodeFor(key) != ring5.NodeFor(key) {
			movedRing++
		}
	}

	// ES: Teoria: mod N mueve ~4/5 (80%) de las claves, mientras Consistent Hashing mueve solo ~1/5 (20%).
	// EN: Theory: mod N moves ~4/5 (80%) of keys, whereas Consistent Hashing moves only ~1/5 (20%).
	if movedModulo < 1200 {
		t.Fatalf("expected modulo sharding to move majority of keys, moved %d/%d", movedModulo, total)
	}
	if movedRing > 650 || movedRing >= movedModulo/2 {
		t.Fatalf("expected consistent ring to move ~20%% of keys, moved %d/%d (modulo=%d)", movedRing, total, movedModulo)
	}
}

// ES: TestHotKeySplitterDistributesWritesAndAggregatesReads verifica el reparto de escrituras y la suma consistente al leer.
// EN: TestHotKeySplitterDistributesWritesAndAggregatesReads verifies write distribution and consistent read aggregation.
func TestHotKeySplitterDistributesWritesAndAggregatesReads(t *testing.T) {
	// ES: Repartimos 40 incrementos de una clave viral sobre 4 shards independientes.
	// EN: Spread 40 increments of a viral key across 4 independent shards.
	splitter := NewHotKeySplitter(4)
	usedSubKeys := make(map[string]bool)
	for req := range 40 {
		subKey := splitter.AddIncrement("viral-post-99", req, 1)
		usedSubKeys[subKey] = true
	}
	// ES: Confirmamos que los 4 shards recibieron trafico y que la lectura agregada suma 40.
	// EN: Confirm that all 4 shards received traffic and the aggregated read equals 40.
	if len(usedSubKeys) != 4 {
		t.Fatalf("expected writes spread across 4 sub-keys, got %d", len(usedSubKeys))
	}
	if total := splitter.ReadTotal("viral-post-99"); total != 40 {
		t.Fatalf("ReadTotal = %d, want 40", total)
	}
}
