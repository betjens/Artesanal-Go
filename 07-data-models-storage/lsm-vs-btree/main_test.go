// ES: Pruebas unitarias comparando operaciones LSM-Tree (flush, tombstones, compactacion) e indice paginado B-Tree.
// EN: Unit tests comparing LSM-Tree operations (flush, tombstones, compaction) and B-Tree paged indexing.
package main

import "testing"

// ES: TestLSMEngineHandlesUpdatesTombstonesAndCompaction verifica versiones multiples, borrados con tombstone y compactacion.
// EN: TestLSMEngineHandlesUpdatesTombstonesAndCompaction verifies multiple versions, tombstone deletes, and compaction.
func TestLSMEngineHandlesUpdatesTombstonesAndCompaction(t *testing.T) {
	// ES: Insertamos y borramos claves superando memLimit para generar dos SSTables inmutables.
	// EN: Insert and delete keys exceeding memLimit to generate two immutable SSTables.
	lsm := NewLSMEngine(2)
	lsm.Put("alpha", "1")
	lsm.Put("beta", "1")
	lsm.Put("alpha", "2")
	lsm.Delete("beta")
	lsm.Put("gamma", "3")

	// ES: Verificamos lectura de la version mas reciente y ocultamiento por tombstone antes de compactar.
	// EN: Verify reading the newest version and tombstone masking before compaction.
	if got, ok := lsm.Get("alpha"); !ok || got != "2" {
		t.Fatalf("Get(alpha) before compact = (%q, %t), want (\"2\", true)", got, ok)
	}
	if _, ok := lsm.Get("beta"); ok {
		t.Fatal("expected deleted key beta to return false via tombstone")
	}
	if lsm.SSTableCount() != 2 {
		t.Fatalf("SSTableCount before compact = %d, want 2", lsm.SSTableCount())
	}

	// ES: Volcamos la MemTable restante, compactamos a una sola SSTable y revalidamos lecturas.
	// EN: Flush the remaining MemTable, compact down to a single SSTable, and revalidate reads.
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

// ES: TestSortedPageIndexSplitsPagesAndAnswersRangeQueries verifica la division de paginas y el escaneo ordenado por rango.
// EN: TestSortedPageIndexSplitsPagesAndAnswersRangeQueries verifies page splitting and ordered range scanning.
func TestSortedPageIndexSplitsPagesAndAnswersRangeQueries(t *testing.T) {
	// ES: Insertamos pares fuera de orden y una actualizacion in-place forzando splits de pagina.
	// EN: Insert out-of-order pairs plus an in-place update forcing page splits.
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

	// ES: Consultamos el rango [a..n] y comprobamos orden lexicografico y valor actualizado.
	// EN: Query range [a..n] and check lexicographical order and updated value.
	got := idx.Range("a", "n")
	if len(got) != 3 || got[0].Key != "a" || got[0].Value != "2-updated" || got[1].Key != "f" || got[2].Key != "m" {
		t.Fatalf("Range(a..n) = %+v, want [a=2-updated f=4 m=1]", got)
	}
}
