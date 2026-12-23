// ES: Motor de commit log segmentado append-only en disco con archivos .store e índices fijos .index.
// EN: On-disk append-only segmented commit log engine backed by .store files and fixed-width .index files.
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

// ES: Dimensiones binarias de la cabecera de longitud en .store (8B) y de cada entrada en .index (12B).
// EN: Binary byte widths for the .store length prefix (8B) and each fixed .index entry (12B).
const (
	recordLenWidth  = 8
	indexEntryWidth = 12
)

// ES: Errores centinela devueltos al consultar offsets fuera de rango o operar sobre un log cerrado.
// EN: Sentinel errors returned when querying out-of-range offsets or operating on a closed log.
var (
	// ES: ErrOffsetOutOfRange indica que el offset solicitado no existe en ningún segmento del commit log.
	// EN: ErrOffsetOutOfRange indicates that the requested offset does not exist in any log segment.
	ErrOffsetOutOfRange = errors.New("offset out of range")
	// ES: ErrLogClosed indica que se intentó leer o escribir sobre un SegmentedLog ya cerrado.
	// EN: ErrLogClosed indicates an attempt to read from or write to an already closed SegmentedLog.
	ErrLogClosed = errors.New("segmented log is closed")
)

// ES: logSegment gestiona un par de archivos .store y .index a partir de un baseOffset fijo.
// EN: logSegment manages a paired .store and .index file starting from a fixed baseOffset.
type logSegment struct {
	baseOffset uint64
	nextOffset uint64
	storeFile  *os.File
	indexFile  *os.File
	storeBytes uint64
	indexBytes uint64
}

// ES: openLogSegment abre o crea los archivos .store e .index de un segmento y calcula su estado actual.
// EN: openLogSegment opens or creates a segment's .store and .index files and derives its current state.
func openLogSegment(dir string, baseOffset uint64) (*logSegment, error) {
	// ES: Construye los nombres con relleno de 20 dígitos para mantener orden lexicográfico en disco.
	// EN: Build 20-digit zero-padded filenames so segments sort lexicographically on disk.
	storePath := filepath.Join(dir, fmt.Sprintf("%020d.store", baseOffset))
	indexPath := filepath.Join(dir, fmt.Sprintf("%020d.index", baseOffset))

	storeFile, err := os.OpenFile(storePath, os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return nil, err
	}
	indexFile, err := os.OpenFile(indexPath, os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		_ = storeFile.Close()
		return nil, err
	}

	// ES: Inspecciona el tamaño de ambos archivos y reconstruye nextOffset desde entradas completas de 12B.
	// EN: Stat both files and reconstruct nextOffset from complete 12-byte index entries.
	storeStat, err := storeFile.Stat()
	if err != nil {
		_ = storeFile.Close()
		_ = indexFile.Close()
		return nil, err
	}
	indexStat, err := indexFile.Stat()
	if err != nil {
		_ = storeFile.Close()
		_ = indexFile.Close()
		return nil, err
	}

	validIndexBytes := (uint64(indexStat.Size()) / indexEntryWidth) * indexEntryWidth
	entries := validIndexBytes / indexEntryWidth

	return &logSegment{
		baseOffset: baseOffset,
		nextOffset: baseOffset + entries,
		storeFile:  storeFile,
		indexFile:  indexFile,
		storeBytes: uint64(storeStat.Size()),
		indexBytes: validIndexBytes,
	}, nil
}

// ES: append escribe longitud + payload en .store y registra el puntero O(1) en .index.
// EN: append writes length + payload to .store and records the O(1) lookup pointer in .index.
func (s *logSegment) append(payload []byte) (uint64, error) {
	// ES: Escribe prefijo big-endian de 8 bytes seguido del cuerpo del registro en .store.
	// EN: Write the 8-byte big-endian length header followed by the record payload into .store.
	offset := s.nextOffset
	storePos := s.storeBytes

	var lenHeader [recordLenWidth]byte
	binary.BigEndian.PutUint64(lenHeader[:], uint64(len(payload)))
	if _, err := s.storeFile.WriteAt(lenHeader[:], int64(storePos)); err != nil {
		return 0, err
	}
	if len(payload) > 0 {
		if _, err := s.storeFile.WriteAt(payload, int64(storePos+recordLenWidth)); err != nil {
			return 0, err
		}
	}

	// ES: Escribe entrada de 12 bytes (offset relativo uint32 + posición física uint64) en .index.
	// EN: Write the 12-byte index entry (uint32 relative offset + uint64 byte position) into .index.
	var idxEntry [indexEntryWidth]byte
	binary.BigEndian.PutUint32(idxEntry[0:4], uint32(offset-s.baseOffset))
	binary.BigEndian.PutUint64(idxEntry[4:12], storePos)
	if _, err := s.indexFile.WriteAt(idxEntry[:], int64(s.indexBytes)); err != nil {
		return 0, err
	}

	// ES: Avanza contadores de bytes ocupados y el siguiente offset disponible del segmento.
	// EN: Advance byte cursors and the segment's next available logical offset.
	s.storeBytes += recordLenWidth + uint64(len(payload))
	s.indexBytes += indexEntryWidth
	s.nextOffset++
	return offset, nil
}

// ES: read localiza la posición física mediante .index y extrae los bytes exactos desde .store.
// EN: read resolves the physical byte offset via .index and reads the exact record bytes from .store.
func (s *logSegment) read(offset uint64) ([]byte, error) {
	// ES: Verifica límites del segmento y lee la entrada fija de 12 bytes en el índice.
	// EN: Check segment bounds and read the fixed 12-byte entry from the index file.
	if offset < s.baseOffset || offset >= s.nextOffset {
		return nil, ErrOffsetOutOfRange
	}

	indexPos := int64(offset-s.baseOffset) * indexEntryWidth
	var idxEntry [indexEntryWidth]byte
	if _, err := s.indexFile.ReadAt(idxEntry[:], indexPos); err != nil {
		return nil, err
	}
	storePos := binary.BigEndian.Uint64(idxEntry[4:12])

	// ES: Lee cabecera de tamaño en .store y carga la carga útil detectando truncamientos inesperados.
	// EN: Read the size header from .store and load the payload while detecting unexpected truncation.
	var lenHeader [recordLenWidth]byte
	if _, err := s.storeFile.ReadAt(lenHeader[:], int64(storePos)); err != nil {
		return nil, err
	}
	size := binary.BigEndian.Uint64(lenHeader[:])
	payload := make([]byte, size)
	if size > 0 {
		if _, err := s.storeFile.ReadAt(payload, int64(storePos+recordLenWidth)); err != nil {
			if errors.Is(err, io.EOF) {
				return nil, io.ErrUnexpectedEOF
			}
			return nil, err
		}
	}
	return payload, nil
}

// ES: close cierra ambos descriptores de archivo (.store e .index) del segmento.
// EN: close closes both underlying file descriptors (.store and .index) of the segment.
func (s *logSegment) close() error {
	return errors.Join(s.storeFile.Close(), s.indexFile.Close())
}

// ES: SegmentedLog coordina múltiples segmentos ordenados y rotación automática por tamaño en disco.
// EN: SegmentedLog coordinates ordered log segments and automatic size-based rotation on disk.
type SegmentedLog struct {
	mu              sync.RWMutex
	dir             string
	maxSegmentBytes uint64
	segments        []*logSegment
	active          *logSegment
	closed          bool
}

// ES: OpenSegmentedLog descubre, ordena y reabre todos los segmentos existentes en el directorio dir.
// EN: OpenSegmentedLog discovers, sorts, and reopens all existing segments inside directory dir.
func OpenSegmentedLog(dir string, maxSegmentBytes uint64) (*SegmentedLog, error) {
	// ES: Aplica límite mínimo de segmento, asegura el directorio y enumera archivos .index existentes.
	// EN: Enforce minimum segment byte threshold, create directory, and scan existing .index files.
	if maxSegmentBytes < 32 {
		maxSegmentBytes = 32
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	var bases []uint64
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".index") {
			raw := strings.TrimSuffix(entry.Name(), ".index")
			base, err := strconv.ParseUint(raw, 10, 64)
			if err != nil {
				return nil, fmt.Errorf("invalid segment filename %q: %w", entry.Name(), err)
			}
			bases = append(bases, base)
		}
	}

	// ES: Ordena los offsets base o arranca en 0 cuando el directorio está vacío, activando el último segmento.
	// EN: Sort base offsets or bootstrap segment 0 on empty directories, marking the last segment active.
	slices.Sort(bases)
	if len(bases) == 0 {
		bases = []uint64{0}
	}

	slog := &SegmentedLog{
		dir:             dir,
		maxSegmentBytes: maxSegmentBytes,
	}
	for _, base := range bases {
		seg, err := openLogSegment(dir, base)
		if err != nil {
			_ = slog.Close()
			return nil, err
		}
		slog.segments = append(slog.segments, seg)
	}
	slog.active = slog.segments[len(slog.segments)-1]
	return slog, nil
}

// ES: Append anexa un registro al segmento activo, rotando a un nuevo segmento si excede maxSegmentBytes.
// EN: Append writes a record to the active segment, rotating to a new segment if maxSegmentBytes is exceeded.
func (l *SegmentedLog) Append(payload []byte) (uint64, error) {
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.closed {
		return 0, ErrLogClosed
	}

	// ES: Si el segmento activo ya contiene datos y no cabe el nuevo registro, abre un nuevo segmento.
	// EN: If the active segment already holds data and cannot fit the new record, roll a new segment.
	requiredBytes := uint64(recordLenWidth + len(payload))
	if l.active.storeBytes > 0 && l.active.storeBytes+requiredBytes > l.maxSegmentBytes {
		nextSeg, err := openLogSegment(l.dir, l.active.nextOffset)
		if err != nil {
			return 0, err
		}
		l.segments = append(l.segments, nextSeg)
		l.active = nextSeg
	}
	return l.active.append(payload)
}

// ES: Read ubica el segmento mediante búsqueda binaria O(log S) y lee el registro en O(1) con .index.
// EN: Read locates the owning segment via O(log S) binary search and reads the record in O(1) via .index.
func (l *SegmentedLog) Read(offset uint64) ([]byte, error) {
	l.mu.RLock()
	defer l.mu.RUnlock()

	if l.closed {
		return nil, ErrLogClosed
	}

	// ES: Busca el primer segmento cuyo nextOffset supere al offset buscado.
	// EN: Binary-search for the first segment whose nextOffset exceeds the target offset.
	idx := sort.Search(len(l.segments), func(i int) bool {
		return l.segments[i].nextOffset > offset
	})
	if idx >= len(l.segments) || offset < l.segments[idx].baseOffset {
		return nil, ErrOffsetOutOfRange
	}
	return l.segments[idx].read(offset)
}

// ES: SegmentCount devuelve el número total de segmentos abiertos en el commit log.
// EN: SegmentCount returns the total number of open segments in the commit log.
func (l *SegmentedLog) SegmentCount() int {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return len(l.segments)
}

// ES: NextOffset devuelve el próximo offset secuencial que se asignará al siguiente Append.
// EN: NextOffset returns the next sequential offset that will be assigned on Append.
func (l *SegmentedLog) NextOffset() uint64 {
	// ES: Consulta el segmento activo bajo cerrojo de lectura devolviendo 0 si el log fue cerrado.
	// EN: Read the active segment under RLock, returning 0 when the log has been closed.
	l.mu.RLock()
	defer l.mu.RUnlock()
	if l.active == nil {
		return 0
	}
	return l.active.nextOffset
}

// ES: Close cierra ordenadamente todos los descriptores .store e .index abiertos de manera idempotente.
// EN: Close idempotently closes all open .store and .index file descriptors across every segment.
func (l *SegmentedLog) Close() error {
	// ES: Marca el log como cerrado y acumula cualquier error de cierre entre segmentos.
	// EN: Mark the log closed and join any file-close errors across segments.
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.closed {
		return nil
	}
	l.closed = true
	var errs []error
	for _, seg := range l.segments {
		errs = append(errs, seg.close())
	}
	l.segments = nil
	l.active = nil
	return errors.Join(errs...)
}
