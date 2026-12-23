// ES: Paquete main que contrasta un motor LSM-Tree (MemTable + SSTables + Compactacion) frente a un indice paginado estilo B-Tree.
// EN: Package main contrasting an LSM-Tree engine (MemTable + SSTables + Compaction) against a B-Tree-style paged index.
package main

import (
	"fmt"
	"slices"
	"sort"
)

// ES: lsmEntry representa una clave-valor o un marcador de borrado (tombstone) en el arbol LSM.
// EN: lsmEntry represents a key-value pair or a deletion marker (tombstone) in the LSM tree.
type lsmEntry struct {
	key       string
	value     string
	tombstone bool
}

// ES: sstable representa un segmento ordenado e inmutable volcado desde la MemTable con un indice disperso cada N entradas.
// EN: sstable represents a sorted, immutable segment flushed from the MemTable with a sparse index every N entries.
type sstable struct {
	entries     []lsmEntry
	sparseKeys  []string
	sparseIndex []int
}

// ES: buildSSTable construye una SSTable inmutable y muestrea su indice disperso cada sparseStep claves.
// EN: buildSSTable builds an immutable SSTable and samples its sparse index every sparseStep keys.
func buildSSTable(sorted []lsmEntry, sparseStep int) sstable {
	if sparseStep < 1 {
		sparseStep = 4
	}
	// ES: Recorremos las entradas ordenadas registrando puntos de anclaje en el indice disperso.
	// EN: Walk the sorted entries recording anchor points in the sparse index.
	table := sstable{entries: sorted}
	for i := 0; i < len(sorted); i += sparseStep {
		table.sparseKeys = append(table.sparseKeys, sorted[i].key)
		table.sparseIndex = append(table.sparseIndex, i)
	}
	return table
}

// ES: lookup busca una clave acotando primero el bloque mediante el indice disperso y luego con busqueda binaria.
// EN: lookup searches for a key by first bounding the block via the sparse index and then performing binary search.
func (table sstable) lookup(key string) (lsmEntry, bool) {
	if len(table.entries) == 0 {
		return lsmEntry{}, false
	}
	// ES: Localizamos el bloque candidato en el indice disperso antes de buscar dentro del rango acotado.
	// EN: Locate the candidate block in the sparse index before searching inside the bounded range.
	block := sort.Search(len(table.sparseKeys), func(i int) bool {
		return table.sparseKeys[i] > key
	}) - 1
	if block < 0 {
		return lsmEntry{}, false
	}
	// ES: Delimitamos el subrango de entradas entre el punto disperso actual y el siguiente.
	// EN: Bound the subrange of entries between the current sparse anchor and the next one.
	start := table.sparseIndex[block]
	end := len(table.entries)
	if block+1 < len(table.sparseIndex) {
		end = table.sparseIndex[block+1]
	}
	// ES: Ejecutamos busqueda binaria exacta dentro del bloque acotado.
	// EN: Execute exact binary search within the bounded block.
	sub := table.entries[start:end]
	pos := sort.Search(len(sub), func(i int) bool { return sub[i].key >= key })
	if pos < len(sub) && sub[pos].key == key {
		return sub[pos], true
	}
	return lsmEntry{}, false
}

// ES: LSMEngine modela un motor Log-Structured Merge-Tree con MemTable, SSTables inmutables, tombstones y compactacion.
// EN: LSMEngine models a Log-Structured Merge-Tree engine with a MemTable, immutable SSTables, tombstones, and compaction.
type LSMEngine struct {
	memLimit int
	memTable map[string]lsmEntry
	// ES: tables conserva las SSTables ordenadas de la mas antigua a la mas reciente.
	// EN: tables holds SSTables ordered from oldest to newest.
	tables []sstable
}

// ES: NewLSMEngine crea un motor LSM con un umbral configurable para el volcado de la MemTable.
// EN: NewLSMEngine creates an LSM engine with a configurable threshold for flushing the MemTable.
func NewLSMEngine(memLimit int) *LSMEngine {
	if memLimit < 1 {
		memLimit = 4
	}
	return &LSMEngine{memLimit: memLimit, memTable: make(map[string]lsmEntry)}
}

// ES: Put inserta o sobrescribe en la MemTable y dispara Flush si alcanza el umbral configurado.
// EN: Put inserts or overwrites in the MemTable and triggers Flush if it reaches the configured threshold.
func (engine *LSMEngine) Put(key, value string) {
	engine.memTable[key] = lsmEntry{key: key, value: value}
	if len(engine.memTable) >= engine.memLimit {
		engine.Flush()
	}
}

// ES: Delete registra un tombstone inmutable en la MemTable sin mutar SSTables previas en su sitio.
// EN: Delete records an immutable tombstone in the MemTable without mutating previous SSTables in place.
func (engine *LSMEngine) Delete(key string) {
	engine.memTable[key] = lsmEntry{key: key, tombstone: true}
	if len(engine.memTable) >= engine.memLimit {
		engine.Flush()
	}
}

// ES: Flush ordena la MemTable actual por clave y la congela como una nueva SSTable inmutable.
// EN: Flush sorts the current MemTable by key and freezes it as a new immutable SSTable.
func (engine *LSMEngine) Flush() {
	if len(engine.memTable) == 0 {
		return
	}
	// ES: Volcamos las entradas activas a un slice y las ordenamos lexicograficamente.
	// EN: Copy active entries into a slice and sort them lexicographically.
	sorted := make([]lsmEntry, 0, len(engine.memTable))
	for _, entry := range engine.memTable {
		sorted = append(sorted, entry)
	}
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].key < sorted[j].key })
	// ES: Anexamos la nueva SSTable inmutable y reiniciamos la MemTable en memoria.
	// EN: Append the new immutable SSTable and reset the in-memory MemTable.
	engine.tables = append(engine.tables, buildSSTable(sorted, 2))
	engine.memTable = make(map[string]lsmEntry)
}

// ES: Get consulta primero la MemTable activa y luego las SSTables de la mas reciente a la mas antigua.
// EN: Get queries the active MemTable first and then scans SSTables from newest to oldest.
func (engine *LSMEngine) Get(key string) (string, bool) {
	if entry, ok := engine.memTable[key]; ok {
		return entry.value, !entry.tombstone
	}
	for _, v := range slices.Backward(engine.tables) {
		if entry, ok := v.lookup(key); ok {
			return entry.value, !entry.tombstone
		}
	}
	return "", false
}

// ES: Compact fusiona todas las SSTables conservando solo la ultima version de cada clave y purgando tombstones.
// EN: Compact merges all SSTables keeping only the latest version of each key and purging tombstones.
func (engine *LSMEngine) Compact() {
	// ES: Recorremos de antigua a reciente para que prevalezca la ultima escritura por clave.
	// EN: Iterate from oldest to newest so the latest write per key wins.
	latest := make(map[string]lsmEntry)
	for _, table := range engine.tables {
		for _, entry := range table.entries {
			latest[entry.key] = entry
		}
	}
	// ES: Descartamos claves eliminadas (tombstones) y ordenamos las claves vivas restantes.
	// EN: Discard deleted keys (tombstones) and sort the remaining live keys.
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

// ES: SSTableCount informa cuantas SSTables inmutables existen antes o despues de compactar.
// EN: SSTableCount reports how many immutable SSTables exist before or after compaction.
func (engine *LSMEngine) SSTableCount() int {
	return len(engine.tables)
}

// ES: SortedPageIndex modela el enfoque in-place ordenado estilo B-Tree con paginas que se dividen al llenarse.
// EN: SortedPageIndex models the B-Tree-style sorted in-place approach with pages that split when full.
type SortedPageIndex struct {
	maxPageItems int
	pages        [][]kvPair
}

// ES: kvPair almacena un par clave-valor ordenado dentro de una pagina del indice.
// EN: kvPair stores a sorted key-value pair inside an index page.
type kvPair struct {
	Key   string
	Value string
}

// ES: NewSortedPageIndex inicializa un indice paginado ordenado con capacidad maxima por pagina.
// EN: NewSortedPageIndex initializes a sorted paged index with a maximum per-page capacity.
func NewSortedPageIndex(maxPageItems int) *SortedPageIndex {
	if maxPageItems < 2 {
		maxPageItems = 4
	}
	return &SortedPageIndex{maxPageItems: maxPageItems}
}

// ES: Put actualiza o inserta en su sitio dentro de la pagina correspondiente, dividiendola si excede su capacidad.
// EN: Put updates or inserts in place inside the target page, splitting it if it exceeds capacity.
func (index *SortedPageIndex) Put(key, value string) {
	// ES: Si el indice esta vacio, inicializamos la primera pagina con el par recibido.
	// EN: If the index is empty, initialize the first page with the incoming pair.
	if len(index.pages) == 0 {
		index.pages = [][]kvPair{{{Key: key, Value: value}}}
		return
	}
	// ES: Localizamos la pagina candidata y buscamos la posicion ordenada dentro de ella.
	// EN: Locate the candidate page and binary-search the sorted position within it.
	pIdx := index.findPage(key)
	page := index.pages[pIdx]
	pos := sort.Search(len(page), func(i int) bool { return page[i].Key >= key })
	if pos < len(page) && page[pos].Key == key {
		page[pos].Value = value
		return
	}
	// ES: Desplazamos elementos para insertar la nueva clave manteniendo el orden interno de la pagina.
	// EN: Shift elements to insert the new key while preserving the page's internal sort order.
	page = append(page, kvPair{})
	copy(page[pos+1:], page[pos:])
	page[pos] = kvPair{Key: key, Value: value}
	index.pages[pIdx] = page

	// ES: Si la pagina supera maxPageItems, ejecutamos un split en dos mitades balanceadas.
	// EN: If the page exceeds maxPageItems, split it into two balanced halves.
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

// ES: findPage encuentra mediante busqueda binaria la pagina cuyo rango cubre la clave dada.
// EN: findPage binary-searches for the page whose key range covers the given key.
func (index *SortedPageIndex) findPage(key string) int {
	pIdx := sort.Search(len(index.pages), func(i int) bool {
		return index.pages[i][0].Key > key
	}) - 1
	if pIdx < 0 {
		return 0
	}
	return pIdx
}

// ES: Range devuelve todos los pares cuyas claves cumplen start <= key <= end en orden lexicografico.
// EN: Range returns all pairs whose keys satisfy start <= key <= end in lexicographical order.
func (index *SortedPageIndex) Range(start, end string) []kvPair {
	if len(index.pages) == 0 || start > end {
		return nil
	}
	// ES: Recorremos secuencialmente las paginas desde start hasta superar end.
	// EN: Scan pages sequentially starting from start until passing end.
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

// ES: main ejercita escrituras, borrados y compactacion en LSM junto con escaneos por rango en paginas ordenadas.
// EN: main exercises writes, deletes, and compaction in LSM alongside range scans over sorted pages.
func main() {
	// ES: Ejecutamos actualizaciones y tombstones en LSM forzando multiples SSTables y luego compactamos.
	// EN: Run updates and tombstones in LSM forcing multiple SSTables, then compact them.
	lsm := NewLSMEngine(2)
	lsm.Put("k2", "v1")
	lsm.Put("k1", "a")
	lsm.Put("k2", "v2")
	lsm.Delete("k1")
	lsm.Flush()
	before := lsm.SSTableCount()
	lsm.Compact()
	val, _ := lsm.Get("k2")

	// ES: Insertamos claves desordenadas en el indice paginado y consultamos un subrango ordenado.
	// EN: Insert unordered keys into the paged index and query an ordered subrange.
	btree := NewSortedPageIndex(2)
	for _, k := range []string{"user:3", "user:1", "user:2", "user:4"} {
		btree.Put(k, "ok")
	}
	fmt.Printf("lsm-tables=%d->%d k2=%s range=%d\n", before, lsm.SSTableCount(), val, len(btree.Range("user:1", "user:3")))
}
