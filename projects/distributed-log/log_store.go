package main

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
)

const (
	recordLenWidth  = 8  // uint64 big-endian con la longitud del registro en .store
	indexEntryWidth = 12 // uint32 offset relativo (4B) + uint64 posicion en .store (8B)
)

var (
	// ErrOffsetOutOfRange indica que el offset solicitado no existe en ningun segmento del commit log.
	ErrOffsetOutOfRange = errors.New("offset out of range")
	// ErrLogClosed indica que se intento operar sobre un SegmentedLog ya cerrado.
	ErrLogClosed = errors.New("segmented log is closed")
)

type logSegment struct {
	baseOffset uint64
	nextOffset uint64
	storeFile  *os.File
	indexFile  *os.File
	storeBytes uint64
	indexBytes uint64
}

func openLogSegment(dir string, baseOffset uint64) (*logSegment, error) {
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

func (s *logSegment) append(payload []byte) (uint64, error) {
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

	var idxEntry [indexEntryWidth]byte
	binary.BigEndian.PutUint32(idxEntry[0:4], uint32(offset-s.baseOffset))
	binary.BigEndian.PutUint64(idxEntry[4:12], storePos)
	if _, err := s.indexFile.WriteAt(idxEntry[:], int64(s.indexBytes)); err != nil {
		return 0, err
	}

	s.storeBytes += recordLenWidth + uint64(len(payload))
	s.indexBytes += indexEntryWidth
	s.nextOffset++
	return offset, nil
}

func (s *logSegment) read(offset uint64) ([]byte, error) {
	if offset < s.baseOffset || offset >= s.nextOffset {
		return nil, ErrOffsetOutOfRange
	}

	indexPos := int64(offset-s.baseOffset) * indexEntryWidth
	var idxEntry [indexEntryWidth]byte
	if _, err := s.indexFile.ReadAt(idxEntry[:], indexPos); err != nil {
		return nil, err
	}
	storePos := binary.BigEndian.Uint64(idxEntry[4:12])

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

func (s *logSegment) close() error {
	return errors.Join(s.storeFile.Close(), s.indexFile.Close())
}

// SegmentedLog implementa un commit log append-only en disco dividido en segmentos .store + .index (12B).
type SegmentedLog struct {
	mu              sync.RWMutex
	dir             string
	maxSegmentBytes uint64
	segments        []*logSegment
	active          *logSegment
	closed          bool
}

// OpenSegmentedLog abre o reconstruye todos los segmentos existentes en dir.
func OpenSegmentedLog(dir string, maxSegmentBytes uint64) (*SegmentedLog, error) {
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
	sort.Slice(bases, func(i, j int) bool { return bases[i] < bases[j] })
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

// Append escribe un registro al final del segmento activo, rotando si supera maxSegmentBytes.
func (l *SegmentedLog) Append(payload []byte) (uint64, error) {
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.closed {
		return 0, ErrLogClosed
	}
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

// Read busca el segmento por offset en O(log S) y accede al registro en O(1) mediante el archivo .index.
func (l *SegmentedLog) Read(offset uint64) ([]byte, error) {
	l.mu.RLock()
	defer l.mu.RUnlock()

	if l.closed {
		return nil, ErrLogClosed
	}
	idx := sort.Search(len(l.segments), func(i int) bool {
		return l.segments[i].nextOffset > offset
	})
	if idx >= len(l.segments) || offset < l.segments[idx].baseOffset {
		return nil, ErrOffsetOutOfRange
	}
	return l.segments[idx].read(offset)
}

// SegmentCount informa cuantos segmentos abiertos tiene actualmente el log.
func (l *SegmentedLog) SegmentCount() int {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return len(l.segments)
}

// NextOffset devuelve el proximo offset secuencial que sera asignado al siguiente Append.
func (l *SegmentedLog) NextOffset() uint64 {
	l.mu.RLock()
	defer l.mu.RUnlock()
	if l.active == nil {
		return 0
	}
	return l.active.nextOffset
}

// Close cierra ordenadamente todos los descriptores .store e .index abiertos.
func (l *SegmentedLog) Close() error {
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
