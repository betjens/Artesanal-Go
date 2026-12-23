// ES: Paquete main que implementa un commit log segmentado en disco con rotacion por tamano e indice binario O(1).
// EN: Package main implementing an on-disk segmented commit log with size-based rotation and O(1) binary indexing.
package main

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
)

const (
	// ES: lenHeaderWidth define los 8 bytes big-endian que preceden cada payload en el archivo .store.
	// EN: lenHeaderWidth defines the 8 big-endian bytes preceding each payload in the .store file.
	lenHeaderWidth = 8
	// ES: indexEntryWidth define los 12 bytes por entrada en .index: offset relativo uint32 (4B) + posicion uint64 (8B).
	// EN: indexEntryWidth defines the 12 bytes per .index entry: uint32 relative offset (4B) + uint64 store position (8B).
	indexEntryWidth = 12
)

// ES: ErrOffsetOutOfRange indica que el offset solicitado no existe dentro del commit log.
// EN: ErrOffsetOutOfRange indicates that the requested offset does not exist within the commit log.
var ErrOffsetOutOfRange = errors.New("offset out of range")

// ES: segment encapsula un par de archivos (.store y .index) correspondiente a un rango contiguo de offsets.
// EN: segment encapsulates a pair of files (.store and .index) covering a contiguous range of offsets.
type segment struct {
	baseOffset uint64
	nextOffset uint64
	storeFile  *os.File
	indexFile  *os.File
	storeBytes uint64
	indexBytes uint64
}

// ES: openSegment abre o crea los archivos .store e .index de un segmento y calcula su siguiente offset disponible.
// EN: openSegment opens or creates a segment's .store and .index files and computes its next available offset.
func openSegment(dir string, baseOffset uint64) (*segment, error) {
	// ES: Construimos nombres de archivo con relleno de ceros para mantener orden lexicografico en disco.
	// EN: Build zero-padded filenames to preserve lexicographical ordering on disk.
	storePath := filepath.Join(dir, fmt.Sprintf("%020d.store", baseOffset))
	indexPath := filepath.Join(dir, fmt.Sprintf("%020d.index", baseOffset))

	// ES: Abrimos ambos descriptores de archivo asegurando cierre limpio ante cualquier fallo parcial.
	// EN: Open both file descriptors ensuring clean closure on any partial failure.
	storeFile, err := os.OpenFile(storePath, os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return nil, err
	}
	indexFile, err := os.OpenFile(indexPath, os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		_ = storeFile.Close()
		return nil, err
	}
	storeInfo, err := storeFile.Stat()
	if err != nil {
		_ = storeFile.Close()
		_ = indexFile.Close()
		return nil, err
	}
	indexInfo, err := indexFile.Stat()
	if err != nil {
		_ = storeFile.Close()
		_ = indexFile.Close()
		return nil, err
	}

	// ES: Reconstruimos nextOffset dividiendo el tamano del indice entre el ancho fijo de cada entrada.
	// EN: Reconstruct nextOffset by dividing the index byte size by the fixed entry width.
	entries := uint64(indexInfo.Size()) / indexEntryWidth
	return &segment{
		baseOffset: baseOffset,
		nextOffset: baseOffset + entries,
		storeFile:  storeFile,
		indexFile:  indexFile,
		storeBytes: uint64(storeInfo.Size()),
		indexBytes: uint64(indexInfo.Size()),
	}, nil
}

// ES: append escribe longitud y payload en .store y registra su posicion exacta en .index.
// EN: append writes the length header and payload to .store and records its exact byte position in .index.
func (seg *segment) append(payload []byte) (uint64, error) {
	offset := seg.nextOffset
	pos := seg.storeBytes

	// ES: Escribimos la cabecera de 8 bytes con el tamano seguida por los bytes del mensaje en .store.
	// EN: Write the 8-byte size header followed by the message payload bytes into .store.
	var header [lenHeaderWidth]byte
	binary.BigEndian.PutUint64(header[:], uint64(len(payload)))
	if _, err := seg.storeFile.WriteAt(header[:], int64(pos)); err != nil {
		return 0, err
	}
	if _, err := seg.storeFile.WriteAt(payload, int64(pos+lenHeaderWidth)); err != nil {
		return 0, err
	}

	// ES: Anexamos la entrada de 12 bytes en .index mapeando offset relativo -> posicion fisica en .store.
	// EN: Append the 12-byte entry in .index mapping relative offset -> physical byte position in .store.
	var idxEntry [indexEntryWidth]byte
	binary.BigEndian.PutUint32(idxEntry[0:4], uint32(offset-seg.baseOffset))
	binary.BigEndian.PutUint64(idxEntry[4:12], pos)
	if _, err := seg.indexFile.WriteAt(idxEntry[:], int64(seg.indexBytes)); err != nil {
		return 0, err
	}

	// ES: Actualizamos contadores de bytes y avanzamos el siguiente offset logico del segmento.
	// EN: Update byte counters and advance the segment's next logical offset.
	seg.storeBytes += lenHeaderWidth + uint64(len(payload))
	seg.indexBytes += indexEntryWidth
	seg.nextOffset++
	return offset, nil
}

// ES: read accede directamente en O(1) a la entrada del indice para saltar a la posicion exacta en .store.
// EN: read performs an O(1) index lookup to jump directly to the exact byte position in .store.
func (seg *segment) read(offset uint64) ([]byte, error) {
	if offset < seg.baseOffset || offset >= seg.nextOffset {
		return nil, ErrOffsetOutOfRange
	}
	// ES: Calculamos el desplazamiento fijo dentro de .index y leemos la posicion fisica del registro.
	// EN: Compute the fixed byte offset inside .index and read the record's physical store position.
	relIndex := int64(offset-seg.baseOffset) * indexEntryWidth
	var idxEntry [indexEntryWidth]byte
	if _, err := seg.indexFile.ReadAt(idxEntry[:], relIndex); err != nil {
		return nil, err
	}
	pos := binary.BigEndian.Uint64(idxEntry[4:12])

	// ES: Leemos primero la longitud del payload y luego exactamente esa cantidad de bytes desde .store.
	// EN: Read the payload length header first and then read that exact byte count from .store.
	var header [lenHeaderWidth]byte
	if _, err := seg.storeFile.ReadAt(header[:], int64(pos)); err != nil {
		return nil, err
	}
	size := binary.BigEndian.Uint64(header[:])
	payload := make([]byte, size)
	if _, err := seg.storeFile.ReadAt(payload, int64(pos+lenHeaderWidth)); err != nil {
		if errors.Is(err, io.EOF) {
			return nil, io.ErrUnexpectedEOF
		}
		return nil, err
	}
	return payload, nil
}

// ES: close cierra los descriptores .store e .index del segmento unificando posibles errores.
// EN: close closes both the .store and .index file descriptors for the segment, joining any errors.
func (seg *segment) close() error {
	errStore := seg.storeFile.Close()
	errIndex := seg.indexFile.Close()
	return errors.Join(errStore, errIndex)
}

// ES: CommitLog administra multiples segmentos rotados por tamano con lecturas O(1) dentro de cada segmento.
// EN: CommitLog manages multiple size-rotated segments with O(1) reads inside each segment.
type CommitLog struct {
	mu              sync.RWMutex
	dir             string
	maxSegmentBytes uint64
	segments        []*segment
	active          *segment
}

// ES: OpenCommitLog descubre y reabre los segmentos existentes en dir o inicializa el segmento base 0.
// EN: OpenCommitLog discovers and reopens existing segments in dir or initializes base segment 0.
func OpenCommitLog(dir string, maxSegmentBytes uint64) (*CommitLog, error) {
	if maxSegmentBytes < 32 {
		maxSegmentBytes = 32
	}
	// ES: Listamos archivos .index existentes para recuperar los offsets base de todos los segmentos.
	// EN: List existing .index files to recover the base offsets of all persisted segments.
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	var bases []uint64
	for _, entry := range entries {
		if before, ok := strings.CutSuffix(entry.Name(), ".index"); ok {
			rawBase := before
			base, err := strconv.ParseUint(rawBase, 10, 64)
			if err != nil {
				return nil, err
			}
			bases = append(bases, base)
		}
	}
	slices.Sort(bases)
	if len(bases) == 0 {
		bases = []uint64{0}
	}

	// ES: Abrimos cada segmento en orden ascendente y marcamos el ultimo como segmento activo de escritura.
	// EN: Open each segment in ascending order and mark the last one as the active write segment.
	log := &CommitLog{dir: dir, maxSegmentBytes: maxSegmentBytes}
	for _, base := range bases {
		seg, err := openSegment(dir, base)
		if err != nil {
			_ = log.Close()
			return nil, err
		}
		log.segments = append(log.segments, seg)
	}
	log.active = log.segments[len(log.segments)-1]
	return log, nil
}

// ES: Append agrega un registro al segmento activo, rotando a uno nuevo si excede maxSegmentBytes.
// EN: Append writes a record to the active segment, rotating to a new one if it exceeds maxSegmentBytes.
func (log *CommitLog) Append(payload []byte) (uint64, error) {
	log.mu.Lock()
	defer log.mu.Unlock()

	// ES: Si el segmento activo ya contiene datos y no cabe el nuevo registro, abrimos un nuevo segmento.
	// EN: If the active segment already holds data and cannot fit the new record, roll over to a new segment.
	needed := uint64(lenHeaderWidth + len(payload))
	if log.active.storeBytes > 0 && log.active.storeBytes+needed > log.maxSegmentBytes {
		nextSeg, err := openSegment(log.dir, log.active.nextOffset)
		if err != nil {
			return 0, err
		}
		log.segments = append(log.segments, nextSeg)
		log.active = nextSeg
	}
	return log.active.append(payload)
}

// ES: Read localiza el segmento mediante busqueda binaria y lee el payload en O(1) usando su archivo .index.
// EN: Read locates the owning segment via binary search and reads the payload in O(1) using its .index file.
func (log *CommitLog) Read(offset uint64) ([]byte, error) {
	log.mu.RLock()
	defer log.mu.RUnlock()

	// ES: Buscamos el primer segmento cuyo nextOffset supere al offset consultado.
	// EN: Binary-search for the first segment whose nextOffset is greater than the queried offset.
	idx := sort.Search(len(log.segments), func(i int) bool {
		return log.segments[i].nextOffset > offset
	})
	if idx >= len(log.segments) || offset < log.segments[idx].baseOffset {
		return nil, ErrOffsetOutOfRange
	}
	return log.segments[idx].read(offset)
}

// ES: SegmentCount devuelve cuantos segmentos componen actualmente el commit log.
// EN: SegmentCount returns how many segments currently make up the commit log.
func (log *CommitLog) SegmentCount() int {
	log.mu.RLock()
	defer log.mu.RUnlock()
	return len(log.segments)
}

// ES: Close cierra ordenadamente todos los archivos de datos e indices abiertos por el commit log.
// EN: Close cleanly closes all data and index files held open by the commit log.
func (log *CommitLog) Close() error {
	log.mu.Lock()
	defer log.mu.Unlock()
	// ES: Recorremos todos los segmentos acumulando cualquier error de cierre.
	// EN: Iterate over all segments collecting any close errors.
	var errs []error
	for _, seg := range log.segments {
		errs = append(errs, seg.close())
	}
	log.segments = nil
	log.active = nil
	return errors.Join(errs...)
}

// ES: main crea un commit log temporal pequeno para forzar rotacion de segmentos y leer por offset.
// EN: main creates a small temporary commit log to force segment rotation and read by offset.
func main() {
	// ES: Creamos un directorio temporal que se limpia al finalizar la demostracion.
	// EN: Create a temporary directory that gets cleaned up when the demo finishes.
	dir, err := os.MkdirTemp("", "artesanal-segmented-log-*")
	if err != nil {
		fmt.Println("tempdir:", err)
		return
	}
	defer os.RemoveAll(dir)

	// ES: Abrimos el commit log con limite de 48 bytes por segmento para observar rotaciones automaticas.
	// EN: Open the commit log with a 48-byte segment limit to observe automatic rotations.
	clog, err := OpenCommitLog(dir, 48)
	if err != nil {
		fmt.Println("open:", err)
		return
	}
	for _, msg := range []string{"order-created", "order-paid", "order-shipped"} {
		_, _ = clog.Append([]byte(msg))
	}
	second, _ := clog.Read(1)
	segments := clog.SegmentCount()
	_ = clog.Close()
	fmt.Printf("segments=%d offset1=%s\n", segments, second)
}
