package main

import (
	"fmt"
	"sort"
)

type lsmEntry struct {
	key       string
	value     string
	tombstone bool
}

// sstable representa un segmento ordenado e inmutable volcado desde la MemTable,
// acompañado de un indice disperso (sparse index) cada N entradas.
type sstable struct {
	entries     []lsmEntry
	sparseKeys  []string
	sparseIndex []int
}

func buildSSTable(sorted []lsmEntry, sparseStep int) sstable {
	if sparseStep < 1 {
		sparseStep = 4
	}
	table := sstable{entries: sorted}
	for i := 0; i < len(sorted); i += sparseStep {
		table.sparseKeys = append(table.sparseKeys, sorted[i].key)
		table.sparseIndex = append(table.sparseIndex, i)
	}
	return table
}

func (table sstable) lookup(key string) (lsmEntry, bool) {
	if len(table.entries) == 0 {
		return lsmEntry{}, false
	}
	// Localizamos el bloque candidato en el indice disperso antes de buscar dentro del rango acotado.
	block := sort.Search(len(table.sparseKeys), func(i int) bool {
		return table.sparseKeys[i] > key
	}) - 1
	if block < 0 {
		return lsmEntry{}, false
	}
	start := table.sparseIndex[block]
	end := len(table.entries)
	if block+1 < len(table.sparseIndex) {
		end = table.sparseIndex[block+1]
	}
	sub := table.entries[start:end]
	pos := sort.Search(len(sub), func(i int) bool { return sub[i].key >= key })
	if pos < len(sub) && sub[pos].key == key {
		return sub[pos], true
	}
	return lsmEntry{}, false
}

// LSMEngine modela un motor Log-Structured Merge-Tree: MemTable + SSTables inmutables + Tombstones + Compactacion.
type LSMEngine struct {
	memLimit int
	memTable map[string]lsmEntry
	tables   []sstable // ordenadas de mas antigua a mas reciente
}

// NewLSMEngine crea un motor LSM con umbral de flush de MemTable configurable.
func NewLSMEngine(memLimit int) *LSMEngine {
	if memLimit < 1 {
		memLimit = 4
	}
	return &LSMEngine{memLimit: memLimit, memTable: make(map[string]lsmEntry)}
}

// Put inserta o sobrescribe en la MemTable y dispara Flush si alcanza el umbral.
func (engine *LSMEngine) Put(key, value string) {
	engine.memTable[key] = lsmEntry{key: key, value: value}
	if len(engine.memTable) >= engine.memLimit {
		engine.Flush()
	}
}

// Delete registra un tombstone inmutable (no muta SSTables previas en su sitio).
func (engine *LSMEngine) Delete(key string) {
	engine.memTable[key] = lsmEntry{key: key, tombstone: true}
	if len(engine.memTable) >= engine.memLimit {
		engine.Flush()
	}
}

// Flush ordena la MemTable actual y la congela como una nueva SSTable inmutable.
func (engine *LSMEngine) Flush() {
	if len(engine.memTable) == 0 {
		return
	}
	sorted := make([]lsmEntry, 0, len(engine.memTable))
	for _, entry := range engine.memTable {
		sorted = append(sorted, entry)
	}
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].key < sorted[j].key })
	engine.tables = append(engine.tables, buildSSTable(sorted, 2))
	engine.memTable = make(map[string]lsmEntry)
}

// Get consulta primero la MemTable y luego las SSTables de mas reciente a mas antigua.
func (engine *LSMEngine) Get(key string) (string, bool) {
	if entry, ok := engine.memTable[key]; ok {
		return entry.value, !entry.tombstone
	}
	for i := len(engine.tables) - 1; i >= 0; i-- {
		if entry, ok := engine.tables[i].lookup(key); ok {
			return entry.value, !entry.tombstone
		}
	}
	return "", false
}

// Compact fusiona todas las SSTables conservando solo la ultima version de cada clave y purgando tombstones.
func (engine *LSMEngine) Compact() {
	latest := make(map[string]lsmEntry)
	for _, table := range engine.tables {
		for _, entry := range table.entries {
			latest[entry.key] = entry
		}
	}
	var merged []lsmEntry
	for _, entry := range latest {
		if !entry.tombstone {
			merged = append(merged, entry)
		}
	}
	sort.Slice(merged, func(i, j int) bool { return merged[i].key < merged[j].key })
	if len(merged) == 0 {
		engine.tables = nil
		return
	}
	engine.tables = []sstable{buildSSTable(merged, 2)}
}

// SSTableCount informa cuantas SSTables inmutables existen antes o despues de compactar.
func (engine *LSMEngine) SSTableCount() int {
	return len(engine.tables)
}

// SortedPageIndex modela el enfoque in-place ordenado estilo B-Tree (paginas ordenadas con division al llenarse),
// optimizado para lecturas predecibles y escaneos por rango lexicografico `Range(start, end)`.
type SortedPageIndex struct {
	maxPageItems int
	pages        [][]kvPair
}

type kvPair struct {
	Key   string
	Value string
}

// NewSortedPageIndex inicializa un indice paginado ordenado.
func NewSortedPageIndex(maxPageItems int) *SortedPageIndex {
	if maxPageItems < 2 {
		maxPageItems = 4
	}
	return &SortedPageIndex{maxPageItems: maxPageItems}
}

// Put actualiza o inserta en su sitio dentro de la pagina correspondiente, dividiendola (split) si excede capacidad.
func (index *SortedPageIndex) Put(key, value string) {
	if len(index.pages) == 0 {
		index.pages = [][]kvPair{{{Key: key, Value: value}}}
		return
	}
	pIdx := index.findPage(key)
	page := index.pages[pIdx]
	pos := sort.Search(len(page), func(i int) bool { return page[i].Key >= key })
	if pos < len(page) && page[pos].Key == key {
		page[pos].Value = value
		return
	}
	page = append(page, kvPair{})
	copy(page[pos+1:], page[pos:])
	page[pos] = kvPair{Key: key, Value: value}
	index.pages[pIdx] = page

	if len(page) > index.maxPageItems {
		mid := len(page) / 2
		left := append([]kvPair(nil), page[:mid]...)
		right := append([]kvPair(nil), page[mid:]...)
		index.pages[pIdx] = left
		index.pages = append(index.pages, nil)
		copy(index.pages[pIdx+2:], index.pages[pIdx+1:])
		index.pages[pIdx+1] = right
	}
}

func (index *SortedPageIndex) findPage(key string) int {
	pIdx := sort.Search(len(index.pages), func(i int) bool {
		return index.pages[i][0].Key > key
	}) - 1
	if pIdx < 0 {
		return 0
	}
	return pIdx
}

// Range devuelve todos los pares cuyas claves cumplen start <= key <= end en orden lexicografico.
func (index *SortedPageIndex) Range(start, end string) []kvPair {
	if len(index.pages) == 0 || start > end {
		return nil
	}
	var out []kvPair
	for p := index.findPage(start); p < len(index.pages); p++ {
		if index.pages[p][0].Key > end {
			break
		}
		for _, item := range index.pages[p] {
			if item.Key >= start && item.Key <= end {
				out = append(out, item)
			}
		}
	}
	return out
}

func main() {
	lsm := NewLSMEngine(2)
	lsm.Put("k2", "v1")
	lsm.Put("k1", "a")
	lsm.Put("k2", "v2")
	lsm.Delete("k1")
	lsm.Flush()
	before := lsm.SSTableCount()
	lsm.Compact()
	val, _ := lsm.Get("k2")

	btree := NewSortedPageIndex(2)
	for _, k := range []string{"user:3", "user:1", "user:2", "user:4"} {
		btree.Put(k, "ok")
	}
	fmt.Printf("lsm-tables=%d->%d k2=%s range=%d\n", before, lsm.SSTableCount(), val, len(btree.Range("user:1", "user:3")))
}
