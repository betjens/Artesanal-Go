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
	lenHeaderWidth  = 8
	indexEntryWidth = 12 // uint32 relativeOffset (4B) + uint64 storePos (8B)
)

// ErrOffsetOutOfRange indica que el offset solicitado no existe en el commit log.
var ErrOffsetOutOfRange = errors.New("offset out of range")

type segment struct {
	baseOffset uint64
	nextOffset uint64
	storeFile  *os.File
	indexFile  *os.File
	storeBytes uint64
	indexBytes uint64
}

func openSegment(dir string, baseOffset uint64) (*segment, error) {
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

func (seg *segment) append(payload []byte) (uint64, error) {
	offset := seg.nextOffset
	pos := seg.storeBytes

	var header [lenHeaderWidth]byte
	binary.BigEndian.PutUint64(header[:], uint64(len(payload)))
	if _, err := seg.storeFile.WriteAt(header[:], int64(pos)); err != nil {
		return 0, err
	}
	if _, err := seg.storeFile.WriteAt(payload, int64(pos+lenHeaderWidth)); err != nil {
		return 0, err
	}

	var idxEntry [indexEntryWidth]byte
	binary.BigEndian.PutUint32(idxEntry[0:4], uint32(offset-seg.baseOffset))
	binary.BigEndian.PutUint64(idxEntry[4:12], pos)
	if _, err := seg.indexFile.WriteAt(idxEntry[:], int64(seg.indexBytes)); err != nil {
		return 0, err
	}

	seg.storeBytes += lenHeaderWidth + uint64(len(payload))
	seg.indexBytes += indexEntryWidth
	seg.nextOffset++
	return offset, nil
}

func (seg *segment) read(offset uint64) ([]byte, error) {
	if offset < seg.baseOffset || offset >= seg.nextOffset {
		return nil, ErrOffsetOutOfRange
	}
	relIndex := int64(offset-seg.baseOffset) * indexEntryWidth
	var idxEntry [indexEntryWidth]byte
	if _, err := seg.indexFile.ReadAt(idxEntry[:], relIndex); err != nil {
		return nil, err
	}
	pos := binary.BigEndian.Uint64(idxEntry[4:12])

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

func (seg *segment) close() error {
	errStore := seg.storeFile.Close()
	errIndex := seg.indexFile.Close()
	return errors.Join(errStore, errIndex)
}

// CommitLog administra multiples segmentos rotados por tamano con acceso O(1) dentro del segmento via indice binario.
type CommitLog struct {
	mu              sync.RWMutex
	dir             string
	maxSegmentBytes uint64
	segments        []*segment
	active          *segment
}

// OpenCommitLog reconstruye los segmentos existentes en dir o inicializa el segmento base 0.
func OpenCommitLog(dir string, maxSegmentBytes uint64) (*CommitLog, error) {
	if maxSegmentBytes < 32 {
		maxSegmentBytes = 32
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	var bases []uint64
	for _, entry := range entries {
		if strings.HasSuffix(entry.Name(), ".index") {
			rawBase := strings.TrimSuffix(entry.Name(), ".index")
			base, err := strconv.ParseUint(rawBase, 10, 64)
			if err != nil {
				return nil, err
			}
			bases = append(bases, base)
		}
	}
	sort.Slice(bases, func(i, j int) bool { return bases[i] < bases[j] })
	if len(bases) == 0 {
		bases = []uint64{0}
	}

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

// Append rota automaticamente a un nuevo segmento cuando el activo supera maxSegmentBytes.
func (log *CommitLog) Append(payload []byte) (uint64, error) {
	log.mu.Lock()
	defer log.mu.Unlock()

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

// Read localiza el segmento mediante busqueda binaria y lee el registro en O(1) usando el archivo .index.
func (log *CommitLog) Read(offset uint64) ([]byte, error) {
	log.mu.RLock()
	defer log.mu.RUnlock()

	idx := sort.Search(len(log.segments), func(i int) bool {
		return log.segments[i].nextOffset > offset
	})
	if idx >= len(log.segments) || offset < log.segments[idx].baseOffset {
		return nil, ErrOffsetOutOfRange
	}
	return log.segments[idx].read(offset)
}

// SegmentCount devuelve cuantos segmentos componen actualmente el commit log.
func (log *CommitLog) SegmentCount() int {
	log.mu.RLock()
	defer log.mu.RUnlock()
	return len(log.segments)
}

// Close cierra ordenadamente todos los archivos de datos e indices abiertos.
func (log *CommitLog) Close() error {
	log.mu.Lock()
	defer log.mu.Unlock()
	var errs []error
	for _, seg := range log.segments {
		errs = append(errs, seg.close())
	}
	log.segments = nil
	log.active = nil
	return errors.Join(errs...)
}

func main() {
	dir, err := os.MkdirTemp("", "artesanal-segmented-log-*")
	if err != nil {
		fmt.Println("tempdir:", err)
		return
	}
	defer os.RemoveAll(dir)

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
