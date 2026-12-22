package main

import "testing"

// TestLSMEngineHandlesUpdatesTombstonesAndCompaction verifica versiones multiples, borrados y merge.
func TestLSMEngineHandlesUpdatesTombstonesAndCompaction(t *testing.T) {
	lsm := NewLSMEngine(2)
	lsm.Put("alpha", "1")
	lsm.Put("beta", "1")  // Dispara Flush 1
	lsm.Put("alpha", "2") // Nueva version en SSTable mas reciente
	lsm.Delete("beta")    // Tombstone sobre beta -> Dispara Flush 2
	lsm.Put("gamma", "3")

	if got, ok := lsm.Get("alpha"); !ok || got != "2" {
		t.Fatalf("Get(alpha) before compact = (%q, %t), want (\"2\", true)", got, ok)
	}
	if _, ok := lsm.Get("beta"); ok {
		t.Fatal("expected deleted key beta to return false via tombstone")
	}
	if lsm.SSTableCount() != 2 {
		t.Fatalf("SSTableCount before compact = %d, want 2", lsm.SSTableCount())
	}

	lsm.Flush()
	lsm.Compact()
	if lsm.SSTableCount() != 1 {
		t.Fatalf("SSTableCount after compact = %d, want 1", lsm.SSTableCount())
	}
	if got, ok := lsm.Get("alpha"); !ok || got != "2" {
		t.Fatalf("Get(alpha) after compact = (%q, %t), want (\"2\", true)", got, ok)
	}
	if _, ok := lsm.Get("beta"); ok {
		t.Fatal("expected purged tombstone key beta to remain absent after compact")
	}
}

// TestSortedPageIndexSplitsPagesAndAnswersRangeQueries verifica division de paginas y escaneo ordenado.
func TestSortedPageIndexSplitsPagesAndAnswersRangeQueries(t *testing.T) {
	idx := NewSortedPageIndex(2)
	for _, pair := range []kvPair{
		{Key: "m", Value: "1"},
		{Key: "a", Value: "2"},
		{Key: "z", Value: "3"},
		{Key: "f", Value: "4"},
		{Key: "a", Value: "2-updated"},
	} {
		idx.Put(pair.Key, pair.Value)
	}

	got := idx.Range("a", "n")
	if len(got) != 3 || got[0].Key != "a" || got[0].Value != "2-updated" || got[1].Key != "f" || got[2].Key != "m" {
		t.Fatalf("Range(a..n) = %+v, want [a=2-updated f=4 m=1]", got)
	}
}
