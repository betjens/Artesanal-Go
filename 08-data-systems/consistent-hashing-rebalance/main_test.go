package main

import (
	"strconv"
	"testing"
)

// TestConsistentHashingMovesFarFewerKeysThanModulo comprueba empiricamente la ventaja de rebalanceo.
func TestConsistentHashingMovesFarFewerKeysThanModulo(t *testing.T) {
	nodes4 := []string{"node-a", "node-b", "node-c", "node-d"}
	nodes5 := []string{"node-a", "node-b", "node-c", "node-d", "node-e"}

	ring4 := NewConsistentHashRing(128, nodes4...)
	ring5 := NewConsistentHashRing(128, nodes5...)

	const total = 2000
	movedModulo := 0
	movedRing := 0
	for i := 0; i < total; i++ {
		key := "item-" + strconv.Itoa(i)
		if ModuloNode(nodes4, key) != ModuloNode(nodes5, key) {
			movedModulo++
		}
		if ring4.NodeFor(key) != ring5.NodeFor(key) {
			movedRing++
		}
	}

	// Teoria: mod N mueve ~4/5 = 80% (~1600 claves); Consistent Hashing mueve ~1/5 = 20% (~400 claves).
	if movedModulo < 1200 {
		t.Fatalf("expected modulo sharding to move majority of keys, moved %d/%d", movedModulo, total)
	}
	if movedRing > 650 || movedRing >= movedModulo/2 {
		t.Fatalf("expected consistent ring to move ~20%% of keys, moved %d/%d (modulo=%d)", movedRing, total, movedModulo)
	}
}

// TestHotKeySplitterDistributesWritesAndAggregatesReads verifica mitigacion de hotspots por key-salting.
func TestHotKeySplitterDistributesWritesAndAggregatesReads(t *testing.T) {
	splitter := NewHotKeySplitter(4)
	usedSubKeys := make(map[string]bool)
	for req := 0; req < 40; req++ {
		subKey := splitter.AddIncrement("viral-post-99", req, 1)
		usedSubKeys[subKey] = true
	}
	if len(usedSubKeys) != 4 {
		t.Fatalf("expected writes spread across 4 sub-keys, got %d", len(usedSubKeys))
	}
	if total := splitter.ReadTotal("viral-post-99"); total != 40 {
		t.Fatalf("ReadTotal = %d, want 40", total)
	}
}
