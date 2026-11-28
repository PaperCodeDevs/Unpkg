package core

import (
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/PaperCodeDevs/Unpkg/pkg/index"
)

func newIndexReader(idx *index.Table) *Reader {
	r := &Reader{idx: idx, cache: map[int][]byte{}, lower: map[string]string{}}
	for n := range idx.ByName {
		k := strings.ToLower(n)
		if _, ok := r.lower[k]; !ok {
			r.lower[k] = n
		}
	}
	r.initBases()
	return r
}

// OpenLazy 只读包头与索引, 数据块按需 ReadAt 解压, 不把整个 pkg 读进内存; 仅支持块索引型 pkg
func OpenLazy(path string) (*Reader, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	r, err := openLazy(f)
	if err != nil {
		f.Close()
		return nil, fmt.Errorf("OpenLazy %s: %w", path, err)
	}
	return r, nil
}

func openLazy(f *os.File) (*Reader, error) {
	st, err := f.Stat()
	if err != nil {
		return nil, err
	}
	var hdr [HeaderSize]byte
	if _, err := f.ReadAt(hdr[:], 0); err != nil {
		return nil, err
	}
	idxOff := binary.LittleEndian.Uint32(hdr[8:12])
	idxSize := binary.LittleEndian.Uint32(hdr[12:16])
	if idxOff < HeaderSize || uint64(idxOff)+uint64(idxSize) != uint64(st.Size()) {
		return nil, fmt.Errorf("idx_off+idx_size != size")
	}
	raw := make([]byte, idxSize)
	if _, err := f.ReadAt(raw, int64(idxOff)); err != nil {
		return nil, err
	}
	plain, err := index.Decode(raw)
	if err != nil {
		return nil, err
	}
	idx, err := index.Parse(plain)
	if err != nil {
		return nil, err
	}
	if idx.CompAt[len(idx.CompAt)-1] != uint64(idxOff-HeaderSize) {
		return nil, fmt.Errorf("not a block indexed pkg")
	}
	r := newIndexReader(idx)
	r.src, r.srcOff = f, HeaderSize
	return r, nil
}

func OpenOverlayLazy(basePath, patchPath string) (*Reader, error) {
	br, err := OpenLazy(basePath)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(patchPath) == "" {
		return br, nil
	}
	pr, err := OpenLazy(patchPath)
	if err != nil {
		br.Close()
		return nil, err
	}
	return overlayReaders(br, pr), nil
}

func (r *Reader) Close() error {
	if r == nil {
		return nil
	}
	if r.over != nil {
		r.over.base.Close()
		r.over.patch.Close()
	}
	if c, ok := r.src.(io.Closer); ok {
		return c.Close()
	}
	return nil
}
